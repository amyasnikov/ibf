package infra

import (
	"context"

	domainblock "github.com/amyasnikov/iacinator/internal/domain/block"
	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	domainjob "github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	domainprovider "github.com/amyasnikov/iacinator/internal/domain/provider"
	"github.com/amyasnikov/iacinator/internal/domain/team"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	portsjobrunner "github.com/amyasnikov/iacinator/internal/ports/jobrunner"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service/authz"

	mapset "github.com/deckarep/golang-set/v2"
)

type fakeInfraTenantRepo struct {
	countFunc   func(ctx context.Context, opts ...repository.QueryOption) (int, error)
	getListFunc func(
		ctx context.Context,
		opts ...repository.QueryOption,
	) ([]meta.WithMeta[domaininfra.InfraTenant], error)
	getFullByIDFunc        func(ctx context.Context, id int64) (domaininfra.FullInfraTenant, error)
	getByIDFunc            func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraTenant], error)
	lockForScheduleFunc    func(ctx context.Context, id int64) (*int64, error)
	setLockedByJobIDFunc   func(ctx context.Context, id, jobID int64) error
	clearLockedByJobIDFunc func(ctx context.Context, id, jobID int64) (bool, error)
	createFunc             func(
		ctx context.Context,
		grantedToID *int64,
		t domaininfra.InfraTenant,
	) (meta.WithMeta[domaininfra.InfraTenant], error)
	updateFunc           func(ctx context.Context, grantedToID *int64, t domaininfra.InfraTenant, fields ...repository.InfraTenantField) error
	getDeletePreviewFunc func(ctx context.Context, id int64) (meta.DeletePreviewImpact, error)
	deleteFunc           func(ctx context.Context, id int64) error
}

func (f fakeInfraTenantRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	if f.countFunc != nil {
		return f.countFunc(ctx, opts...)
	}
	panic("Count not implemented")
}

func (f fakeInfraTenantRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[domaininfra.InfraTenant]], error) {
	if f.getListFunc != nil {
		items, err := f.getListFunc(ctx, opts...)
		if err != nil {
			return repository.PaginatedList[meta.WithMeta[domaininfra.InfraTenant]]{}, err
		}
		spec := repository.NewQuerySpec(opts...)
		return repository.PaginatedList[meta.WithMeta[domaininfra.InfraTenant]]{
			Page:     spec.Page,
			PageSize: spec.PageSize,
			Items:    items,
		}, nil
	}
	panic("GetList not implemented")
}

func (f fakeInfraTenantRepo) GetByID(
	ctx context.Context,
	id int64,
) (meta.WithMeta[domaininfra.InfraTenant], error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeInfraTenantRepo) GetFullByID(
	ctx context.Context,
	id int64,
) (domaininfra.FullInfraTenant, error) {
	if f.getFullByIDFunc != nil {
		return f.getFullByIDFunc(ctx, id)
	}
	panic("GetFullByID not implemented")
}

func (f fakeInfraTenantRepo) LockForSchedule(ctx context.Context, id int64) (*int64, error) {
	if f.lockForScheduleFunc != nil {
		return f.lockForScheduleFunc(ctx, id)
	}
	return nil, nil
}

func (f fakeInfraTenantRepo) SetLockedByJobID(ctx context.Context, id, jobID int64) error {
	if f.setLockedByJobIDFunc != nil {
		return f.setLockedByJobIDFunc(ctx, id, jobID)
	}
	return nil
}

func (f fakeInfraTenantRepo) ClearLockedByJobID(ctx context.Context, id, jobID int64) (bool, error) {
	if f.clearLockedByJobIDFunc != nil {
		return f.clearLockedByJobIDFunc(ctx, id, jobID)
	}
	return true, nil
}

func (f fakeInfraTenantRepo) Create(
	ctx context.Context,
	grantedToID *int64,
	t domaininfra.InfraTenant,
) (meta.WithMeta[domaininfra.InfraTenant], error) {
	if f.createFunc != nil {
		return f.createFunc(ctx, grantedToID, t)
	}
	panic("Create not implemented")
}

func (f fakeInfraTenantRepo) Update(
	ctx context.Context,
	grantedToID *int64,
	t domaininfra.InfraTenant,
	fields ...repository.InfraTenantField,
) error {
	if f.updateFunc != nil {
		return f.updateFunc(ctx, grantedToID, t, fields...)
	}
	panic("Update not implemented")
}

func (f fakeInfraTenantRepo) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	if f.getDeletePreviewFunc != nil {
		return f.getDeletePreviewFunc(ctx, id)
	}
	panic("GetDeletePreview not implemented")
}

func (f fakeInfraTenantRepo) Delete(ctx context.Context, id int64) error {
	if f.deleteFunc != nil {
		return f.deleteFunc(ctx, id)
	}
	panic("Delete not implemented")
}

type fakeInfraTenantJobRepo struct {
	getByIDFunc func(ctx context.Context, id int64) (domainjob.Job, error)
	updateFunc  func(ctx context.Context, job domainjob.Job, fields ...repository.JobField) error
}

