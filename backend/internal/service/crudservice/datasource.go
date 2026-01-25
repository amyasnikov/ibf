package crudservice

import (
	"context"
	"errors"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	"github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/infra/worker"
)


type DataSourceService struct {
	uow DataSourceUoW
	jobRunner JobRunner
}

func (s *DataSourceService) List(ctx context.Context, page int, pageSize int) (ListContainer[DataSource], error) {
	count, err := s.uow.DataSourceRepo().Count(ctx)
	if err != nil {
		return ListContainer[DataSource]{}, err
	}
	items, err := s.uow.DataSourceRepo().GetAllPage(ctx, page, pageSize)
	if err != nil {
		return ListContainer[DataSource]{}, err
	}
	return ListContainer[DataSource]{
		Total: count,
		Page: page,
		PageSize: pageSize,
		Items: mapDataSources(items),
	}, nil
}

func (s *DataSourceService) GetByID(ctx context.Context, id int64) (DataSource, error) {
	item, err := s.uow.DataSourceRepo().GetByID(ctx, id)
	if err != nil {
		return DataSource{}, err
	}
	return mapDataSource(item), nil
}


func (s *DataSourceService) Create(ctx context.Context, request DataSourceCreateRequest) (DataSourceCreateResponse, error) {
	typ, err := datasource.ParseDataSourceType(request.Type)
	if err != nil {
		return DataSourceCreateResponse{}, err
	}
	ds := datasource.GenericDataSource{
		Name: request.Name,
		Type: typ,
		TypeValues: request.TypeValues,
	}
	if err := ds.Validate(); err != nil {
		return DataSourceCreateResponse{}, err
	}
	metaDS, err := s.uow.DataSourceRepo().Create(ctx, ds)
	if err != nil {
		return DataSourceCreateResponse{}, err
	}
	return DataSourceCreateResponse{
		ID: metaDS.Obj.ID,
		Name: metaDS.Obj.Name,
	}, nil
}

func (s *DataSourceService) Update(ctx context.Context, id int64, request DataSourceUpdateRequest) error {
	changes := false
	ds, err := s.uow.DataSourceRepo().GetByID(ctx, id)
	if err != nil {
		return err
	}
	if request.Name != nil {
		ds.Obj.Name = *request.Name
		changes = true
	}
	if ds.Obj.Type != datasource.DataSourceTypeLocal {
		for k, v := range request.TypeValues {
			if _, ok := ds.Obj.TypeValues[k]; ok {
				ds.Obj.TypeValues[k] = v
				changes = true
			}
		}
	}
	if !changes {
		return errors.New("no changes to update")
	}
	return s.uow.DataSourceRepo().Update(ctx, ds.Obj)
}

func (s *DataSourceService) Delete(ctx context.Context, id int64) error {
	return s.uow.DataSourceRepo().Delete(ctx, id)
}

func mapDataSources(items []meta.WithMeta[datasource.GenericDataSource]) []DataSource {
	res := []DataSource{}
	for _, item := range items {
		res = append(res, mapDataSource(item))
	}
	return res
}

func (s *DataSourceService) ScheduleSync(ctx context.Context, id int64) (job.Job, error) {
	ds, err := s.uow.DataSourceRepo().GetByID(ctx, id)
	if err != nil {
		return job.Job{}, err
	}
	if !ds.Obj.SyncAvailable() {
		return job.Job{}, errors.New("data source is not syncable")
	}
	return s.jobRunner.RunJob(ctx, &worker.SyncArgs{
		DataSourceID: id,
	})
}

func mapDataSource(item meta.WithMeta[datasource.GenericDataSource]) DataSource {
	return DataSource{
		ID: item.Obj.ID,
		Name: item.Obj.Name,
		Type: item.Obj.Type.String(),
		TypeValues: item.Obj.TypeValues,
		CreatedAt: item.CreatedAt,
		UpdatedAt: item.UpdatedAt,
		DataFileCount: item.GetRelatedCounter("DataFile"),
	}
}