package data

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	"github.com/amyasnikov/iacinator/internal/domain/job"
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
	countFunc                       func(ctx context.Context, opts ...repository.QueryOption) (int, error)
	getListFunc                     func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[datasource.GenericDataSource], error)
	getByIDFunc                     func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error)
	getByDataFileIDFunc             func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error)
	createFunc                      func(ctx context.Context, teamID int64, ds datasource.GenericDataSource) (meta.WithMeta[datasource.GenericDataSource], error)
	updateFunc                      func(ctx context.Context, ds datasource.GenericDataSource, fields ...repository.DataSourceField) error
	updateFieldsFunc                func(ctx context.Context, id int64, fields ...repository.Field) error
	getDeletePreviewFunc            func(ctx context.Context, id int64) (meta.DeletePreviewImpact, error)
	deleteFunc                      func(ctx context.Context, id int64) error
	lockForUpdateFunc               func(ctx context.Context, entityID int64) (*int64, error)
	setLockedByJobIDFunc            func(ctx context.Context, entityID, jobID int64) error
	clearLockedByJobIDIfMatchesFunc func(ctx context.Context, entityID, jobID int64) error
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

func (f fakeDataSourceRepo) LockForUpdateAndGetLockedByJobID(ctx context.Context, entityID int64) (*int64, error) {
	if f.lockForUpdateFunc != nil {
		return f.lockForUpdateFunc(ctx, entityID)
	}
	return nil, nil
}

func (f fakeDataSourceRepo) SetLockedByJobID(ctx context.Context, entityID, jobID int64) error {
	if f.setLockedByJobIDFunc != nil {
		return f.setLockedByJobIDFunc(ctx, entityID, jobID)
	}
	return nil
}

func (f fakeDataSourceRepo) ClearLockedByJobIDIfMatches(ctx context.Context, entityID, jobID int64) error {
	if f.clearLockedByJobIDIfMatchesFunc != nil {
		return f.clearLockedByJobIDIfMatchesFunc(ctx, entityID, jobID)
	}
	return nil
}

type fakeJobRepo struct {
	getByIDFunc func(ctx context.Context, id int64) (job.Job, error)
}

func (fakeJobRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	panic("Count not implemented")
}

func (fakeJobRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[job.Job], error) {
	panic("GetList not implemented")
}

func (f fakeJobRepo) GetByID(ctx context.Context, id int64) (job.Job, error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (fakeJobRepo) Update(ctx context.Context, jb job.Job) error {
	panic("Update not implemented")
}

func (fakeJobRepo) StartNew(
	ctx context.Context,
	startedByUserID int64,
	wf job.Workflow,
	arguments []byte,
) (job.Job, error) {
	panic("StartNew not implemented")
}

func (fakeJobRepo) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	panic("GetDeletePreview not implemented")
}

func (fakeJobRepo) Delete(ctx context.Context, id int64) error {
	panic("Delete not implemented")
}

type fakeDataFileUoW struct {
	dataFileRepo   repository.DataFileRepository
	dataSourceRepo repository.DataSourceRepository
	permissionRepo repository.PermissionRepository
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
	return fakeJobRepo{}
}

func fakeWithDataFileUoW(uow DataFileUoW, err error) withDataFileUoW {
	return func(ctx context.Context, fn func(DataFileUoW) error) error {
		if err != nil {
			return err
		}
		return fn(uow)
	}
}
