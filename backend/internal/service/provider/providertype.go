package provider

import (
	"context"
	"fmt"
	"slices"

	domainaudit "github.com/amyasnikov/infrabuf/internal/domain/audit"
	domaininfra "github.com/amyasnikov/infrabuf/internal/domain/infra"
	domainjob "github.com/amyasnikov/infrabuf/internal/domain/job"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	domainprovider "github.com/amyasnikov/infrabuf/internal/domain/provider"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/internal/service"
	"github.com/amyasnikov/infrabuf/internal/service/joblock"
	"github.com/amyasnikov/infrabuf/internal/service/jobs"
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
	opts = append(opts, repository.WithInfraID(infraID))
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
		if err := scheduleNewProviderTypeSchemaSync(ctx, uow, caller, item.Obj.ID); err != nil {
			return err
		}
		res = ProviderTypeCreateResponse{
			ID:    item.Obj.ID,
			Infra: item.GetLink("Infra"),
			Name:  item.Obj.Name,
		}
		changes, err := domainaudit.BuildChanges(meta.EntityTypeProviderType, item.Obj.ID, nil, item.Obj)
		if err != nil {
			return err
		}
		return recordProviderTypeAudit(ctx, uow, caller, infraID, item.Obj, domainaudit.ActionCreate, domainaudit.Diff{
			Changes: changes,
		})
	})
	return res, e
}

func scheduleNewProviderTypeSchemaSync(
	ctx context.Context,
	uow ProviderTypeUoW,
	caller user.User,
	providerTypeID int64,
) error {
	ownerTeamID, err := uow.PermissionRepo().GetOwnerTeamID(ctx, meta.EntityTypeProviderType, providerTypeID)
	if err != nil {
		return err
	}
	jb, err := uow.JobRunner().RunJob(
		ctx,
		caller.AsLink(),
		[]int64{ownerTeamID},
		&ProviderTypeSchemaSyncArgs{
			ProviderTypeID: providerTypeID,
		})
	if err != nil {
		return fmt.Errorf("failed to schedule provider type schema sync job: %w", err)
	}
	return joblock.SetForNew(ctx, joblock.ProviderTypeLocker(uow.ProviderTypeRepo()), providerTypeID, jb.ID)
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
			if _, err := scheduleProviderTypeSchemaSync(ctx, uow, caller, id); err != nil {
				return err
			}
		}
		auditChanges, err := domainaudit.BuildChanges(meta.EntityTypeProviderType, pt.ID, item.Obj, pt)
		if err != nil {
			return err
		}
		return recordProviderTypeAudit(
			ctx, uow, caller, item.GetLink("Infra").ID, pt, domainaudit.ActionUpdate, domainaudit.Diff{
				Changes: auditChanges,
			},
		)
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
		if err := recordProviderTypeSchemaSync(ctx, uow, caller, item.GetLink("Infra").ID, item.Obj, jb); err != nil {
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
		changes, err := domainaudit.BuildChanges(meta.EntityTypeProviderType, item.Obj.ID, item.Obj, nil)
		if err != nil {
			return err
		}
		preview, err := s.deletePreview(ctx, uow, item.Obj)
		if err != nil {
			return err
		}
		changes = append(changes, domainaudit.ChangesFromDeletePreview(preview)...)
		if err := recordProviderTypeAudit(
			ctx, uow, caller, item.GetLink("Infra").ID, item.Obj, domainaudit.ActionDelete, domainaudit.Diff{
				Changes: changes,
			},
		); err != nil {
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
		res, err = s.deletePreview(ctx, uow, item.Obj)
		return err
	})
	return res, e
}

func (s *ProviderTypeService) deletePreview(
	ctx context.Context,
	uow ProviderTypeUoW,
	pt domainprovider.ProviderType,
) (meta.DeletePreview, error) {
	impact, err := uow.ProviderTypeRepo().GetDeletePreview(ctx, pt.ID)
	if err != nil {
		return meta.DeletePreview{}, err
	}
	return meta.NewDeletePreview(
		meta.DeletePreviewTarget{Entity: meta.EntityTypeProviderType, ID: pt.ID, Name: pt.Name},
		impact,
	), nil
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
