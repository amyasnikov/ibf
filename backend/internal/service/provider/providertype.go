package provider

import (
	"context"
	"fmt"
	"slices"

	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	domainjob "github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	domainprovider "github.com/amyasnikov/iacinator/internal/domain/provider"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
	"github.com/amyasnikov/iacinator/internal/service/joblock"
	"github.com/amyasnikov/iacinator/internal/service/jobs"
)

type ProviderTypeService struct {
	withUoW    withProviderTypeUoW
	withUoWTX  withProviderTypeUoW
	authorizer infraOwnerAuthorizer
}

func NewProviderTypeService(
	withReadUoW, withWriteUoW withProviderTypeUoW,
	authorizer infraOwnerAuthorizer,
) *ProviderTypeService {
	return &ProviderTypeService{
		withUoW:    withReadUoW,
		withUoWTX:  withWriteUoW,
		authorizer: authorizer,
	}
}

func (s *ProviderTypeService) List(
	ctx context.Context,
	caller user.User,
	infraID int64,
	qset repository.QueryOptionSet,
) (res service.ListContainer[ProviderTypeBrief], e error) {
	opts, err := qset.QueryOptions()
	if err != nil {
		return res, err
	}
	opts = append([]repository.QueryOption{repository.WithInfraID(infraID)}, opts...)
	e = s.withUoW(ctx, func(uow ProviderTypeUoW) error {
		if err := s.authorizer.RequireAnyConsumer(
			ctx,
			uow.PermissionRepo(),
			caller,
			domaininfra.Infra{ID: infraID},
		); err != nil {
			return err
		}
		count, err := uow.ProviderTypeRepo().Count(ctx, opts...)
		if err != nil {
			return err
		}
		list, err := uow.ProviderTypeRepo().GetList(ctx, opts...)
		if err != nil {
			return err
		}
		mapped := mapProviderTypes(list.Items)
		res = service.NewListContainer(count, list.Page, list.PageSize, mapped)
		return nil
	})
	return res, e
}

func (s *ProviderTypeService) GetByID(
	ctx context.Context,
	caller user.User,
	id int64,
) (res ProviderType, e error) {
	e = s.withUoW(ctx, func(uow ProviderTypeUoW) error {
		item, err := uow.ProviderTypeRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireAnyConsumer(ctx, uow.PermissionRepo(), caller, item.Obj); err != nil {
			return err
		}
		res, err = mapProviderType(item)
		return err
	})
	return res, e
}

func (s *ProviderTypeService) Create(
	ctx context.Context,
	caller user.User,
	infraID int64,
	request ProviderTypeCreateRequest,
) (res ProviderTypeCreateResponse, e error) {
	e = s.withUoWTX(ctx, func(uow ProviderTypeUoW) error {
		if err := s.authorizer.RequireOwner(
			ctx,
			uow.PermissionRepo(),
			caller,
			domaininfra.Infra{ID: infraID},
		); err != nil {
			return err
		}
		pt := domainprovider.ProviderType{
			Name:            request.Name,
			Link:            request.Link,
			Version:         request.Version,
			SecretOverrides: request.SecretOverrides,
		}
		if err := pt.Validate(); err != nil {
			return err
		}
		item, err := uow.ProviderTypeRepo().Create(ctx, infraID, pt)
		if err != nil {
			return err
		}
		ownerTeamID, err := uow.PermissionRepo().GetOwnerTeamID(ctx, meta.EntityTypeProviderType, item.Obj.ID)
		if err != nil {
			return err
		}
		jb, err := uow.JobRunner().RunJob(
			ctx,
			caller.AsLink(),
			[]int64{ownerTeamID},
			&ProviderTypeSchemaSyncArgs{
				ProviderTypeID: item.Obj.ID,
			})
		if err != nil {
			return fmt.Errorf("failed to schedule provider type schema sync job: %w", err)
		}
		if err := joblock.SetForNew(
			ctx,
			joblock.ProviderTypeLocker(uow.ProviderTypeRepo()),
			item.Obj.ID,
			jb.ID,
		); err != nil {
			return err
		}
		res = ProviderTypeCreateResponse{
			ID:    item.Obj.ID,
			Infra: item.GetLink("Infra"),
			Name:  item.Obj.Name,
		}
		return nil
	})
	return res, e
}

