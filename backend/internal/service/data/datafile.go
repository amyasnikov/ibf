package data

import (
	"context"

	"github.com/amyasnikov/infrabuf/internal/domain/datasource"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/internal/service"
	serviceaudit "github.com/amyasnikov/infrabuf/internal/service/audit"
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
	opts = append(opts, repository.WithDataSourceID(dsID))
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
		ds, err := s.getAndCheckDataSource(ctx, dsID, uow)
		if err != nil {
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
		at := serviceaudit.DataSourcePlacement(ds.Obj, ds.GetLink("Team"))
		return serviceaudit.NewRecorder(uow.AuditRepo(), caller, at).Created(ctx, metaDatafile.Obj)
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
) (meta.WithMeta[datasource.GenericDataSource], error) {
	ds, err := uow.DataSourceRepo().GetByID(ctx, dsID)
	if err != nil {
		return ds, err
	}
	return ds, s.checkDataSource(ds.Obj)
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
		ds, err := s.getAndCheckDataSource(ctx, dsLink.ID, uow)
		if err != nil {
			return err
		}
		before := datafile.Obj
		applyDataFileUpdate(&datafile.Obj, request)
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
		changes := dataFileUpdateFields(before, datafile.Obj)
		if len(changes) == 0 {
			return meta.NewEntityValErrorGeneral("Data File", "no changes to update")
		}
		if err := uow.DataFileRepo().Update(ctx, datafile.Obj, changes...); err != nil {
			return err
		}
		at := serviceaudit.DataSourcePlacement(ds.Obj, ds.GetLink("Team"))
		return serviceaudit.NewRecorder(uow.AuditRepo(), caller, at).Updated(ctx, before, datafile.Obj)
	})
}

func applyDataFileUpdate(datafile *datasource.DataFile, request DataFileUpdateRequest) {
	if request.Path != nil {
		datafile.Path = *request.Path
	}
	if request.Data != nil {
		datafile.Data = []byte(*request.Data)
	}
}

func dataFileUpdateFields(before, after datasource.DataFile) []repository.DataFileField {
	changes := []repository.DataFileField{}
	if before.Path != after.Path {
		changes = append(changes, repository.DataFileFieldPath)
	}
	if before.Checksum != after.Checksum {
		changes = append(changes, repository.DataFileFieldData, repository.DataFileFieldChecksum)
	}
	return changes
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
		datafile, err := uow.DataFileRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		at := serviceaudit.DataSourcePlacement(ds.Obj, ds.GetLink("Team"))
		recorder := serviceaudit.NewRecorder(uow.AuditRepo(), caller, at)
		if err := recorder.Deleted(ctx, datafile.Obj, meta.DeletePreview{}); err != nil {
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
		ID:         item.Obj.ID,
		Path:       item.Obj.Path,
		Checksum:   item.Obj.Checksum,
		DataSource: item.GetLink("DataSource"),
		CreatedAt:  item.CreatedAt,
		UpdatedAt:  item.UpdatedAt,
	}
}
