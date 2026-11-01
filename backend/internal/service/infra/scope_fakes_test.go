package infra

import (
	"context"

	domainaudit "github.com/amyasnikov/infrabuf/internal/domain/audit"
	domainblock "github.com/amyasnikov/infrabuf/internal/domain/block"
	domaininfra "github.com/amyasnikov/infrabuf/internal/domain/infra"
	domainjob "github.com/amyasnikov/infrabuf/internal/domain/job"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	domainprovider "github.com/amyasnikov/infrabuf/internal/domain/provider"
	"github.com/amyasnikov/infrabuf/internal/domain/team"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	portsjobrunner "github.com/amyasnikov/infrabuf/internal/ports/jobrunner"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/internal/service/authz"

	mapset "github.com/deckarep/golang-set/v2"
)

type fakeInfraScopeRepo struct {
	countFunc   func(ctx context.Context, opts ...repository.QueryOption) (int, error)
	getListFunc func(
		ctx context.Context,
		opts ...repository.QueryOption,
	) ([]meta.WithMeta[domaininfra.InfraScope], error)
	getFullByIDFunc        func(ctx context.Context, id int64) (domaininfra.FullInfraScope, error)
	getByIDFunc            func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraScope], error)
	lockForScheduleFunc    func(ctx context.Context, id int64) (*int64, error)
	setLockedByJobIDFunc   func(ctx context.Context, id, jobID int64) error
	clearLockedByJobIDFunc func(ctx context.Context, id, jobID int64) (bool, error)
	createFunc             func(
		ctx context.Context,
		t domaininfra.InfraScope,
	) (meta.WithMeta[domaininfra.InfraScope], error)
	updateFunc func(ctx context.Context, t domaininfra.InfraScope, fields ...repository.InfraScopeField) error
	// unset means a no-op, so tests not concerned with state providers need no setup
	setStateProvidersFunc func(ctx context.Context, scopeID int64, providerIDs mapset.Set[int64]) error
	getDeletePreviewFunc  func(ctx context.Context, id int64) (meta.DeletePreviewImpact, error)
	deleteFunc            func(ctx context.Context, id int64) error
}

func (f fakeInfraScopeRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	if f.countFunc != nil {
		return f.countFunc(ctx, opts...)
	}
	panic("Count not implemented")
}

func (f fakeInfraScopeRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[domaininfra.InfraScope]], error) {
	if f.getListFunc != nil {
		items, err := f.getListFunc(ctx, opts...)
		if err != nil {
			return repository.PaginatedList[meta.WithMeta[domaininfra.InfraScope]]{}, err
		}
		spec := repository.NewQuerySpec(opts...)
		return repository.PaginatedList[meta.WithMeta[domaininfra.InfraScope]]{
			Page:     spec.Page,
			PageSize: spec.PageSize,
			Items:    items,
		}, nil
	}
	panic("GetList not implemented")
}

func (f fakeInfraScopeRepo) GetByID(
	ctx context.Context,
	id int64,
) (meta.WithMeta[domaininfra.InfraScope], error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeInfraScopeRepo) GetFullByID(
	ctx context.Context,
	id int64,
) (domaininfra.FullInfraScope, error) {
	if f.getFullByIDFunc != nil {
		return f.getFullByIDFunc(ctx, id)
	}
	panic("GetFullByID not implemented")
}

func (f fakeInfraScopeRepo) LockForSchedule(ctx context.Context, id int64) (*int64, error) {
	if f.lockForScheduleFunc != nil {
		return f.lockForScheduleFunc(ctx, id)
	}
	return nil, nil
}

func (f fakeInfraScopeRepo) SetLockedByJobID(ctx context.Context, id, jobID int64) error {
	if f.setLockedByJobIDFunc != nil {
		return f.setLockedByJobIDFunc(ctx, id, jobID)
	}
	return nil
}

func (f fakeInfraScopeRepo) ClearLockedByJobID(ctx context.Context, id, jobID int64) (bool, error) {
	if f.clearLockedByJobIDFunc != nil {
		return f.clearLockedByJobIDFunc(ctx, id, jobID)
	}
	return true, nil
}

