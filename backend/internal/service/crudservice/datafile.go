package crudservice

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

type DataFileService struct {
	uow DataFileUoW
}

func (s *DataFileService) List(ctx context.Context, ds_id int64, page int, pageSize int) (ListContainer[DataFileBrief], error) {
	count, err := s.uow.DataFileRepo().CountByDataSourceID(ctx, ds_id)
	if err != nil {
		return ListContainer[DataFileBrief]{}, err
	}
	items, err := s.uow.DataFileRepo().GetBriefByDataSourceIDPage(ctx, ds_id, page, pageSize)
	if err != nil {
		return ListContainer[DataFileBrief]{}, err
	}
	return ListContainer[DataFileBrief]{
		Total: count,
		Page: page,
		PageSize: pageSize,
		Items: mapDataFilesBrief(items),
	}, nil
}

func (s *DataFileService) GetByID(ctx context.Context, id int64) (DataFileFull, error) {
	item, err := s.uow.DataFileRepo().GetByID(ctx, id)
	if err != nil {
		return DataFileFull{}, err
	}
	s.uow.DataFileRepo().FillContents(ctx, &item.Obj)
	brief := mapDataFileBrief(item)
	return DataFileFull{
		DataFileBrief: brief,
		Data: item.Obj.Data,
	}, nil
}

func (s *DataFileService) Create(ctx context.Context, ds_id int64, request DataFileCreateRequest) (DataFileCreateResponse, error) {
	if err := s.checkDataSourceLocal(ctx, ds_id); err != nil {
		return DataFileCreateResponse{}, err
	}
	datafile := datasource.DataFile{
		Path: request.Path,
		Data: request.Data,
	}
	if err := datafile.Validate(); err != nil {
		return DataFileCreateResponse{}, err
	}
	metaDatafile, err := s.uow.DataFileRepo().Create(ctx, ds_id, datafile)
	if err != nil {
		return DataFileCreateResponse{}, err
	}
	return DataFileCreateResponse{
		ID: metaDatafile.Obj.ID,
		Path: metaDatafile.Obj.Path,
		Checksum: metaDatafile.Obj.Checksum,
	}, nil
}

func (s *DataFileService) checkDataSourceLocal(ctx context.Context, dsID int64) error {
	ds, err := s.uow.DataSourceRepo().GetByID(ctx, dsID)
	if err != nil {
		return err
	}
	if ds.Obj.Type != datasource.DataSourceTypeLocal {
		return meta.NewEntityValErrorGeneral("Data File", "Data source is not a local data source")
	}
	return nil
}

func (s *DataFileService) Update(ctx context.Context, ds_id int64, id int64, request DataFileUpdateRequest) error {
	datafile, err := s.uow.DataFileRepo().GetByID(ctx, id)
	if err != nil {
		return err
	}
	if err := s.checkDataSourceLocal(ctx, ds_id); err != nil {
		return err
	}
	if request.Path != nil {
		datafile.Obj.Path = *request.Path
	}
	if request.Data != nil {
		datafile.Obj.Data = *request.Data
	}
	if err := datafile.Obj.Validate(); err != nil {
		return err
	}
	return s.uow.DataFileRepo().Update(ctx, datafile.Obj)
}

func (s *DataFileService) Delete(ctx context.Context, ds_id int64, id int64) error {
	if err := s.checkDataSourceLocal(ctx, ds_id); err != nil {
		return err
	}
	return s.uow.DataFileRepo().Delete(ctx, id)
}

func mapDataFilesBrief(items []meta.WithMeta[datasource.DataFile]) []DataFileBrief {
	res := make([]DataFileBrief, len(items))
	for i, item := range items {
		res[i] = mapDataFileBrief(item)
	}
	return res
}

func mapDataFileBrief(item meta.WithMeta[datasource.DataFile]) DataFileBrief {
	return DataFileBrief{
		ID: item.Obj.ID,
		Path: item.Obj.Path,
		Checksum: item.Obj.Checksum,
		IsUsed: item.Obj.IsUsed,
		CreatedAt: item.CreatedAt,
		UpdatedAt: item.UpdatedAt,
	}
}