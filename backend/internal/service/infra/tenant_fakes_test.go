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
	"github.com/jackc/pgx/v5"
)

type fakeInfraTenantRepo struct {
	countFunc   func(ctx context.Context, opts ...repository.QueryOption) (int, error)
	getListFunc func(
		ctx context.Context,
		opts ...repository.QueryOption,
	) ([]meta.WithMeta[domaininfra.InfraTenant], error)
	getFullByIDFunc                 func(ctx context.Context, id int64) (domaininfra.FullInfraTenant, error)
	getByIDFunc                     func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraTenant], error)
	lockForUpdateFunc               func(ctx context.Context, entityID int64) (*int64, error)
	setLockedByJobIDFunc            func(ctx context.Context, entityID, jobID int64) error
	clearLockedByJobIDIfMatchesFunc func(ctx context.Context, entityID, jobID int64) error
	createFunc                      func(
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

func (f fakeInfraTenantRepo) LockForUpdateAndGetLockedByJobID(
	ctx context.Context,
	entityID int64,
) (*int64, error) {
	if f.lockForUpdateFunc != nil {
		return f.lockForUpdateFunc(ctx, entityID)
	}
	return nil, nil
}

func (f fakeInfraTenantRepo) SetLockedByJobID(ctx context.Context, entityID, jobID int64) error {
	if f.setLockedByJobIDFunc != nil {
		return f.setLockedByJobIDFunc(ctx, entityID, jobID)
	}
	return nil
}

func (f fakeInfraTenantRepo) ClearLockedByJobIDIfMatches(ctx context.Context, entityID, jobID int64) error {
	if f.clearLockedByJobIDIfMatchesFunc != nil {
		return f.clearLockedByJobIDIfMatchesFunc(ctx, entityID, jobID)
	}
	return nil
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

type fakeInfraTenantUoW struct {
	tenantRepo     repository.InfraTenantRepository
	blockRepo      repository.BlockRepository
	infraRepo      repository.InfraRepository
	providerRepo   repository.ProviderRepository
	teamRepo       repository.TeamRepository
	permissionRepo repository.PermissionRepository
	jobRepo        repository.JobRepository
}

func (u fakeInfraTenantUoW) Begin(ctx context.Context) error    { return nil }
func (u fakeInfraTenantUoW) Commit(ctx context.Context) error   { return nil }
func (u fakeInfraTenantUoW) Rollback(ctx context.Context) error { return nil }

func (u fakeInfraTenantUoW) PgxTx() (pgx.Tx, error) {
	return nil, nil
}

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
	return u.permissionRepo
}

func (u fakeInfraTenantUoW) JobRepo() repository.JobRepository {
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
	scheduleInTxFunc func(
		ctx context.Context,
		tx pgx.Tx,
		startedByUserID int64,
		args portsjobrunner.JobArgs,
	) (domainjob.Job, error)
}

func (f fakeJobRunner) ScheduleInTx(
	ctx context.Context,
	tx pgx.Tx,
	startedByUserID int64,
	args portsjobrunner.JobArgs,
) (domainjob.Job, error) {
	if f.scheduleInTxFunc != nil {
		return f.scheduleInTxFunc(ctx, tx, startedByUserID, args)
	}
	panic("ScheduleInTx not implemented")
}

type fakeInfraJobRepo struct {
	getByIDFunc func(ctx context.Context, id int64) (domainjob.Job, error)
}

func (f fakeInfraJobRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	panic("Count not implemented")
}

func (f fakeInfraJobRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[domainjob.Job], error) {
	panic("GetList not implemented")
}

func (f fakeInfraJobRepo) GetByID(ctx context.Context, id int64) (domainjob.Job, error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	return domainjob.Job{ID: id, Workflow: domainjob.WorkflowApply}, nil
}

func (f fakeInfraJobRepo) Update(ctx context.Context, jb domainjob.Job) error {
	panic("Update not implemented")
}

func (f fakeInfraJobRepo) StartNew(
	ctx context.Context,
	startedByUserID int64,
	wf domainjob.Workflow,
	arguments []byte,
) (domainjob.Job, error) {
	panic("StartNew not implemented")
}

func (f fakeInfraJobRepo) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	panic("GetDeletePreview not implemented")
}

func (f fakeInfraJobRepo) Delete(ctx context.Context, id int64) error {
	panic("Delete not implemented")
}
