package data

import (
	"context"

	domainjob "github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	portsjobrunner "github.com/amyasnikov/iacinator/internal/ports/jobrunner"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type fakeDataSourceUoW struct {
	dataSourceRepo repository.DataSourceRepository
	permissionRepo repository.PermissionRepository
	jobRunner      portsjobrunner.JobRunner
	jobRepo        repository.JobRepository
	beginFunc      func(ctx context.Context) error
	commitFunc     func(ctx context.Context) error
	rollbackFunc   func(ctx context.Context) error
}

func (u fakeDataSourceUoW) Begin(ctx context.Context) error {
	if u.beginFunc != nil {
		return u.beginFunc(ctx)
	}
	return nil
}

func (u fakeDataSourceUoW) Commit(ctx context.Context) error {
	if u.commitFunc != nil {
		return u.commitFunc(ctx)
	}
	return nil
}

func (u fakeDataSourceUoW) Rollback(ctx context.Context) error {
	if u.rollbackFunc != nil {
		return u.rollbackFunc(ctx)
	}
	return nil
}

func (u fakeDataSourceUoW) DataSourceRepo() repository.DataSourceRepository {
	return u.dataSourceRepo
}

func (u fakeDataSourceUoW) PermissionRepo() repository.PermissionRepository {
	return u.permissionRepo
}

func (u fakeDataSourceUoW) JobRunner() portsjobrunner.JobRunner {
	return u.jobRunner
}

func (u fakeDataSourceUoW) JobRepo() repository.JobRepository {
	if u.jobRepo == nil {
		return fakeDataSourceJobRepo{}
	}
	return u.jobRepo
}

func fakeWithDataSourceUoW(uow DataSourceUoW, err error) withDataSourceUoW {
	return func(ctx context.Context, fn func(DataSourceUoW) error) error {
		if err != nil {
			return err
		}
		return fn(uow)
	}
}

type fakeDataSourceJobRepo struct {
	getByIDFunc func(ctx context.Context, id int64) (domainjob.Job, error)
}

func (f fakeDataSourceJobRepo) Count(context.Context, ...repository.QueryOption) (int, error) {
	panic("Count not implemented")
}

func (f fakeDataSourceJobRepo) GetList(
	context.Context,
	...repository.QueryOption,
) (repository.PaginatedList[domainjob.Job], error) {
	panic("GetList not implemented")
}

func (f fakeDataSourceJobRepo) GetByID(ctx context.Context, id int64) (domainjob.Job, error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeDataSourceJobRepo) Update(context.Context, domainjob.Job) error {
	panic("Update not implemented")
}

func (f fakeDataSourceJobRepo) StartNew(
	context.Context,
	int64,
	domainjob.Workflow,
	[]byte,
) (domainjob.Job, error) {
	panic("StartNew not implemented")
}

func (f fakeDataSourceJobRepo) Cancel(context.Context, int64) (bool, error) {
	panic("Cancel not implemented")
}

func (f fakeDataSourceJobRepo) GetDeletePreview(context.Context, int64) (meta.DeletePreviewImpact, error) {
	panic("GetDeletePreview not implemented")
}

func (f fakeDataSourceJobRepo) Delete(context.Context, int64) error {
	panic("Delete not implemented")
}

type fakeJobRunner struct {
	runJobFunc func(ctx context.Context, startedByUserID int64, args portsjobrunner.JobArgs) (domainjob.Job, error)
}

func (f fakeJobRunner) RunJob(
	ctx context.Context,
	startedByUserID int64,
	args portsjobrunner.JobArgs,
) (domainjob.Job, error) {
	if f.runJobFunc != nil {
		return f.runJobFunc(ctx, startedByUserID, args)
	}
	panic("RunJob not implemented")
}
