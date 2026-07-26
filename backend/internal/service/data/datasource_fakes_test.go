package data

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/amyasnikov/iacinator/internal/domain/job"
	portsjobrunner "github.com/amyasnikov/iacinator/internal/ports/jobrunner"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type fakeDataSourceUoW struct {
	dataSourceRepo repository.DataSourceRepository
	permissionRepo repository.PermissionRepository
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

func (u fakeDataSourceUoW) JobRepo() repository.JobRepository {
	if u.jobRepo != nil {
		return u.jobRepo
	}
	return fakeJobRepo{}
}

func (u fakeDataSourceUoW) PgxTx() (pgx.Tx, error) {
	return nil, nil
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
	scheduleInTxFunc func(ctx context.Context, tx pgx.Tx, startedByUserID int64, args portsjobrunner.JobArgs) (job.Job, error)
}

func (f fakeJobRunner) ScheduleInTx(
	ctx context.Context,
	tx pgx.Tx,
	startedByUserID int64,
	args portsjobrunner.JobArgs,
) (job.Job, error) {
	if f.scheduleInTxFunc != nil {
		return f.scheduleInTxFunc(ctx, tx, startedByUserID, args)
	}
	panic("ScheduleInTx not implemented")
}
