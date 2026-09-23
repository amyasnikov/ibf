package data

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
)

type DataFileService struct {
	withUoW    withDataFileUoW
	withUoWTX  withDataFileUoW
	authorizer infraOwnerAuthorizer
}

func NewDataFileService(
	withReadUoW withDataFileUoW,
	withWriteUoW withDataFileUoW,
	authorizer infraOwnerAuthorizer,
) *DataFileService {
	return &DataFileService{
		withUoW:    withReadUoW,
		withUoWTX:  withWriteUoW,
		authorizer: authorizer,
	}
}

func (s *DataFileService) List(
	ctx context.Context,
	caller user.User,
	dsID int64,
	qset repository.QueryOptionSet,
) (res service.ListContainer[DataFileBrief], e error) {
	opts, err := qset.QueryOptions()
	if err != nil {
		return res, err
	}
	opts = append([]repository.QueryOption{repository.WithDataSourceID(dsID)}, opts...)
	e = s.withUoW(ctx, func(uow DataFileUoW) error {
		if err := s.authorizer.RequireAnyConsumer(
			ctx,
			uow.PermissionRepo(),
			caller,
			datasource.GenericDataSource{ID: dsID},
		); err != nil {
			return err
		}
		count, err := uow.DataFileRepo().Count(ctx, opts...)
		if err != nil {
			return err
		}
		list, err := uow.DataFileRepo().GetList(ctx, opts...)
		if err != nil {
			return err
		}
		mapped := mapDataFilesBrief(list.Items)
		res = service.NewListContainer(count, list.Page, list.PageSize, mapped)
		return nil
	})
	return res, e
}

func (s *DataFileService) GetByID(ctx context.Context, caller user.User, id int64) (res DataFileFull, e error) {
	e = s.withUoW(ctx, func(uow DataFileUoW) error {
		item, err := uow.DataFileRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireAnyConsumer(ctx, uow.PermissionRepo(), caller, item.Obj); err != nil {
			return err
		}
		err = uow.DataFileRepo().FillContents(ctx, &item.Obj)
		if err != nil {
			return err
		}
		brief := mapDataFileBrief(item)
		res = DataFileFull{
			DataFileBrief: brief,
			Data:          string(item.Obj.Data),
		}
		return nil
	})
	return res, e
}

func (s *DataFileService) Create(
	ctx context.Context,
	caller user.User,
	dsID int64,
	request DataFileCreateRequest,
) (res DataFileCreateResponse, e error) {
	e = s.withUoWTX(ctx, func(uow DataFileUoW) error {
		if err := s.authorizer.RequireOwner(
			ctx,
			uow.PermissionRepo(),
			caller,
			datasource.GenericDataSource{ID: dsID},
		); err != nil {
			return err
		}
		if err := s.getAndCheckDataSource(ctx, dsID, uow); err != nil {
			return err
		}
		datafile := datasource.DataFile{
			Path: request.Path,
			Data: []byte(request.Data),
		}
		if err := datafile.SetContentsValidator(
			datasource.ContentsValidatorType(request.ValidateContents),
		); err != nil {
			return err
		}
		if err := datafile.Validate(); err != nil {
			return err
		}
		metaDatafile, err := uow.DataFileRepo().Create(ctx, dsID, datafile)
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

func (s *DataFileService) checkDataSource(ds datasource.GenericDataSource) error {
	if ds.Type != datasource.DataSourceTypeLocal {
		return meta.NewEntityValErrorGeneral("Data File", "Data source is not a local data source")
	}
	return nil
}

func (s *DataFileService) getAndCheckDataSource(
	ctx context.Context,
	dsID int64,
	uow DataFileUoW,
) error {
	ds, err := uow.DataSourceRepo().GetByID(ctx, dsID)
	if err != nil {
		return err
	}
	return s.checkDataSource(ds.Obj)
}

func (s *DataFileService) Update(
	ctx context.Context,
	caller user.User,
	id int64,
	request DataFileUpdateRequest,
) error {
	return s.withUoWTX(ctx, func(uow DataFileUoW) error {
		datafile, err := uow.DataFileRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, datafile.Obj); err != nil {
			return err
		}
		dsLink := datafile.GetLink("DataSource")
		if dsLink.IsEmpty() {
			return meta.NewEntityValErrorGeneral("Data File", "Data source not found")
		}
		if err := s.getAndCheckDataSource(ctx, dsLink.ID, uow); err != nil {
			return err
		}
		changes := []repository.DataFileField{}
		if request.Path != nil {
			datafile.Obj.Path = *request.Path
			changes = append(changes, repository.DataFileFieldPath)
		}
		if request.Data != nil {
			datafile.Obj.Data = []byte(*request.Data)
			changes = append(
				changes,
				repository.DataFileFieldData,
				repository.DataFileFieldChecksum,
			)
		}
		if len(changes) == 0 {
			return meta.NewEntityValErrorGeneral("Data File", "no changes to update")
		}
		if request.Data == nil {
			if err := uow.DataFileRepo().FillContents(ctx, &datafile.Obj); err != nil {
				return err
			}
		}
		if err := datafile.Obj.SetContentsValidator(
			datasource.ContentsValidatorType(request.ValidateContents),
		); err != nil {
			return err
		}
		if err := datafile.Obj.Validate(); err != nil {
			return err
		}
		return uow.DataFileRepo().Update(ctx, datafile.Obj, changes...)
	})
}

func (s *DataFileService) Delete(ctx context.Context, caller user.User, id int64) error {
	return s.withUoWTX(ctx, func(uow DataFileUoW) error {
		if err := s.authorizer.RequireOwner(
			ctx,
			uow.PermissionRepo(),
			caller,
			datasource.DataFile{ID: id},
		); err != nil {
			return err
		}
		ds, err := uow.DataSourceRepo().GetByDataFileID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.checkDataSource(ds.Obj); err != nil {
			return err
		}
		return uow.DataFileRepo().Delete(ctx, id)
	})
}

func (s *DataFileService) DeletePreview(
	ctx context.Context,
	caller user.User,
	id int64,
) (res meta.DeletePreview, e error) {
	e = s.withUoW(ctx, func(uow DataFileUoW) error {
		datafile, err := uow.DataFileRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, datafile.Obj); err != nil {
			return err
		}
		ds, err := uow.DataSourceRepo().GetByDataFileID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.checkDataSource(ds.Obj); err != nil {
			return err
		}
		impact, err := uow.DataFileRepo().GetDeletePreview(ctx, id)
		if err != nil {
			return err
		}
		res = meta.NewDeletePreview(
			meta.DeletePreviewTarget{
				Entity: meta.EntityTypeDataFile,
				ID:     datafile.Obj.ID,
				Name:   datafile.Obj.Path,
			},
			impact,
		)
		return nil
	})
	return res, e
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
		ID:         item.Obj.ID,
		Path:       item.Obj.Path,
		Checksum:   item.Obj.Checksum,
		DataSource: item.GetLink("DataSource"),
		CreatedAt:  item.CreatedAt,
		UpdatedAt:  item.UpdatedAt,
	}
}
