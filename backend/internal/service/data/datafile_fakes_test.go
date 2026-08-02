package data

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	domainjob "github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type fakeDataFileRepo struct {
	countFunc                  func(ctx context.Context, opts ...repository.QueryOption) (int, error)
	getListFunc                func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[datasource.DataFile], error)
	fillContentsFunc           func(ctx context.Context, df *datasource.DataFile) error
	bulkCreateFunc             func(ctx context.Context, datasourceId int64, datafiles []datasource.DataFile) error
	bulkUpdateFunc             func(ctx context.Context, datafiles []datasource.DataFile) error
	bulkDeleteFunc             func(ctx context.Context, ids []int64) error
	getByIDFunc                func(ctx context.Context, id int64) (meta.WithMeta[datasource.DataFile], error)
	getByDataSourceAndPathFunc func(
		ctx context.Context,
		dataSourceID int64,
		path string,
	) (meta.WithMeta[datasource.DataFile], error)
	createFunc           func(ctx context.Context, datasourceId int64, datafile datasource.DataFile) (meta.WithMeta[datasource.DataFile], error)
	updateFunc           func(ctx context.Context, datafile datasource.DataFile, fields ...repository.DataFileField) error
	getDeletePreviewFunc func(ctx context.Context, id int64) (meta.DeletePreviewImpact, error)
	deleteFunc           func(ctx context.Context, id int64) error
}

func (f fakeDataFileRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	if f.countFunc != nil {
		return f.countFunc(ctx, opts...)
	}
	panic("Count not implemented")
}

func (f fakeDataFileRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[datasource.DataFile]], error) {
	if f.getListFunc != nil {
		items, err := f.getListFunc(ctx, opts...)
		if err != nil {
			return repository.PaginatedList[meta.WithMeta[datasource.DataFile]]{}, err
		}
		spec := repository.NewQuerySpec(opts...)
		return repository.PaginatedList[meta.WithMeta[datasource.DataFile]]{
			Page:     spec.Page,
			PageSize: spec.PageSize,
			Items:    items,
		}, nil
	}
	panic("GetList not implemented")
}

func (f fakeDataFileRepo) FillContents(ctx context.Context, df *datasource.DataFile) error {
	if f.fillContentsFunc != nil {
		return f.fillContentsFunc(ctx, df)
	}
	panic("FillContents not implemented")
}

func (f fakeDataFileRepo) BulkCreate(ctx context.Context, datasourceId int64, datafiles []datasource.DataFile) error {
	if f.bulkCreateFunc != nil {
		return f.bulkCreateFunc(ctx, datasourceId, datafiles)
	}
	panic("BulkCreate not implemented")
}

func (f fakeDataFileRepo) BulkUpdate(ctx context.Context, datafiles []datasource.DataFile) error {
	if f.bulkUpdateFunc != nil {
		return f.bulkUpdateFunc(ctx, datafiles)
	}
	panic("BulkUpdate not implemented")
}

func (f fakeDataFileRepo) BulkDelete(ctx context.Context, ids []int64) error {
	if f.bulkDeleteFunc != nil {
		return f.bulkDeleteFunc(ctx, ids)
	}
	panic("BulkDelete not implemented")
}

func (f fakeDataFileRepo) GetByID(ctx context.Context, id int64) (meta.WithMeta[datasource.DataFile], error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeDataFileRepo) GetByDataSourceAndPath(
	ctx context.Context,
	dataSourceID int64,
	path string,
) (meta.WithMeta[datasource.DataFile], error) {
	if f.getByDataSourceAndPathFunc != nil {
		return f.getByDataSourceAndPathFunc(ctx, dataSourceID, path)
	}
	panic("GetByDataSourceAndPath not implemented")
}

func (f fakeDataFileRepo) Create(
	ctx context.Context,
	datasourceId int64,
	datafile datasource.DataFile,
) (meta.WithMeta[datasource.DataFile], error) {
	if f.createFunc != nil {
		return f.createFunc(ctx, datasourceId, datafile)
	}
	panic("Create not implemented")
}

