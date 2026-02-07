package dataservice

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type fakeLogger struct {
	infoCalls    int
	warningCalls int
	errorCalls   int
}

func (l *fakeLogger) Info(message string, extra ...any) {
	l.infoCalls++
}

func (l *fakeLogger) Warning(message string, extra ...any) {
	l.warningCalls++
}

func (l *fakeLogger) Error(message string, extra ...any) {
	l.errorCalls++
}

type fakeGitCloner struct {
	cloneFunc func(ctx context.Context, ds *datasource.GitDataSource, dir string) error
}

func (c fakeGitCloner) CloneTo(ctx context.Context, ds *datasource.GitDataSource, dir string) error {
	if c.cloneFunc != nil {
		return c.cloneFunc(ctx, ds, dir)
	}
	return nil
}

type fakeDataFileRepo struct {
	countByDataSourceIDFunc        func(ctx context.Context, id int64) (int, error)
	getBriefByDataSourceIDFunc     func(ctx context.Context, id int64) ([]meta.WithMeta[datasource.DataFile], error)
	getBriefByDataSourceIDPageFunc func(ctx context.Context, id int64, page int, pageSize int) ([]meta.WithMeta[datasource.DataFile], error)
	fillContentsFunc               func(ctx context.Context, df *datasource.DataFile) error
	bulkCreateFunc                 func(ctx context.Context, datasourceId int64, datafiles []datasource.DataFile) error
	bulkUpdateFunc                 func(ctx context.Context, datafiles []datasource.DataFile) error
	bulkDeleteFunc                 func(ctx context.Context, ids []int64) error
	getByIDFunc                    func(ctx context.Context, id int64) (meta.WithMeta[datasource.DataFile], error)
	createFunc                     func(ctx context.Context, datasourceId int64, datafile datasource.DataFile) (meta.WithMeta[datasource.DataFile], error)
	updateFunc                     func(ctx context.Context, datafile datasource.DataFile) error
	deleteFunc                     func(ctx context.Context, id int64) error
}

func (f fakeDataFileRepo) CountByDataSourceID(ctx context.Context, id int64) (int, error) {
	if f.countByDataSourceIDFunc != nil {
		return f.countByDataSourceIDFunc(ctx, id)
	}
	panic("CountByDataSourceID not implemented")
}

func (f fakeDataFileRepo) GetBriefByDataSourceID(
	ctx context.Context,
	id int64,
) ([]meta.WithMeta[datasource.DataFile], error) {
	if f.getBriefByDataSourceIDFunc != nil {
		return f.getBriefByDataSourceIDFunc(ctx, id)
	}
	panic("GetBriefByDataSourceID not implemented")
}

func (f fakeDataFileRepo) GetBriefByDataSourceIDPage(
	ctx context.Context,
	id int64,
	page int,
	pageSize int,
) ([]meta.WithMeta[datasource.DataFile], error) {
	if f.getBriefByDataSourceIDPageFunc != nil {
		return f.getBriefByDataSourceIDPageFunc(ctx, id, page, pageSize)
	}
	panic("GetBriefByDataSourceIDPage not implemented")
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

func (f fakeDataFileRepo) Update(ctx context.Context, datafile datasource.DataFile) error {
	if f.updateFunc != nil {
		return f.updateFunc(ctx, datafile)
	}
	panic("Update not implemented")
}

func (f fakeDataFileRepo) Delete(ctx context.Context, id int64) error {
	if f.deleteFunc != nil {
		return f.deleteFunc(ctx, id)
	}
	panic("Delete not implemented")
}

type fakeDataSourceRepo struct {
	countFunc           func(ctx context.Context) (int, error)
	getAllPageFunc      func(ctx context.Context, page int, pageSize int) ([]meta.WithMeta[datasource.GenericDataSource], error)
	getByIDFunc         func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error)
	getByDataFileIDFunc func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error)
	createFunc          func(ctx context.Context, ds datasource.GenericDataSource) (meta.WithMeta[datasource.GenericDataSource], error)
	updateFunc          func(ctx context.Context, ds datasource.GenericDataSource) error
	deleteFunc          func(ctx context.Context, id int64) error
}

func (f fakeDataSourceRepo) Count(ctx context.Context) (int, error) {
	if f.countFunc != nil {
		return f.countFunc(ctx)
	}
	panic("Count not implemented")
}

func (f fakeDataSourceRepo) GetAllPage(
	ctx context.Context,
	page int,
	pageSize int,
) ([]meta.WithMeta[datasource.GenericDataSource], error) {
	if f.getAllPageFunc != nil {
		return f.getAllPageFunc(ctx, page, pageSize)
	}
	panic("GetAllPage not implemented")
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
	ds datasource.GenericDataSource,
) (meta.WithMeta[datasource.GenericDataSource], error) {
	if f.createFunc != nil {
		return f.createFunc(ctx, ds)
	}
	panic("Create not implemented")
}

func (f fakeDataSourceRepo) Update(ctx context.Context, ds datasource.GenericDataSource) error {
	if f.updateFunc != nil {
		return f.updateFunc(ctx, ds)
	}
	panic("Update not implemented")
}

func (f fakeDataSourceRepo) Delete(ctx context.Context, id int64) error {
	if f.deleteFunc != nil {
		return f.deleteFunc(ctx, id)
	}
	panic("Delete not implemented")
}

type fakeUoW struct {
	dataFileRepo   repository.DataFileRepository
	dataSourceRepo repository.DataSourceRepository
	beginFunc      func(ctx context.Context) error
	commitFunc     func(ctx context.Context) error
	rollbackFunc   func(ctx context.Context) error
}

func (u fakeUoW) DataFileRepo() repository.DataFileRepository {
	return u.dataFileRepo
}

func (u fakeUoW) DataSourceRepo() repository.DataSourceRepository {
	return u.dataSourceRepo
}

func (u fakeUoW) Begin(ctx context.Context) error {
	if u.beginFunc != nil {
		return u.beginFunc(ctx)
	}
	return nil
}

func (u fakeUoW) Commit(ctx context.Context) error {
	if u.commitFunc != nil {
		return u.commitFunc(ctx)
	}
	return nil
}

func (u fakeUoW) Rollback(ctx context.Context) error {
	if u.rollbackFunc != nil {
		return u.rollbackFunc(ctx)
	}
	return nil
}