func (f fakeInfraTenantJobRepo) Count(context.Context, ...repository.QueryOption) (int, error) {
	panic("Count not implemented")
}

func (f fakeInfraTenantJobRepo) GetList(
	context.Context,
	...repository.QueryOption,
) (repository.PaginatedList[domainjob.Job], error) {
	panic("GetList not implemented")
}

func (f fakeInfraTenantJobRepo) GetByID(ctx context.Context, id int64) (domainjob.Job, error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeInfraTenantJobRepo) Update(ctx context.Context, job domainjob.Job, fields ...repository.JobField) error {
	if f.updateFunc != nil {
		return f.updateFunc(ctx, job, fields...)
	}
	return nil
}

func (f fakeInfraTenantJobRepo) GetDeletePreview(context.Context, int64) (meta.DeletePreviewImpact, error) {
	panic("GetDeletePreview not implemented")
}

func (f fakeInfraTenantJobRepo) Delete(context.Context, int64) error {
	panic("Delete not implemented")
}

type fakeInfraTenantUoW struct {
	tenantRepo     repository.InfraTenantRepository
	blockRepo      repository.BlockRepository
	infraRepo      repository.InfraRepository
	providerRepo   repository.ProviderRepository
	teamRepo       repository.TeamRepository
	permissionRepo repository.PermissionRepository
	jobRunner      portsjobrunner.JobRunner
	jobRepo        repository.JobRepository
}

func (u fakeInfraTenantUoW) Begin(ctx context.Context) error    { return nil }
func (u fakeInfraTenantUoW) Commit(ctx context.Context) error   { return nil }
func (u fakeInfraTenantUoW) Rollback(ctx context.Context) error { return nil }

func (u fakeInfraTenantUoW) InfraTenantRepo() repository.InfraTenantRepository {
	return u.tenantRepo
}

func (u fakeInfraTenantUoW) BlockRepo() repository.BlockRepository {
	return u.blockRepo
}

func (u fakeInfraTenantUoW) InfraRepo() repository.InfraRepository {
	return u.infraRepo
}

func (u fakeInfraTenantUoW) ProviderRepo() repository.ProviderRepository {
	return u.providerRepo
}

func (u fakeInfraTenantUoW) TeamRepo() repository.TeamRepository {
	return u.teamRepo
}

func (u fakeInfraTenantUoW) PermissionRepo() repository.PermissionRepository {
	if u.permissionRepo == nil {
		return fakeTenantOwnerTeamRepo{ownerTeamID: 1}
	}
	return u.permissionRepo
}

type fakeTenantOwnerTeamRepo struct {
	repository.PermissionRepository
	ownerTeamID   int64
	granteeTeamID int64
}

func (f fakeTenantOwnerTeamRepo) GetOwnerTeamID(context.Context, meta.EntityType, int64) (int64, error) {
	return f.ownerTeamID, nil
}

func (f fakeTenantOwnerTeamRepo) GetGranteeTeamID(context.Context, meta.EntityType, int64) (int64, error) {
	return f.granteeTeamID, nil
}

func (u fakeInfraTenantUoW) JobRunner() portsjobrunner.JobRunner {
	return u.jobRunner
}

func (u fakeInfraTenantUoW) JobRepo() repository.JobRepository {
	if u.jobRepo == nil {
		return fakeInfraTenantJobRepo{}
	}
	return u.jobRepo
}

func fakeWithInfraTenantUoW(uow InfraTenantUoW, err error) withInfraTenantUoW {
	return func(ctx context.Context, fn func(InfraTenantUoW) error) error {
		if err != nil {
			return err
		}
		return fn(uow)
	}
}

type fakeTenantTeamRepo struct {
	getByIDFunc func(ctx context.Context, id int64) (meta.WithMeta[team.Team], error)
}

func (f fakeTenantTeamRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	panic("Count not implemented")
}

func (f fakeTenantTeamRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[team.Team]], error) {
	panic("GetList not implemented")
}

func (f fakeTenantTeamRepo) GetByID(ctx context.Context, id int64) (meta.WithMeta[team.Team], error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeTenantTeamRepo) Create(ctx context.Context, t team.Team) (meta.WithMeta[team.Team], error) {
	panic("Create not implemented")
}

func (f fakeTenantTeamRepo) Update(ctx context.Context, t team.Team, fields ...repository.TeamField) error {
	panic("Update not implemented")
}

func (f fakeTenantTeamRepo) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	panic("GetDeletePreview not implemented")
}

func (f fakeTenantTeamRepo) Delete(ctx context.Context, id int64) error {
	panic("Delete not implemented")
}

func (f fakeTenantTeamRepo) GetMembers(ctx context.Context, teamID int64) ([]meta.WithMeta[user.User], error) {
	panic("GetMembers not implemented")
}

func (f fakeTenantTeamRepo) AddMembers(ctx context.Context, teamID int64, userIDs []int64) error {
	panic("AddMembers not implemented")
}

func (f fakeTenantTeamRepo) RemoveMembers(ctx context.Context, teamID int64, userIDs []int64) error {
	panic("RemoveMembers not implemented")
}