func (f fakeInfraScopeRepo) Create(
	ctx context.Context,
	t domaininfra.InfraScope,
) (meta.WithMeta[domaininfra.InfraScope], error) {
	if f.createFunc != nil {
		return f.createFunc(ctx, t)
	}
	panic("Create not implemented")
}

func (f fakeInfraScopeRepo) Update(
	ctx context.Context,
	t domaininfra.InfraScope,
	fields ...repository.InfraScopeField,
) error {
	if f.updateFunc != nil {
		return f.updateFunc(ctx, t, fields...)
	}
	panic("Update not implemented")
}

func (f fakeInfraScopeRepo) SetStateProviders(ctx context.Context, scopeID int64, providerIDs mapset.Set[int64]) error {
	if f.setStateProvidersFunc != nil {
		return f.setStateProvidersFunc(ctx, scopeID, providerIDs)
	}
	return nil
}

func (f fakeInfraScopeRepo) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	if f.getDeletePreviewFunc != nil {
		return f.getDeletePreviewFunc(ctx, id)
	}
	panic("GetDeletePreview not implemented")
}

func (f fakeInfraScopeRepo) Delete(ctx context.Context, id int64) error {
	if f.deleteFunc != nil {
		return f.deleteFunc(ctx, id)
	}
	panic("Delete not implemented")
}

type fakeInfraScopeJobRepo struct {
	getByIDFunc func(ctx context.Context, id int64) (domainjob.Job, error)
	updateFunc  func(ctx context.Context, job domainjob.Job, fields ...repository.JobField) error
}

func (f fakeInfraScopeJobRepo) Count(context.Context, ...repository.QueryOption) (int, error) {
	panic("Count not implemented")
}

func (f fakeInfraScopeJobRepo) GetList(
	context.Context,
	...repository.QueryOption,
) (repository.PaginatedList[domainjob.Job], error) {
	panic("GetList not implemented")
}

func (f fakeInfraScopeJobRepo) GetByID(ctx context.Context, id int64) (domainjob.Job, error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeInfraScopeJobRepo) Update(ctx context.Context, job domainjob.Job, fields ...repository.JobField) error {
	if f.updateFunc != nil {
		return f.updateFunc(ctx, job, fields...)
	}
	return nil
}

func (f fakeInfraScopeJobRepo) GetDeletePreview(context.Context, int64) (meta.DeletePreviewImpact, error) {
	panic("GetDeletePreview not implemented")
}

func (f fakeInfraScopeJobRepo) Delete(context.Context, int64) error {
	panic("Delete not implemented")
}

type fakeInfraScopeUoW struct {
	scopeRepo      repository.InfraScopeRepository
	blockRepo      repository.BlockRepository
	infraRepo      repository.InfraRepository
	providerRepo   repository.ProviderRepository
	teamRepo       repository.TeamRepository
	permissionRepo repository.PermissionRepository
	jobRunner      portsjobrunner.JobRunner
	jobRepo        repository.JobRepository
	auditRepo      repository.AuditRepository
}

type fakeScopeAuditRepo struct {
	repository.AuditRepository
	createFunc func(ctx context.Context, entry domainaudit.Entry) error
}

func (f fakeScopeAuditRepo) Create(ctx context.Context, entry domainaudit.Entry) error {
	if f.createFunc != nil {
		return f.createFunc(ctx, entry)
	}
	return nil
}

func (u fakeInfraScopeUoW) AuditRepo() repository.AuditRepository {
	if u.auditRepo != nil {
		return u.auditRepo
	}
	return fakeScopeAuditRepo{}
}

func (u fakeInfraScopeUoW) Begin(ctx context.Context) error    { return nil }
func (u fakeInfraScopeUoW) Commit(ctx context.Context) error   { return nil }
func (u fakeInfraScopeUoW) Rollback(ctx context.Context) error { return nil }

func (u fakeInfraScopeUoW) InfraScopeRepo() repository.InfraScopeRepository {
	return u.scopeRepo
}

func (u fakeInfraScopeUoW) BlockRepo() repository.BlockRepository {
	return u.blockRepo
}

