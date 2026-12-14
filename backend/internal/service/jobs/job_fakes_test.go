package jobs

import (
	"context"

	domainjob "github.com/amyasnikov/ibf/internal/domain/job"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/ports/jobrunner"
	"github.com/amyasnikov/ibf/internal/ports/repository"
)

type fakeJobRepo struct {
	countFunc            func(ctx context.Context, opts ...repository.QueryOption) (int, error)
	getListFunc          func(ctx context.Context, opts ...repository.QueryOption) ([]domainjob.Job, error)
	getByIDFunc          func(ctx context.Context, id int64) (domainjob.Job, error)
	updateFunc           func(ctx context.Context, jb domainjob.Job) error
	getDeletePreviewFunc func(ctx context.Context, id int64) (meta.DeletePreviewImpact, error)
	deleteFunc           func(ctx context.Context, id int64) error
}

func (f fakeJobRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	if f.countFunc != nil {
		return f.countFunc(ctx, opts...)
	}
	panic("Count not implemented")
}

func (f fakeJobRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[domainjob.Job], error) {
	if f.getListFunc != nil {
		items, err := f.getListFunc(ctx, opts...)
		if err != nil {
			return repository.PaginatedList[domainjob.Job]{}, err
		}
		spec := repository.NewQuerySpec(opts...)
		return repository.PaginatedList[domainjob.Job]{
			Page:     spec.Page,
			PageSize: spec.PageSize,
			Items:    items,
		}, nil
	}
	panic("GetList not implemented")
}

func (f fakeJobRepo) GetByID(ctx context.Context, id int64) (domainjob.Job, error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeJobRepo) Update(ctx context.Context, jb domainjob.Job, _ ...repository.JobField) error {
	if f.updateFunc != nil {
		return f.updateFunc(ctx, jb)
	}
	panic("Update not implemented")
}

func (f fakeJobRepo) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	if f.getDeletePreviewFunc != nil {
		return f.getDeletePreviewFunc(ctx, id)
	}
	panic("GetDeletePreview not implemented")
}

func (f fakeJobRepo) Delete(ctx context.Context, id int64) error {
	if f.deleteFunc != nil {
		return f.deleteFunc(ctx, id)
	}
	panic("Delete not implemented")
}

type fakeJobUoW struct {
	infraRepo        repository.InfraRepository
	jobRepo          repository.JobRepository
	permissionRepo   repository.PermissionRepository
	dataSourceRepo   repository.DataSourceRepository
	providerTypeRepo repository.ProviderTypeRepository
	infraScopeRepo   repository.InfraScopeRepository
	jobCanceller     jobrunner.JobCanceller
	beginFunc        func(ctx context.Context) error
	commitFunc       func(ctx context.Context) error
	rollbackFunc     func(ctx context.Context) error
}

func (u fakeJobUoW) InfraRepo() repository.InfraRepository { return u.infraRepo }

func (u fakeJobUoW) Begin(ctx context.Context) error {
	if u.beginFunc != nil {
		return u.beginFunc(ctx)
	}
	return nil
}

func (u fakeJobUoW) Commit(ctx context.Context) error {
	if u.commitFunc != nil {
		return u.commitFunc(ctx)
	}
	return nil
}

func (u fakeJobUoW) Rollback(ctx context.Context) error {
	if u.rollbackFunc != nil {
		return u.rollbackFunc(ctx)
	}
	return nil
}

func (u fakeJobUoW) JobRepo() repository.JobRepository {
	return u.jobRepo
}

func (u fakeJobUoW) PermissionRepo() repository.PermissionRepository {
	return u.permissionRepo
}

func (u fakeJobUoW) DataSourceRepo() repository.DataSourceRepository {
	return u.dataSourceRepo
}

func (u fakeJobUoW) ProviderTypeRepo() repository.ProviderTypeRepository {
	return u.providerTypeRepo
}

func (u fakeJobUoW) InfraScopeRepo() repository.InfraScopeRepository {
	return u.infraScopeRepo
}

func (u fakeJobUoW) JobCanceller() jobrunner.JobCanceller {
	return u.jobCanceller
}

type fakeJobCanceller struct {
	cancelFunc        func(ctx context.Context, id int64) error
	workerOwnsCleanup bool
}

type fakeJobPermissionRepo struct {
	repository.PermissionRepository
	isUserInTeamsFunc func(context.Context, int64, ...int64) (bool, error)
}

func (f fakeJobPermissionRepo) IsUserInTeams(
	ctx context.Context,
	userID int64,
	teamIDs ...int64,
) (bool, error) {
	return f.isUserInTeamsFunc(ctx, userID, teamIDs...)
}

type fakeDataSourceRepo struct {
	repository.DataSourceRepository
	clearFunc func(ctx context.Context, id, jobID int64) (bool, error)
}

func (f fakeDataSourceRepo) ClearLockedByJobID(ctx context.Context, id, jobID int64) (bool, error) {
	return f.clearFunc(ctx, id, jobID)
}

type fakeProviderTypeRepo struct {
	repository.ProviderTypeRepository
	clearFunc func(ctx context.Context, id, jobID int64) (bool, error)
}

func (f fakeProviderTypeRepo) ClearLockedByJobID(ctx context.Context, id, jobID int64) (bool, error) {
	return f.clearFunc(ctx, id, jobID)
}

type fakeInfraRepo struct {
	repository.InfraRepository
	clearFunc func(ctx context.Context, id, jobID int64) (bool, error)
}

func (f fakeInfraRepo) ClearLockedByJobID(ctx context.Context, id, jobID int64) (bool, error) {
	return f.clearFunc(ctx, id, jobID)
}

type fakeInfraScopeRepo struct {
	repository.InfraScopeRepository
	clearFunc func(ctx context.Context, id, jobID int64) (bool, error)
}

func (f fakeInfraScopeRepo) ClearLockedByJobID(ctx context.Context, id, jobID int64) (bool, error) {
	return f.clearFunc(ctx, id, jobID)
}

func (f fakeJobCanceller) CancelJob(ctx context.Context, id int64) (bool, error) {
	if f.cancelFunc != nil {
		return f.workerOwnsCleanup, f.cancelFunc(ctx, id)
	}
	panic("CancelJob not implemented")
}

func fakeWithJobUoW(uow JobUoW, err error) withJobUoW {
	return func(ctx context.Context, fn func(JobUoW) error) error {
		if err != nil {
			return err
		}
		return fn(uow)
	}
}