func (f fakeTenantTeamRepo) GetTeamLinksByUserIDs(
	ctx context.Context,
	userIDs []int64,
) (map[int64][]meta.Link, error) {
	panic("GetTeamLinksByUserIDs not implemented")
}

type fakeTenantProviderRepo struct {
	getByIDFunc func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.Provider], error)
}

func (f fakeTenantProviderRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	panic("Count not implemented")
}

func (f fakeTenantProviderRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[domainprovider.Provider]], error) {
	panic("GetList not implemented")
}

func (f fakeTenantProviderRepo) GetByID(
	ctx context.Context,
	id int64,
) (meta.WithMeta[domainprovider.Provider], error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeTenantProviderRepo) Create(
	ctx context.Context,
	infraID int64,
	p domainprovider.Provider,
) (meta.WithMeta[domainprovider.Provider], error) {
	panic("Create not implemented")
}

func (f fakeTenantProviderRepo) Update(
	ctx context.Context,
	p domainprovider.Provider,
	fields ...repository.ProviderField,
) error {
	panic("Update not implemented")
}

func (f fakeTenantProviderRepo) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	panic("GetDeletePreview not implemented")
}

func (f fakeTenantProviderRepo) Delete(ctx context.Context, id int64) error {
	panic("Delete not implemented")
}

func (f fakeTenantProviderRepo) Exist(
	ctx context.Context,
	ids mapset.Set[int64],
	opts ...repository.QueryOption,
) (mapset.Set[int64], error) {
	panic("Exist not implemented")
}

type fakeTenantBlockRepo struct {
	updateFunc     func(ctx context.Context, tenantID int64, b domainblock.Block, fields ...repository.BlockField) error
	bulkUpdateFunc func(ctx context.Context, blocks []domainblock.Block, fields ...repository.BlockField) error
}

func (f fakeTenantBlockRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	panic("Count not implemented")
}

func (f fakeTenantBlockRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[domainblock.Block]], error) {
	panic("GetList not implemented")
}

func (f fakeTenantBlockRepo) GetByID(ctx context.Context, id int64) (meta.WithMeta[domainblock.Block], error) {
	panic("GetByID not implemented")
}

func (f fakeTenantBlockRepo) Exist(
	ctx context.Context,
	ids mapset.Set[int64],
	opts ...repository.QueryOption,
) (mapset.Set[int64], error) {
	panic("Exist not implemented")
}

func (f fakeTenantBlockRepo) FindCircularDependencies(
	ctx context.Context,
	tenantID int64,
	sourceID int64,
	targetIDs mapset.Set[int64],
) (mapset.Set[int64], error) {
	panic("FindCircularDependencies not implemented")
}

func (f fakeTenantBlockRepo) Create(
	ctx context.Context,
	tenantID int64,
	b domainblock.Block,
) (meta.WithMeta[domainblock.Block], error) {
	panic("Create not implemented")
}

func (f fakeTenantBlockRepo) Update(
	ctx context.Context,
	tenantID int64,
	b domainblock.Block,
	fields ...repository.BlockField,
) error {
	if f.updateFunc != nil {
		return f.updateFunc(ctx, tenantID, b, fields...)
	}
	panic("Update not implemented")
}

func (f fakeTenantBlockRepo) BulkUpdate(
	ctx context.Context,
	blocks []domainblock.Block,
	fields ...repository.BlockField,
) error {
	if f.bulkUpdateFunc != nil {
		return f.bulkUpdateFunc(ctx, blocks, fields...)
	}
	panic("BulkUpdate not implemented")
}

func (f fakeTenantBlockRepo) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	panic("GetDeletePreview not implemented")
}

func (f fakeTenantBlockRepo) Delete(ctx context.Context, id int64) error {
	panic("Delete not implemented")
}

type fakeTenantAuthorizer struct {
	requireOwnerFunc func(
		ctx context.Context,
		repo repository.PermissionRepository,
		caller user.User,
		entity authz.Entity,
		opts ...authz.AuthorizerOption,
	) error
	requireTenantGranteeFunc func(
		ctx context.Context,
		repo repository.PermissionRepository,
		caller user.User,
		entity authz.Entity,
		opts ...authz.AuthorizerOption,
	) error
}

func (f fakeTenantAuthorizer) RequireOwner(
	ctx context.Context,
	repo repository.PermissionRepository,
	caller user.User,
	entity authz.Entity,
	opts ...authz.AuthorizerOption,
) error {
	if f.requireOwnerFunc != nil {
		return f.requireOwnerFunc(ctx, repo, caller, entity, opts...)
	}
	return nil
}

func (f fakeTenantAuthorizer) RequireTenantGrantee(
	ctx context.Context,
	repo repository.PermissionRepository,
	caller user.User,
	entity authz.Entity,
	opts ...authz.AuthorizerOption,
) error {
	if f.requireTenantGranteeFunc != nil {
		return f.requireTenantGranteeFunc(ctx, repo, caller, entity, opts...)
	}
	return nil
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
