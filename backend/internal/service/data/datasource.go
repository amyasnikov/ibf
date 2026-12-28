package data

import (
	"context"
	"fmt"
	"maps"
	"strings"

	"github.com/amyasnikov/ibf/internal/domain/datasource"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/domain/team"
	"github.com/amyasnikov/ibf/internal/domain/user"
	"github.com/amyasnikov/ibf/internal/ports/repository"
	"github.com/amyasnikov/ibf/internal/service"
	serviceaudit "github.com/amyasnikov/ibf/internal/service/audit"
	"github.com/amyasnikov/ibf/internal/service/joblock"
	"github.com/amyasnikov/ibf/internal/service/jobs"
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
		mapped, err := mapDataSource(item)
		if err != nil {
			return err
		}
		res = mapped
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
		at := serviceaudit.DataSourcePlacement(metaDS.Obj, metaDS.GetLink("Team"))
		return serviceaudit.NewRecorder(uow.AuditRepo(), caller, at).Created(ctx, metaDS.Obj)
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
			typeValuesChanged, err := applyDataSourceTypeValuesUpdate(&ds.Obj, request.TypeValues)
			if err != nil {
				return err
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
		at := serviceaudit.DataSourcePlacement(ds.Obj, ds.GetLink("Team"))
		return serviceaudit.NewRecorder(uow.AuditRepo(), caller, at).Updated(ctx, before, ds.Obj)
	})
}

func applyDataSourceTypeValuesUpdate(
	ds *datasource.GenericDataSource,
	updates map[string]any,
) (bool, error) {
	if ds.Type == datasource.DataSourceTypeREST {
		if headers, exists := updates["headers"]; exists {
			resolved, err := resolveRESTHeaderSecrets(*ds, headers)
			if err != nil {
				return false, err
			}
			updates = maps.Clone(updates)
			updates["headers"] = resolved
		}
	}
	changed := false
	for key, value := range updates {
		if _, exists := ds.TypeValues[key]; exists {
			ds.TypeValues[key] = value
			changed = true
		}
	}
	return changed, nil
}

func resolveRESTHeaderSecrets(ds datasource.GenericDataSource, raw any) (any, error) {
	headers, ok := raw.([]any)
	if !ok {
		return raw, nil
	}
	current, err := ds.AsRESTDataSource()
	if err != nil {
		return nil, err
	}
	existing := map[string]datasource.RESTHeader{}
	for _, header := range current.Headers {
		if header.Secret {
			existing[strings.ToLower(header.Name)] = header
		}
	}
	resolved := make([]any, len(headers))
	for i, rawHeader := range headers {
		header, ok := rawHeader.(map[string]any)
		if !ok {
			resolved[i] = rawHeader
			continue
		}
		header = maps.Clone(header)
		resolved[i] = header
		if err := retainRESTHeaderValue(header, existing, i); err != nil {
			return nil, err
		}
	}
	return resolved, nil
}

func retainRESTHeaderValue(
	header map[string]any,
	existing map[string]datasource.RESTHeader,
	index int,
) error {
	if _, supplied := header["value"]; supplied {
		return nil
	}
	secret := false
	if rawSecret, exists := header["secret"]; exists {
		value, ok := rawSecret.(bool)
		if !ok {
			return nil
		}
		secret = value
	}
	name, _ := header["name"].(string)
	current, exists := existing[strings.ToLower(name)]
	if secret && exists {
		header["value"] = current.Value
		return nil
	}
	return meta.NewEntityValErrorField(
		"Data Source", fmt.Sprintf("type_values.headers[%d].value", index), "is required",
	)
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
		preview, err := service.GetDeletePreview(ctx, uow.DataSourceRepo(), ds.Obj)
		if err != nil {
			return err
		}
		at := serviceaudit.DataSourcePlacement(ds.Obj, ds.GetLink("Team"))
		if err := serviceaudit.NewRecorder(uow.AuditRepo(), caller, at).Deleted(ctx, ds.Obj, preview); err != nil {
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
		res, err = service.GetDeletePreview(ctx, uow.DataSourceRepo(), ds.Obj)
		return err
	})
	return res, e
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
		jb, err := joblock.Schedule(
			ctx,
			joblock.DataSourceLocker(uow.DataSourceRepo()),
			uow.JobRepo(),
			uow.JobRunner(),
			joblock.ScheduleInput{
				EntityID:   id,
				StartedBy:  caller.AsLink(),
				OwnerTeams: []int64{ds.GetLink("Team").ID},
				Args:       &SyncArgs{DataSourceID: id},
			},
		)
		if err != nil {
			return fmt.Errorf("failed to schedule sync job: %w", err)
		}
		at := serviceaudit.DataSourcePlacement(ds.Obj, ds.GetLink("Team"))
		recorder := serviceaudit.NewRecorder(uow.AuditRepo(), caller, at)
		if err := recorder.Executed(ctx, ds.Obj, jb, SyncArgs{DataSourceID: id}); err != nil {
			return err
		}
		res, err = jobs.MapJob(jb)
		return err
	})
	return res, e
}

func mapDataSource(item meta.WithMeta[datasource.GenericDataSource]) (DataSource, error) {
	typeValues, err := item.Obj.PublicTypeValues()
	if err != nil {
		return DataSource{}, err
	}
	return DataSource{
		DataSourceBrief: mapDataSourceBrief(item),
		TypeValues:      typeValues,
	}, nil
}
