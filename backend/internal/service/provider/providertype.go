package provider

import (
	"context"
	"fmt"

	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	domainprovider "github.com/amyasnikov/iacinator/internal/domain/provider"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/infra/worker"
	portsjobrunner "github.com/amyasnikov/iacinator/internal/ports/jobrunner"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
	"github.com/amyasnikov/iacinator/internal/service/jobs"
)

type ProviderTypeService struct {
	withUoW    withProviderTypeUoWFunc
	withUoWTX  withProviderTypeUoWFunc
	jobRunner  portsjobrunner.JobRunner
	authorizer infraOwnerAuthorizer
}

func NewProviderTypeService(
	withReadUoW, withWriteUoW withProviderTypeUoWFunc,
	jobRunner portsjobrunner.JobRunner,
	authorizer infraOwnerAuthorizer,
) *ProviderTypeService {
	return &ProviderTypeService{
		withUoW:    withReadUoW,
		withUoWTX:  withWriteUoW,
		jobRunner:  jobRunner,
		authorizer: authorizer,
	}
}

func (s *ProviderTypeService) List(
	ctx context.Context,
	caller user.User,
	infraID int64,
	opts ...repository.QueryOption,
) (res service.ListContainer[ProviderType], e error) {
	all := append([]repository.QueryOption{repository.WithInfraID(infraID)}, opts...)
	e = s.withUoW(ctx, func(uow ProviderTypeUoW) error {
		if err := s.authorizer.RequireAnyGrantee(
			ctx,
			uow.PermissionRepo(),
			caller,
			domaininfra.Infra{ID: infraID},
		); err != nil {
			return err
		}
		count, err := uow.ProviderTypeRepo().Count(ctx, all...)
		if err != nil {
			return err
		}
		list, err := uow.ProviderTypeRepo().GetList(ctx, all...)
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
		if err := s.authorizer.RequireAnyGrantee(ctx, uow.PermissionRepo(), caller, item.Obj); err != nil {
			return err
		}
		res = mapProviderType(item)
		return nil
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
			SchemaIsSyncing: true,
		}
		if err := pt.Validate(); err != nil {
			return err
		}
		item, err := uow.ProviderTypeRepo().Create(ctx, infraID, pt)
		if err != nil {
			return err
		}
		jb, err := s.jobRunner.RunJob(ctx, &worker.ProviderTypeSchemaSyncArgs{
			ProviderTypeID: item.Obj.ID,
		})
		if err != nil {
			return fmt.Errorf("failed to schedule provider type schema sync job: %w", err)
		}
		if err := uow.ProviderTypeRepo().UpdateFields(
			ctx, item.Obj.ID, repository.Field{Name: "last_sync_job_id", Value: jb.ID},
		); err != nil {
			return fmt.Errorf("failed to set last_sync_job_id: %w", err)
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
		if item.Obj.SchemaIsSyncing {
			return meta.NewEntityValErrorGeneral(
				"Provider Type",
				"editing is prohibited while schema is syncing",
			)
		}

		pt := item.Obj
		changes := []repository.ProviderTypeField{}
		if request.Version != nil && *request.Version != item.Obj.Version {
			pt.Version = *request.Version
			pt.SchemaIsSyncing = true
			changes = append(
				changes,
				repository.ProviderTypeFieldVersion,
				repository.ProviderTypeFieldSchemaIsSyncing,
			)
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
		jb, err := s.jobRunner.RunJob(ctx, &worker.ProviderTypeSchemaSyncArgs{
			ProviderTypeID: id,
		})
		if err != nil {
			return fmt.Errorf("failed to schedule provider type schema sync job: %w", err)
		}
		if err := uow.ProviderTypeRepo().UpdateFields(
			ctx, id, repository.Field{Name: "last_sync_job_id", Value: jb.ID},
		); err != nil {
			return fmt.Errorf("failed to set last_sync_job_id: %w", err)
		}
		return nil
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
		if item.Obj.SchemaIsSyncing {
			return meta.NewEntityValErrorGeneral(
				"Provider Type",
				"schema sync is already in progress",
			)
		}
		if err := uow.ProviderTypeRepo().UpdateFields(
			ctx, id, repository.Field{Name: "schema_is_syncing", Value: true},
		); err != nil {
			return fmt.Errorf("failed to set schema_is_syncing: %w", err)
		}
		jb, err := s.jobRunner.RunJob(ctx, &worker.ProviderTypeSchemaSyncArgs{
			ProviderTypeID: id,
		})
		if err != nil {
			return fmt.Errorf("failed to schedule provider type schema sync job: %w", err)
		}
		if err := uow.ProviderTypeRepo().UpdateFields(
			ctx, id, repository.Field{Name: "last_sync_job_id", Value: jb.ID},
		); err != nil {
			return fmt.Errorf("failed to set last_sync_job_id: %w", err)
		}
		res, err = jobs.MapJob(jb)
		return err
	})
	return res, e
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

func mapProviderTypes(items []meta.WithMeta[domainprovider.ProviderType]) []ProviderType {
	res := make([]ProviderType, 0, len(items))
	for _, item := range items {
		res = append(res, mapProviderType(item))
	}
	return res
}

func mapProviderType(item meta.WithMeta[domainprovider.ProviderType]) ProviderType {
	return ProviderType{
		ID:              item.Obj.ID,
		Infra:           item.GetLink("Infra"),
		Name:            item.Obj.Name,
		Link:            item.Obj.Link,
		Version:         item.Obj.Version,
		Schema:          item.Obj.Schema,
		SchemaIsSyncing: item.Obj.SchemaIsSyncing,
		CreatedAt:       item.CreatedAt,
		UpdatedAt:       item.UpdatedAt,
		LastSyncJob:     item.GetLink("LastSyncJob"),
	}
}
