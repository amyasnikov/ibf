package data

import (
	"context"

	domainaudit "github.com/amyasnikov/infrabuf/internal/domain/audit"
	domainjob "github.com/amyasnikov/infrabuf/internal/domain/job"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	portsjobrunner "github.com/amyasnikov/infrabuf/internal/ports/jobrunner"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
)

type fakeDataSourceUoW struct {
	dataSourceRepo repository.DataSourceRepository
	permissionRepo repository.PermissionRepository
	jobRunner      portsjobrunner.JobRunner
	jobRepo        repository.JobRepository
	auditRepo      repository.AuditRepository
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

func (u fakeDataSourceUoW) AuditRepo() repository.AuditRepository {
	if u.auditRepo == nil {
		return fakeAuditRepo{}
	}
	return u.auditRepo
}

type fakeAuditRepo struct {
	repository.AuditRepository
	createFunc func(ctx context.Context, entry domainaudit.Entry) error
}

func (f fakeAuditRepo) Create(ctx context.Context, entry domainaudit.Entry) error {
	if f.createFunc != nil {
		return f.createFunc(ctx, entry)
	}
	return nil
}

// recordingAuditRepo returns an audit repository that appends created entries to entries.
func recordingAuditRepo(entries *[]domainaudit.Entry) fakeAuditRepo {
	return fakeAuditRepo{createFunc: func(_ context.Context, entry domainaudit.Entry) error {
		*entries = append(*entries, entry)
		return nil
	}}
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

func (f fakeDataSourceJobRepo) Update(context.Context, domainjob.Job, ...repository.JobField) error {
	panic("Update not implemented")
}

func (f fakeDataSourceJobRepo) GetDeletePreview(context.Context, int64) (meta.DeletePreviewImpact, error) {
	panic("GetDeletePreview not implemented")
}

func (f fakeDataSourceJobRepo) Delete(context.Context, int64) error {
	panic("Delete not implemented")
}

type fakeJobRunner struct {
	runJobFunc         func(ctx context.Context, startedByUserID int64, args portsjobrunner.JobArgs) (domainjob.Job, error)
	runJobWithMetaFunc func(context.Context, meta.Link, []int64, portsjobrunner.JobArgs) (domainjob.Job, error)
}

func (f fakeJobRunner) RunJob(
	ctx context.Context,
	startedBy meta.Link,
	ownerTeams []int64,
	args portsjobrunner.JobArgs,
) (domainjob.Job, error) {
	if f.runJobWithMetaFunc != nil {
		return f.runJobWithMetaFunc(ctx, startedBy, ownerTeams, args)
	}
	if f.runJobFunc != nil {
		return f.runJobFunc(ctx, startedBy.ID, args)
	}
	panic("RunJob not implemented")
}
