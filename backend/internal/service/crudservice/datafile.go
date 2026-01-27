package crudservice

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

type DataFileService struct {
	withUoW   WithDataFileUoW
	withUoWTX WithDataFileUoW
}

func (s *DataFileService) List(ctx context.Context, ds_id int64, page int, pageSize int) (res ListContainer[DataFileBrief], e error) {
	e = s.withUoW(ctx, func(uow DataFileUoW) error {
		count, err := uow.DataFileRepo().CountByDataSourceID(ctx, ds_id)
		if err != nil {
			return err
		}
		items, err := uow.DataFileRepo().GetBriefByDataSourceIDPage(ctx, ds_id, page, pageSize)
		if err != nil {
			return err
		}
		res = ListContainer[DataFileBrief]{
			Total:    count,
			Page:     page,
			PageSize: pageSize,
			Items:    mapDataFilesBrief(items),
		}
		return nil
	})
	return res, e
}

func (s *DataFileService) GetByID(ctx context.Context, id int64) (res DataFileFull, e error) {
	e = s.withUoW(ctx, func(uow DataFileUoW) error {
		item, err := uow.DataFileRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		err = uow.DataFileRepo().FillContents(ctx, &item.Obj)
		if err != nil {
			return err
		}
		brief := mapDataFileBrief(item)
		res = DataFileFull{
			DataFileBrief: brief,
			Data:          item.Obj.Data,
		}
		return nil
	})
	return res, e
}

func (s *DataFileService) Create(ctx context.Context, ds_id int64, request DataFileCreateRequest) (res DataFileCreateResponse, e error) {
	e = s.withUoWTX(ctx, func(uow DataFileUoW) error {
		if err := s.checkDataSourceLocal(ctx, ds_id, uow); err != nil {
			return err
		}
		datafile := datasource.DataFile{
			Path: request.Path,
			Data: request.Data,
		}
		if err := datafile.Validate(); err != nil {
			return err
		}
		metaDatafile, err := uow.DataFileRepo().Create(ctx, ds_id, datafile)
		if err != nil {
			return err
		}
		res = DataFileCreateResponse{
			ID:       metaDatafile.Obj.ID,
			Path:     metaDatafile.Obj.Path,
			Checksum: metaDatafile.Obj.Checksum,
		}
		return nil
	})
	return res, e
}

func (s *DataFileService) checkDataSourceLocal(ctx context.Context, dsID int64, uow DataFileUoW) error {
	ds, err := uow.DataSourceRepo().GetByID(ctx, dsID)
	if err != nil {
		return err
	}
	if ds.Obj.Type != datasource.DataSourceTypeLocal {
		return meta.NewEntityValErrorGeneral("Data File", "Data source is not a local data source")
	}
	return nil
}

func (s *DataFileService) Update(ctx context.Context, ds_id int64, id int64, request DataFileUpdateRequest) error {
	return s.withUoWTX(ctx, func(uow DataFileUoW) error {
		datafile, err := uow.DataFileRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.checkDataSourceLocal(ctx, ds_id, uow); err != nil {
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
		return uow.DataFileRepo().Update(ctx, datafile.Obj)
	})
}

func (s *DataFileService) Delete(ctx context.Context, ds_id int64, id int64) error {
	return s.withUoWTX(ctx, func(uow DataFileUoW) error {
		if err := s.checkDataSourceLocal(ctx, ds_id, uow); err != nil {
			return err
		}
		return uow.DataFileRepo().Delete(ctx, id)
	})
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
		ID:        item.Obj.ID,
		Path:      item.Obj.Path,
		Checksum:  item.Obj.Checksum,
		IsUsed:    item.Obj.IsUsed,
		CreatedAt: item.CreatedAt,
		UpdatedAt: item.UpdatedAt,
	}
}