func (s *ProviderTypeService) Update(
	ctx context.Context,
	caller user.User,
	id int64,
	request ProviderTypeUpdateRequest,
) error {
	return s.withUoWTX(ctx, func(uow ProviderTypeUoW) error {
		item, err := uow.ProviderTypeRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, item.Obj); err != nil {
			return err
		}

		pt := item.Obj
		changes := []repository.ProviderTypeField{}
		versionChanged := false
		if request.Version != nil && *request.Version != item.Obj.Version {
			pt.Version = *request.Version
			changes = append(changes, repository.ProviderTypeFieldVersion)
			versionChanged = true
		}
		if request.SecretOverrides != nil &&
			!slices.Equal(*request.SecretOverrides, item.Obj.SecretOverrides) {
			pt.SecretOverrides = *request.SecretOverrides
			changes = append(changes, repository.ProviderTypeFieldSecretOverrides)
		}
		if len(changes) == 0 {
			return meta.NewEntityValErrorGeneral("Provider Type", "no changes to update")
		}
		if err := pt.Validate(); err != nil {
			return err
		}
		if err := uow.ProviderTypeRepo().Update(ctx, pt, changes...); err != nil {
			return err
		}
		if versionChanged {
			_, err = scheduleProviderTypeSchemaSync(ctx, uow, caller, id)
		}
		return err
	})
}

func (s *ProviderTypeService) ScheduleSchemaSync(
	ctx context.Context,
	caller user.User,
	id int64,
) (res jobs.Job, e error) {
	e = s.withUoWTX(ctx, func(uow ProviderTypeUoW) error {
		item, err := uow.ProviderTypeRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, item.Obj); err != nil {
			return err
		}
		jb, err := scheduleProviderTypeSchemaSync(ctx, uow, caller, id)
		if err != nil {
			return err
		}
		res, err = jobs.MapJob(jb)
		return err
	})
	return res, e
}

func scheduleProviderTypeSchemaSync(
	ctx context.Context,
	uow ProviderTypeUoW,
	caller user.User,
	providerTypeID int64,
) (domainjob.Job, error) {
	ownerTeamID, err := uow.PermissionRepo().GetOwnerTeamID(ctx, meta.EntityTypeProviderType, providerTypeID)
	if err != nil {
		return domainjob.Job{}, err
	}
	jb, err := joblock.Schedule(
		ctx,
		joblock.ProviderTypeLocker(uow.ProviderTypeRepo()),
		uow.JobRepo(),
		uow.JobRunner(),
		joblock.ScheduleInput{
			EntityID:   providerTypeID,
			StartedBy:  caller.AsLink(),
			OwnerTeams: []int64{ownerTeamID},
			Args:       &ProviderTypeSchemaSyncArgs{ProviderTypeID: providerTypeID},
		},
	)
	if err != nil {
		return domainjob.Job{}, fmt.Errorf("failed to schedule provider type schema sync job: %w", err)
	}
	return jb, nil
}

func (s *ProviderTypeService) Delete(ctx context.Context, caller user.User, id int64) error {
	return s.withUoWTX(ctx, func(uow ProviderTypeUoW) error {
		item, err := uow.ProviderTypeRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, item.Obj); err != nil {
			return err
		}
		return uow.ProviderTypeRepo().Delete(ctx, id)
	})
}

func (s *ProviderTypeService) DeletePreview(
	ctx context.Context,
	caller user.User,
	id int64,
) (res meta.DeletePreview, e error) {
	e = s.withUoW(ctx, func(uow ProviderTypeUoW) error {
		item, err := uow.ProviderTypeRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, item.Obj); err != nil {
			return err
		}
		impact, err := uow.ProviderTypeRepo().GetDeletePreview(ctx, id)
		if err != nil {
			return err
		}
		res = meta.NewDeletePreview(
			meta.DeletePreviewTarget{
				Entity: meta.EntityTypeProviderType,
				ID:     item.Obj.ID,
				Name:   item.Obj.Name,
			},
			impact,
		)
		return nil
	})
	return res, e
}

func mapProviderTypes(items []meta.WithMeta[domainprovider.ProviderType]) []ProviderTypeBrief {
	res := make([]ProviderTypeBrief, 0, len(items))
	for _, item := range items {
		res = append(res, mapProviderTypeBrief(item))
	}
	return res
}

func mapProviderTypeBrief(item meta.WithMeta[domainprovider.ProviderType]) ProviderTypeBrief {
	return ProviderTypeBrief{
		ID:          item.Obj.ID,
		Infra:       item.GetLink("Infra"),
		Name:        item.Obj.Name,
		Link:        item.Obj.Link,
		Version:     item.Obj.Version,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
		LockedByJob: item.Obj.LockedByJob,
	}
}

func mapProviderType(item meta.WithMeta[domainprovider.ProviderType]) (ProviderType, error) {
	schema, err := item.Obj.EffectiveSchema()
	if err != nil {
		return ProviderType{}, err
	}
	return ProviderType{
		ProviderTypeBrief: mapProviderTypeBrief(item),
		Schema:            schema,
		SecretOverrides:   item.Obj.SecretOverrides,
	}, nil
}