func (u fakeInfraScopeUoW) InfraRepo() repository.InfraRepository {
	if u.infraRepo == nil {
		return fakeInfraRepo{
			getByIDFunc: func(_ context.Context, id int64) (meta.WithMeta[domaininfra.Infra], error) {
				return meta.WithMeta[domaininfra.Infra]{Obj: domaininfra.Infra{ID: id, Team: meta.Link{ID: 1}}}, nil
			},
		}
	}
	return u.infraRepo
}

func (u fakeInfraScopeUoW) ProviderRepo() repository.ProviderRepository {
	return u.providerRepo
}

func (u fakeInfraScopeUoW) TeamRepo() repository.TeamRepository {
	return u.teamRepo
}

func (u fakeInfraScopeUoW) PermissionRepo() repository.PermissionRepository {
	if u.permissionRepo == nil {
		return fakeScopeOwnerTeamRepo{ownerTeamID: 1}
	}
	return u.permissionRepo
}

type fakeScopeOwnerTeamRepo struct {
	repository.PermissionRepository
	ownerTeamID    int64
	consumerTeamID int64
}

func (f fakeScopeOwnerTeamRepo) GetOwnerTeamID(context.Context, meta.EntityType, int64) (int64, error) {
	return f.ownerTeamID, nil
}

func (f fakeScopeOwnerTeamRepo) GetConsumerTeamID(context.Context, meta.EntityType, int64) (int64, error) {
	return f.consumerTeamID, nil
}

func (u fakeInfraScopeUoW) JobRunner() portsjobrunner.JobRunner {
	return u.jobRunner
}

func (u fakeInfraScopeUoW) JobRepo() repository.JobRepository {
	if u.jobRepo == nil {
		return fakeInfraScopeJobRepo{}
	}
	return u.jobRepo
}

func fakeWithInfraScopeUoW(uow InfraScopeUoW, err error) withInfraScopeUoW {
	return func(ctx context.Context, fn func(InfraScopeUoW) error) error {
		if err != nil {
			return err
		}
		return fn(uow)
	}
}

type fakeScopeTeamRepo struct {
	getByIDFunc func(ctx context.Context, id int64) (meta.WithMeta[team.Team], error)
}

func (f fakeScopeTeamRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	panic("Count not implemented")
}

func (f fakeScopeTeamRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[team.Team]], error) {
	panic("GetList not implemented")
}

func (f fakeScopeTeamRepo) GetByID(ctx context.Context, id int64) (meta.WithMeta[team.Team], error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeScopeTeamRepo) Create(ctx context.Context, t team.Team) (meta.WithMeta[team.Team], error) {
	panic("Create not implemented")
}

func (f fakeScopeTeamRepo) Update(ctx context.Context, t team.Team, fields ...repository.TeamField) error {
	panic("Update not implemented")
}

func (f fakeScopeTeamRepo) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	panic("GetDeletePreview not implemented")
}

func (f fakeScopeTeamRepo) Delete(ctx context.Context, id int64) error {
	panic("Delete not implemented")
}

func (f fakeScopeTeamRepo) GetMembers(ctx context.Context, teamID int64) ([]meta.WithMeta[user.User], error) {
	panic("GetMembers not implemented")
}

func (f fakeScopeTeamRepo) AddMembers(ctx context.Context, memberships []repository.TeamMembership) error {
	panic("AddMembers not implemented")
}

func (f fakeScopeTeamRepo) RemoveMembers(ctx context.Context, memberships []repository.TeamMembership) error {
	panic("RemoveMembers not implemented")
}

func (f fakeScopeTeamRepo) BulkCreate(ctx context.Context, teams []team.Team) error {
	panic("BulkCreate not implemented")
}

func (f fakeScopeTeamRepo) GetTeamLinksByUserIDs(
	ctx context.Context,
	userIDs []int64,
) (map[int64][]meta.Link, error) {
	panic("GetTeamLinksByUserIDs not implemented")
}

type fakeScopeProviderRepo struct {
	getByIDFunc func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.Provider], error)
}

func (f fakeScopeProviderRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	panic("Count not implemented")
}

func (f fakeScopeProviderRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[domainprovider.Provider]], error) {
	panic("GetList not implemented")
}

func (f fakeScopeProviderRepo) GetByID(
	ctx context.Context,
	id int64,
) (meta.WithMeta[domainprovider.Provider], error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeScopeProviderRepo) Create(
	ctx context.Context,
	infraID int64,
	p domainprovider.Provider,
) (meta.WithMeta[domainprovider.Provider], error) {
	panic("Create not implemented")
}