func (f fakeDataFileRepo) Update(
	ctx context.Context,
	datafile datasource.DataFile,
	fields ...repository.DataFileField,
) error {
	if f.updateFunc != nil {
		return f.updateFunc(ctx, datafile, fields...)
	}
	panic("Update not implemented")
}

func (f fakeDataFileRepo) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	if f.getDeletePreviewFunc != nil {
		return f.getDeletePreviewFunc(ctx, id)
	}
	panic("GetDeletePreview not implemented")
}

func (f fakeDataFileRepo) Delete(ctx context.Context, id int64) error {
	if f.deleteFunc != nil {
		return f.deleteFunc(ctx, id)
	}
	panic("Delete not implemented")
}

type fakeDataSourceRepo struct {
	countFunc              func(ctx context.Context, opts ...repository.QueryOption) (int, error)
	getListFunc            func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[datasource.GenericDataSource], error)
	getByIDFunc            func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error)
	getByDataFileIDFunc    func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error)
	createFunc             func(ctx context.Context, teamID int64, ds datasource.GenericDataSource) (meta.WithMeta[datasource.GenericDataSource], error)
	updateFunc             func(ctx context.Context, ds datasource.GenericDataSource, fields ...repository.DataSourceField) error
	updateFieldsFunc       func(ctx context.Context, id int64, fields ...repository.Field) error
	getDeletePreviewFunc   func(ctx context.Context, id int64) (meta.DeletePreviewImpact, error)
	deleteFunc             func(ctx context.Context, id int64) error
	lockForScheduleFunc    func(ctx context.Context, id int64) (*int64, error)
	setLockedByJobIDFunc   func(ctx context.Context, id, jobID int64) error
	clearLockedByJobIDFunc func(ctx context.Context, id, jobID int64) (bool, error)
}

func (f fakeDataSourceRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	if f.countFunc != nil {
		return f.countFunc(ctx, opts...)
	}
	panic("Count not implemented")
}

func (f fakeDataSourceRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[datasource.GenericDataSource]], error) {
	if f.getListFunc != nil {
		items, err := f.getListFunc(ctx, opts...)
		if err != nil {
			return repository.PaginatedList[meta.WithMeta[datasource.GenericDataSource]]{}, err
		}
		spec := repository.NewQuerySpec(opts...)
		return repository.PaginatedList[meta.WithMeta[datasource.GenericDataSource]]{
			Page:     spec.Page,
			PageSize: spec.PageSize,
			Items:    items,
		}, nil
	}
	panic("GetList not implemented")
}

func (f fakeDataSourceRepo) GetByID(
	ctx context.Context,
	id int64,
) (meta.WithMeta[datasource.GenericDataSource], error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeDataSourceRepo) GetByDataFileID(
	ctx context.Context,
	id int64,
) (meta.WithMeta[datasource.GenericDataSource], error) {
	if f.getByDataFileIDFunc != nil {
		return f.getByDataFileIDFunc(ctx, id)
	}
	panic("GetByDataFileID not implemented")
}

func (f fakeDataSourceRepo) Create(
	ctx context.Context,
	teamID int64,
	ds datasource.GenericDataSource,
) (meta.WithMeta[datasource.GenericDataSource], error) {
	if f.createFunc != nil {
		return f.createFunc(ctx, teamID, ds)
	}
	panic("Create not implemented")
}

func (f fakeDataSourceRepo) Update(
	ctx context.Context,
	ds datasource.GenericDataSource,
	fields ...repository.DataSourceField,
) error {
	if f.updateFunc != nil {
		return f.updateFunc(ctx, ds, fields...)
	}
	panic("Update not implemented")
}

func (f fakeDataSourceRepo) UpdateFields(ctx context.Context, id int64, fields ...repository.Field) error {
	if f.updateFieldsFunc != nil {
		return f.updateFieldsFunc(ctx, id, fields...)
	}
	return nil
}

func (f fakeDataSourceRepo) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	if f.getDeletePreviewFunc != nil {
		return f.getDeletePreviewFunc(ctx, id)
	}
	panic("GetDeletePreview not implemented")
}

