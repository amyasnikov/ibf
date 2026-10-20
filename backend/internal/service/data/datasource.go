package data

import (
	"context"
	"fmt"
	"maps"

	domainaudit "github.com/amyasnikov/infrabuf/internal/domain/audit"
	"github.com/amyasnikov/infrabuf/internal/domain/datasource"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/team"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/internal/service"
	"github.com/amyasnikov/infrabuf/internal/service/joblock"
	"github.com/amyasnikov/infrabuf/internal/service/jobs"
)

type DataSourceService struct {
	withUoW    withDataSourceUoW
	withUoWTX  withDataSourceUoW
	authorizer infraOwnerAuthorizer
}

func NewDataSourceService(
	withReadUoW withDataSourceUoW,
	withWriteUoW withDataSourceUoW,
	authorizer infraOwnerAuthorizer,
) *DataSourceService {
	return &DataSourceService{
		withUoW:    withReadUoW,
		withUoWTX:  withWriteUoW,
		authorizer: authorizer,
	}
}

func (s *DataSourceService) List(
	ctx context.Context,
	caller user.User,
	teamID int64,
	qset repository.QueryOptionSet,
) (res service.ListContainer[DataSourceBrief], e error) {
	opts, err := qset.QueryOptions()
	if err != nil {
		return res, err
	}
	opts = append(opts, repository.WithTeamID(teamID))
	e = s.withUoW(ctx, func(uow DataSourceUoW) error {
		if err := s.authorizer.RequireOwner(
			ctx,
			uow.PermissionRepo(),
			caller,
			team.Team{ID: teamID},
		); err != nil {
			return err
		}
		count, err := uow.DataSourceRepo().Count(ctx, opts...)
		if err != nil {
			return err
		}
		list, err := uow.DataSourceRepo().GetList(ctx, opts...)
		if err != nil {
			return err
		}
		mapped := mapDataSources(list.Items)
		res = service.NewListContainer(count, list.Page, list.PageSize, mapped)
		return nil
	})
	return res, e
}

func (s *DataSourceService) GetByID(ctx context.Context, caller user.User, id int64) (res DataSource, e error) {
	e = s.withUoW(ctx, func(uow DataSourceUoW) error {
		item, err := uow.DataSourceRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireAnyConsumer(ctx, uow.PermissionRepo(), caller, item.Obj); err != nil {
			return err
		}
		res = mapDataSource(item)
		return nil
	})
	return res, e
}

func (s *DataSourceService) Create(
	ctx context.Context,
	caller user.User,
	teamID int64,
	request DataSourceCreateRequest,
) (res DataSourceCreateResponse, e error) {
	e = s.withUoWTX(ctx, func(uow DataSourceUoW) error {
		if err := s.authorizer.RequireOwner(
			ctx,
			uow.PermissionRepo(),
			caller,
			team.Team{ID: teamID},
		); err != nil {
			return err
		}
		typ, err := datasource.ParseDataSourceType(request.Type)
		if err != nil {
			return meta.NewEntityValErrorField("Data Source", "type", err.Error())
		}
		ds := datasource.GenericDataSource{
			Name:       request.Name,
			Type:       typ,
			TypeValues: request.TypeValues,
		}
		if err := ds.Validate(); err != nil {
			return err
		}
		metaDS, err := uow.DataSourceRepo().Create(ctx, teamID, ds)
		if err != nil {
			return err
		}
		res = DataSourceCreateResponse{
			ID:   metaDS.Obj.ID,
			Team: metaDS.GetLink("Team"),
			Name: metaDS.Obj.Name,
		}
		diff, err := dataSourceAuditDiff(nil, &metaDS.Obj)
		if err != nil {
			return err
		}
		return recordDataSourceAudit(
			ctx, uow.AuditRepo(), caller, metaDS.GetLink("Team"), metaDS.Obj, domainaudit.ActionCreate, diff,
		)
	})
	return res, e
}

func (s *DataSourceService) Update(
	ctx context.Context,
	caller user.User,
	id int64,
	request DataSourceUpdateRequest,
) error {
	return s.withUoWTX(ctx, func(uow DataSourceUoW) error {
		changes := []repository.DataSourceField{}
		ds, err := uow.DataSourceRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, ds.Obj); err != nil {
			return err
		}
		before := ds.Obj
		before.TypeValues = maps.Clone(ds.Obj.TypeValues)
		if request.Name != nil {
			ds.Obj.Name = *request.Name
			changes = append(changes, repository.DataSourceFieldName)
		}
		if ds.Obj.Type != datasource.DataSourceTypeLocal {
			typeValuesChanged := false
			for k, v := range request.TypeValues {
				if _, ok := ds.Obj.TypeValues[k]; ok {
					ds.Obj.TypeValues[k] = v
					typeValuesChanged = true
				}
			}
			if typeValuesChanged {
				changes = append(changes, repository.DataSourceFieldTypeValues)
			}
		}
		if len(changes) == 0 {
			return meta.NewEntityValErrorGeneral("Data Source", "no changes to update")
		}
		if err := ds.Obj.Validate(); err != nil {
			return err
		}
		if err := uow.DataSourceRepo().Update(ctx, ds.Obj, changes...); err != nil {
			return err
		}
		diff, err := dataSourceAuditDiff(&before, &ds.Obj)
		if err != nil {
			return err
		}
		return recordDataSourceAudit(
			ctx, uow.AuditRepo(), caller, ds.GetLink("Team"), ds.Obj, domainaudit.ActionUpdate, diff,
		)
	})
}

