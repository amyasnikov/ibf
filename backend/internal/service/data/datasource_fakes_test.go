package data

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/job"
	portsjobrunner "github.com/amyasnikov/iacinator/internal/ports/jobrunner"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type fakeDataSourceUoW struct {
	dataSourceRepo repository.DataSourceRepository
	permissionRepo repository.PermissionRepository
	jobRunner      portsjobrunner.JobRunner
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

func fakeWithDataSourceUoW(uow DataSourceUoW, err error) withDataSourceUoW {
	return func(ctx context.Context, fn func(DataSourceUoW) error) error {
		if err != nil {
			return err
		}
		return fn(uow)
	}
}

type fakeJobRunner struct {
	runJobFunc func(ctx context.Context, args portsjobrunner.JobArgs) (job.Job, error)
}

func (f fakeJobRunner) RunJob(ctx context.Context, args portsjobrunner.JobArgs) (job.Job, error) {
	if f.runJobFunc != nil {
		return f.runJobFunc(ctx, args)
	}
	panic("RunJob not implemented")
}