func (f fakeDataSourceRepo) Delete(ctx context.Context, id int64) error {
	if f.deleteFunc != nil {
		return f.deleteFunc(ctx, id)
	}
	panic("Delete not implemented")
}

func (f fakeDataSourceRepo) LockForSchedule(ctx context.Context, id int64) (*int64, error) {
	if f.lockForScheduleFunc != nil {
		return f.lockForScheduleFunc(ctx, id)
	}
	return nil, nil
}

func (f fakeDataSourceRepo) SetLockedByJobID(ctx context.Context, id, jobID int64) error {
	if f.setLockedByJobIDFunc != nil {
		return f.setLockedByJobIDFunc(ctx, id, jobID)
	}
	return nil
}

func (f fakeDataSourceRepo) ClearLockedByJobID(ctx context.Context, id, jobID int64) (bool, error) {
	if f.clearLockedByJobIDFunc != nil {
		return f.clearLockedByJobIDFunc(ctx, id, jobID)
	}
	return true, nil
}

type fakeDataFileJobRepo struct {
	getByIDFunc func(ctx context.Context, id int64) (domainjob.Job, error)
}

func (f fakeDataFileJobRepo) Count(context.Context, ...repository.QueryOption) (int, error) {
	panic("Count not implemented")
}

func (f fakeDataFileJobRepo) GetList(
	context.Context,
	...repository.QueryOption,
) (repository.PaginatedList[domainjob.Job], error) {
	panic("GetList not implemented")
}

func (f fakeDataFileJobRepo) GetByID(ctx context.Context, id int64) (domainjob.Job, error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeDataFileJobRepo) Update(context.Context, domainjob.Job) error {
	panic("Update not implemented")
}

func (f fakeDataFileJobRepo) StartNew(
	context.Context,
	int64,
	domainjob.Workflow,
	[]byte,
) (domainjob.Job, error) {
	panic("StartNew not implemented")
}

func (f fakeDataFileJobRepo) Cancel(context.Context, int64) (bool, error) {
	panic("Cancel not implemented")
}

func (f fakeDataFileJobRepo) GetDeletePreview(context.Context, int64) (meta.DeletePreviewImpact, error) {
	panic("GetDeletePreview not implemented")
}

func (f fakeDataFileJobRepo) Delete(context.Context, int64) error {
	panic("Delete not implemented")
}

type fakeDataFileUoW struct {
	dataFileRepo   repository.DataFileRepository
	dataSourceRepo repository.DataSourceRepository
	permissionRepo repository.PermissionRepository
	jobRepo        repository.JobRepository
	beginFunc      func(ctx context.Context) error
	commitFunc     func(ctx context.Context) error
	rollbackFunc   func(ctx context.Context) error
}

func (u fakeDataFileUoW) Begin(ctx context.Context) error {
	if u.beginFunc != nil {
		return u.beginFunc(ctx)
	}
	return nil
}

func (u fakeDataFileUoW) Commit(ctx context.Context) error {
	if u.commitFunc != nil {
		return u.commitFunc(ctx)
	}
	return nil
}

func (u fakeDataFileUoW) Rollback(ctx context.Context) error {
	if u.rollbackFunc != nil {
		return u.rollbackFunc(ctx)
	}
	return nil
}

func (u fakeDataFileUoW) DataFileRepo() repository.DataFileRepository {
	return u.dataFileRepo
}

func (u fakeDataFileUoW) DataSourceRepo() repository.DataSourceRepository {
	return u.dataSourceRepo
}

func (u fakeDataFileUoW) PermissionRepo() repository.PermissionRepository {
	return u.permissionRepo
}

func (u fakeDataFileUoW) JobRepo() repository.JobRepository {
	if u.jobRepo == nil {
		return fakeDataFileJobRepo{}
	}
	return u.jobRepo
}

func fakeWithDataFileUoW(uow DataFileUoW, err error) withDataFileUoW {
	return func(ctx context.Context, fn func(DataFileUoW) error) error {
		if err != nil {
			return err
		}
		return fn(uow)
	}
}