func (s *DataSourceService) Delete(ctx context.Context, caller user.User, id int64) error {
	return s.withUoWTX(ctx, func(uow DataSourceUoW) error {
		ds, err := uow.DataSourceRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, ds.Obj); err != nil {
			return err
		}
		diff, err := dataSourceAuditDiff(&ds.Obj, nil)
		if err != nil {
			return err
		}
		preview, err := s.deletePreview(ctx, uow, ds.Obj)
		if err != nil {
			return err
		}
		diff.Changes = append(diff.Changes, domainaudit.ChangesFromDeletePreview(preview)...)
		if err := recordDataSourceAudit(
			ctx, uow.AuditRepo(), caller, ds.GetLink("Team"), ds.Obj, domainaudit.ActionDelete, diff,
		); err != nil {
			return err
		}
		return uow.DataSourceRepo().Delete(ctx, id)
	})
}

func (s *DataSourceService) DeletePreview(
	ctx context.Context,
	caller user.User,
	id int64,
) (res meta.DeletePreview, e error) {
	e = s.withUoW(ctx, func(uow DataSourceUoW) error {
		ds, err := uow.DataSourceRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, ds.Obj); err != nil {
			return err
		}
		res, err = s.deletePreview(ctx, uow, ds.Obj)
		return err
	})
	return res, e
}

func (s *DataSourceService) deletePreview(
	ctx context.Context,
	uow DataSourceUoW,
	ds datasource.GenericDataSource,
) (meta.DeletePreview, error) {
	impact, err := uow.DataSourceRepo().GetDeletePreview(ctx, ds.ID)
	if err != nil {
		return meta.DeletePreview{}, err
	}
	return meta.NewDeletePreview(
		meta.DeletePreviewTarget{Entity: meta.EntityTypeDataSource, ID: ds.ID, Name: ds.Name},
		impact,
	), nil
}

func mapDataSources(items []meta.WithMeta[datasource.GenericDataSource]) []DataSourceBrief {
	res := []DataSourceBrief{}
	for _, item := range items {
		res = append(res, mapDataSourceBrief(item))
	}
	return res
}

func mapDataSourceBrief(item meta.WithMeta[datasource.GenericDataSource]) DataSourceBrief {
	return DataSourceBrief{
		ID:            item.Obj.ID,
		Team:          item.GetLink("Team"),
		Name:          item.Obj.Name,
		Type:          item.Obj.Type.String(),
		Syncable:      item.Obj.IsSyncable(),
		CreatedAt:     item.CreatedAt,
		UpdatedAt:     item.UpdatedAt,
		DataFileCount: item.GetRelatedCounter("DataFile"),
		LockedByJob:   item.Obj.LockedByJob,
	}
}

func (s *DataSourceService) ScheduleSync(ctx context.Context, caller user.User, id int64) (res jobs.Job, e error) {
	e = s.withUoWTX(ctx, func(uow DataSourceUoW) error {
		ds, err := uow.DataSourceRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, ds.Obj); err != nil {
			return err
		}
		if err := ds.Obj.CheckIfSyncable(); err != nil {
			return err
		}
		team := ds.GetLink("Team")
		jb, err := joblock.Schedule(
			ctx,
			joblock.DataSourceLocker(uow.DataSourceRepo()),
			uow.JobRepo(),
			uow.JobRunner(),
			joblock.ScheduleInput{
				EntityID:   id,
				StartedBy:  caller.AsLink(),
				OwnerTeams: []int64{team.ID},
				Args:       &SyncArgs{DataSourceID: id},
			},
		)
		if err != nil {
			return fmt.Errorf("failed to schedule sync job: %w", err)
		}
		if err := recordDataSourceSync(ctx, uow.AuditRepo(), caller, team, ds.Obj, jb); err != nil {
			return err
		}
		res, err = jobs.MapJob(jb)
		return err
	})
	return res, e
}

func mapDataSource(item meta.WithMeta[datasource.GenericDataSource]) DataSource {
	typeValues := maps.Clone(item.Obj.TypeValues)
	delete(typeValues, "password")
	return DataSource{
		DataSourceBrief: mapDataSourceBrief(item),
		TypeValues:      typeValues,
	}
}