func (f fakeScopeProviderRepo) Update(
	ctx context.Context,
	p domainprovider.Provider,
	fields ...repository.ProviderField,
) error {
	panic("Update not implemented")
}

func (f fakeScopeProviderRepo) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	panic("GetDeletePreview not implemented")
}

func (f fakeScopeProviderRepo) Delete(ctx context.Context, id int64) error {
	panic("Delete not implemented")
}

func (f fakeScopeProviderRepo) Exist(
	ctx context.Context,
	ids mapset.Set[int64],
	opts ...repository.QueryOption,
) (mapset.Set[int64], error) {
	panic("Exist not implemented")
}

type fakeScopeBlockRepo struct {
	getListFunc func(
		ctx context.Context,
		opts ...repository.QueryOption,
	) (repository.PaginatedList[meta.WithMeta[domainblock.Block]], error)
	updateFunc     func(ctx context.Context, scopeID int64, b domainblock.Block, fields ...repository.BlockField) error
	bulkUpdateFunc func(ctx context.Context, blocks []domainblock.Block, fields ...repository.BlockField) error
}

func (f fakeScopeBlockRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	panic("Count not implemented")
}

func (f fakeScopeBlockRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[domainblock.Block]], error) {
	if f.getListFunc != nil {
		return f.getListFunc(ctx, opts...)
	}
	panic("GetList not implemented")
}

func (f fakeScopeBlockRepo) GetByID(ctx context.Context, id int64) (meta.WithMeta[domainblock.Block], error) {
	panic("GetByID not implemented")
}

func (f fakeScopeBlockRepo) Exist(
	ctx context.Context,
	ids mapset.Set[int64],
	opts ...repository.QueryOption,
) (mapset.Set[int64], error) {
	panic("Exist not implemented")
}

func (f fakeScopeBlockRepo) FindCircularDependencies(
	ctx context.Context,
	scopeID int64,
	sourceID int64,
	targetIDs mapset.Set[int64],
) (mapset.Set[int64], error) {
	panic("FindCircularDependencies not implemented")
}

func (f fakeScopeBlockRepo) Create(
	ctx context.Context,
	scopeID int64,
	b domainblock.Block,
) (meta.WithMeta[domainblock.Block], error) {
	panic("Create not implemented")
}

func (f fakeScopeBlockRepo) Update(
	ctx context.Context,
	scopeID int64,
	b domainblock.Block,
	fields ...repository.BlockField,
) error {
	if f.updateFunc != nil {
		return f.updateFunc(ctx, scopeID, b, fields...)
	}
	panic("Update not implemented")
}

func (f fakeScopeBlockRepo) BulkUpdate(
	ctx context.Context,
	blocks []domainblock.Block,
	fields ...repository.BlockField,
) error {
	if f.bulkUpdateFunc != nil {
		return f.bulkUpdateFunc(ctx, blocks, fields...)
	}
	panic("BulkUpdate not implemented")
}

func (f fakeScopeBlockRepo) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	panic("GetDeletePreview not implemented")
}

func (f fakeScopeBlockRepo) Delete(ctx context.Context, id int64) error {
	panic("Delete not implemented")
}

type fakeScopeAuthorizer struct {
	requireOwnerFunc func(
		ctx context.Context,
		repo repository.PermissionRepository,
		caller user.User,
		entity authz.Entity,
		opts ...authz.AuthorizerOption,
	) error
	requireScopeConsumerFunc func(
		ctx context.Context,
		repo repository.PermissionRepository,
		caller user.User,
		entity authz.Entity,
		opts ...authz.AuthorizerOption,
	) error
}

func (f fakeScopeAuthorizer) RequireOwner(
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

func (f fakeScopeAuthorizer) RequireScopeConsumer(
	ctx context.Context,
	repo repository.PermissionRepository,
	caller user.User,
	entity authz.Entity,
	opts ...authz.AuthorizerOption,
) error {
	if f.requireScopeConsumerFunc != nil {
		return f.requireScopeConsumerFunc(ctx, repo, caller, entity, opts...)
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
