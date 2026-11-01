package block

import (
	"context"
	"encoding/json"

	mapset "github.com/deckarep/golang-set/v2"

	domainaudit "github.com/amyasnikov/infrabuf/internal/domain/audit"
	domblock "github.com/amyasnikov/infrabuf/internal/domain/block"
	"github.com/amyasnikov/infrabuf/internal/domain/infra"
	domainjob "github.com/amyasnikov/infrabuf/internal/domain/job"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	domainprovider "github.com/amyasnikov/infrabuf/internal/domain/provider"
	"github.com/amyasnikov/infrabuf/internal/domain/savedfilter"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/api"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/internal/service/authz"
)

type fakeBlockRepo struct {
	countFunc                    func(ctx context.Context, opts ...repository.QueryOption) (int, error)
	getListFunc                  func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[domblock.Block], error)
	getByIDFunc                  func(ctx context.Context, id int64) (meta.WithMeta[domblock.Block], error)
	existFunc                    func(ctx context.Context, ids mapset.Set[int64]) (mapset.Set[int64], error)
	existWithOptsFunc            func(ctx context.Context, ids mapset.Set[int64], opts ...repository.QueryOption) (mapset.Set[int64], error)
	findCircularDependenciesFunc func(ctx context.Context, scopeID int64, sourceID int64, targetIDs mapset.Set[int64]) (mapset.Set[int64], error)
	createFunc                   func(ctx context.Context, scopeID int64, b domblock.Block) (meta.WithMeta[domblock.Block], error)
	updateFunc                   func(ctx context.Context, scopeID int64, b domblock.Block, fields ...repository.BlockField) error
	bulkUpdateFunc               func(ctx context.Context, blocks []domblock.Block, fields ...repository.BlockField) error
	getDeletePreviewFunc         func(ctx context.Context, id int64) (meta.DeletePreviewImpact, error)
	deleteFunc                   func(ctx context.Context, id int64) error
}

func (f fakeBlockRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	if f.countFunc != nil {
		return f.countFunc(ctx, opts...)
	}
	panic("Count not implemented")
}

func (f fakeBlockRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[domblock.Block]], error) {
	if f.getListFunc != nil {
		items, err := f.getListFunc(ctx, opts...)
		if err != nil {
			return repository.PaginatedList[meta.WithMeta[domblock.Block]]{}, err
		}
		spec := repository.NewQuerySpec(opts...)
		return repository.PaginatedList[meta.WithMeta[domblock.Block]]{
			Page:     spec.Page,
			PageSize: spec.PageSize,
			Items:    items,
		}, nil
	}
	panic("GetList not implemented")
}

func (f fakeBlockRepo) GetByID(
	ctx context.Context,
	id int64,
) (meta.WithMeta[domblock.Block], error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeBlockRepo) Exist(
	ctx context.Context,
	ids mapset.Set[int64],
	opts ...repository.QueryOption,
) (mapset.Set[int64], error) {
	if f.existWithOptsFunc != nil {
		return f.existWithOptsFunc(ctx, ids, opts...)
	}
	if f.existFunc != nil {
		return f.existFunc(ctx, ids)
	}
	panic("Exist not implemented")
}

func (f fakeBlockRepo) FindCircularDependencies(
	ctx context.Context,
	scopeID int64,
	sourceID int64,
	targetIDs mapset.Set[int64],
) (mapset.Set[int64], error) {
	if f.findCircularDependenciesFunc != nil {
		return f.findCircularDependenciesFunc(ctx, scopeID, sourceID, targetIDs)
	}
	panic("FindCircularDependencies not implemented")
}

func (f fakeBlockRepo) Create(
	ctx context.Context,
	scopeID int64,
	b domblock.Block,
) (meta.WithMeta[domblock.Block], error) {
	if f.createFunc != nil {
		return f.createFunc(ctx, scopeID, b)
	}
	panic("Create not implemented")
}

func (f fakeBlockRepo) Update(
	ctx context.Context,
	scopeID int64,
	b domblock.Block,
	fields ...repository.BlockField,
) error {
	if f.updateFunc != nil {
		return f.updateFunc(ctx, scopeID, b, fields...)
	}
	panic("Update not implemented")
}

func (f fakeBlockRepo) BulkUpdate(
	ctx context.Context,
	blocks []domblock.Block,
	fields ...repository.BlockField,
) error {
	if f.bulkUpdateFunc != nil {
		return f.bulkUpdateFunc(ctx, blocks, fields...)
	}
	panic("BulkUpdate not implemented")
}

func (f fakeBlockRepo) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	if f.getDeletePreviewFunc != nil {
		return f.getDeletePreviewFunc(ctx, id)
	}
	panic("GetDeletePreview not implemented")
}

func (f fakeBlockRepo) Delete(ctx context.Context, id int64) error {
	if f.deleteFunc != nil {
		return f.deleteFunc(ctx, id)
	}
	panic("Delete not implemented")
}

type fakeProviderRepo struct {
	existFunc         func(ctx context.Context, ids mapset.Set[int64]) (mapset.Set[int64], error)
	existWithOptsFunc func(ctx context.Context, ids mapset.Set[int64], opts ...repository.QueryOption) (mapset.Set[int64], error)
}

func (f fakeProviderRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	panic("Count not implemented")
}

func (f fakeProviderRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[domainprovider.Provider]], error) {
	panic("GetList not implemented")
}

func (f fakeProviderRepo) GetByID(
	ctx context.Context,
	id int64,
) (meta.WithMeta[domainprovider.Provider], error) {
	panic("GetByID not implemented")
}

func (f fakeProviderRepo) Create(
	ctx context.Context,
	infraID int64,
	p domainprovider.Provider,
) (meta.WithMeta[domainprovider.Provider], error) {
	panic("Create not implemented")
}

func (f fakeProviderRepo) Update(
	ctx context.Context,
	p domainprovider.Provider,
	fields ...repository.ProviderField,
) error {
	panic("Update not implemented")
}

func (f fakeProviderRepo) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	panic("GetDeletePreview not implemented")
}

func (f fakeProviderRepo) Delete(ctx context.Context, id int64) error {
	panic("Delete not implemented")
}

func (f fakeProviderRepo) Exist(
	ctx context.Context,
	ids mapset.Set[int64],
	opts ...repository.QueryOption,
) (mapset.Set[int64], error) {
	if f.existWithOptsFunc != nil {
		return f.existWithOptsFunc(ctx, ids, opts...)
	}
	if f.existFunc != nil {
		return f.existFunc(ctx, ids)
	}
	panic("Exist not implemented")
}

type fakeInfraScopeRepo struct {
	getByIDFunc            func(ctx context.Context, id int64) (meta.WithMeta[infra.InfraScope], error)
	lockForScheduleFunc    func(ctx context.Context, id int64) (*int64, error)
	setLockedByJobIDFunc   func(ctx context.Context, id, jobID int64) error
	clearLockedByJobIDFunc func(ctx context.Context, id, jobID int64) (bool, error)
}

func (f fakeInfraScopeRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	panic("Count not implemented")
}

func (f fakeInfraScopeRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[infra.InfraScope]], error) {
	panic("GetList not implemented")
}

func (f fakeInfraScopeRepo) GetByID(
	ctx context.Context,
	id int64,
) (meta.WithMeta[infra.InfraScope], error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeInfraScopeRepo) GetFullByID(
	ctx context.Context,
	id int64,
) (infra.FullInfraScope, error) {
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
	t infra.InfraScope,
) (meta.WithMeta[infra.InfraScope], error) {
	panic("Create not implemented")
}

func (f fakeInfraScopeRepo) Update(
	ctx context.Context,
	t infra.InfraScope,
	fields ...repository.InfraScopeField,
) error {
	panic("Update not implemented")
}

func (f fakeInfraScopeRepo) SetStateProviders(ctx context.Context, scopeID int64, providerIDs mapset.Set[int64]) error {
	panic("SetStateProviders not implemented")
}

func (f fakeInfraScopeRepo) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	panic("GetDeletePreview not implemented")
}

func (f fakeInfraScopeRepo) Delete(ctx context.Context, id int64) error {
	panic("Delete not implemented")
}

type fakeBlockUoW struct {
	blockRepo         repository.BlockRepository
	blockTemplateRepo repository.BlockTemplateRepository
	permissionRepo    repository.PermissionRepository
	providerRepo      repository.ProviderRepository
	infraScopeRepo    repository.InfraScopeRepository
	jobRepo           repository.JobRepository
	savedFilterRepo   repository.SavedFilterRepository
}

func (u fakeBlockUoW) Begin(ctx context.Context) error    { return nil }
func (u fakeBlockUoW) Commit(ctx context.Context) error   { return nil }
func (u fakeBlockUoW) Rollback(ctx context.Context) error { return nil }

func (u fakeBlockUoW) BlockRepo() repository.BlockRepository {
	return u.blockRepo
}

func (u fakeBlockUoW) BlockTemplateRepo() repository.BlockTemplateRepository {
	return u.blockTemplateRepo
}

func (u fakeBlockUoW) PermissionRepo() repository.PermissionRepository {
	if u.permissionRepo == nil {
		return fakeBlockAuditPermissionRepo{}
	}
	return u.permissionRepo
}

type fakeBlockAuditPermissionRepo struct {
	repository.PermissionRepository
}

func (fakeBlockAuditPermissionRepo) GetOwnerTeamID(context.Context, meta.EntityType, int64) (int64, error) {
	return 1, nil
}

func (fakeBlockAuditPermissionRepo) GetConsumerTeamID(context.Context, meta.EntityType, int64) (int64, error) {
	return 0, nil
}

type fakeBlockAuditRepo struct {
	repository.AuditRepository
}

func (fakeBlockAuditRepo) Create(context.Context, domainaudit.Entry) error { return nil }

func (fakeBlockUoW) AuditRepo() repository.AuditRepository { return fakeBlockAuditRepo{} }

func (u fakeBlockUoW) ProviderRepo() repository.ProviderRepository {
	return u.providerRepo
}

func (u fakeBlockUoW) InfraScopeRepo() repository.InfraScopeRepository {
	if u.infraScopeRepo == nil {
		return fakeInfraScopeRepo{}
	}
	return u.infraScopeRepo
}

func (u fakeBlockUoW) SavedFilterRepo() repository.SavedFilterRepository {
	return u.savedFilterRepo
}

func (u fakeBlockUoW) JobRepo() repository.JobRepository {
	if u.jobRepo == nil {
		return fakeBlockJobRepo{}
	}
	return u.jobRepo
}

type fakeBlockJobRepo struct {
	getByIDFunc func(ctx context.Context, id int64) (domainjob.Job, error)
}

func (f fakeBlockJobRepo) Count(context.Context, ...repository.QueryOption) (int, error) {
	panic("Count not implemented")
}

func (f fakeBlockJobRepo) GetList(
	context.Context,
	...repository.QueryOption,
) (repository.PaginatedList[domainjob.Job], error) {
	panic("GetList not implemented")
}

func (f fakeBlockJobRepo) GetByID(ctx context.Context, id int64) (domainjob.Job, error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeBlockJobRepo) Update(context.Context, domainjob.Job, ...repository.JobField) error {
	panic("Update not implemented")
}

func (f fakeBlockJobRepo) GetDeletePreview(context.Context, int64) (meta.DeletePreviewImpact, error) {
	panic("GetDeletePreview not implemented")
}

func (f fakeBlockJobRepo) Delete(context.Context, int64) error {
	panic("Delete not implemented")
}

func fakeWithBlockUoW(uow BlockUoW, err error) withBlockUoW {
	return func(ctx context.Context, fn func(BlockUoW) error) error {
		if err != nil {
			return err
		}
		return fn(uow)
	}
}

type fakeBlockAuthorizer struct {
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
	requireAnyConsumerFunc func(
		ctx context.Context,
		repo repository.PermissionRepository,
		caller user.User,
		entity authz.Entity,
		opts ...authz.AuthorizerOption,
	) error
}

func (f fakeBlockAuthorizer) RequireOwner(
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

func (f fakeBlockAuthorizer) RequireScopeConsumer(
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

func (f fakeBlockAuthorizer) RequireAnyConsumer(
	ctx context.Context,
	repo repository.PermissionRepository,
	caller user.User,
	entity authz.Entity,
	opts ...authz.AuthorizerOption,
) error {
	if f.requireAnyConsumerFunc != nil {
		return f.requireAnyConsumerFunc(ctx, repo, caller, entity, opts...)
	}
	return nil
}

type fakeSavedFilterRepo struct {
	getByIDFunc func(ctx context.Context, id int64) (meta.WithMeta[savedfilter.SavedFilter], error)
}

func (f fakeSavedFilterRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	panic("Count not implemented")
}

func (f fakeSavedFilterRepo) List(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[savedfilter.SavedFilter]], error) {
	panic("List not implemented")
}

func (f fakeSavedFilterRepo) GetByID(ctx context.Context, id int64) (meta.WithMeta[savedfilter.SavedFilter], error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeSavedFilterRepo) Create(
	ctx context.Context,
	filter savedfilter.SavedFilter,
) (meta.WithMeta[savedfilter.SavedFilter], error) {
	panic("Create not implemented")
}

func (f fakeSavedFilterRepo) Update(ctx context.Context, filter savedfilter.SavedFilter) error {
	panic("Update not implemented")
}

func (f fakeSavedFilterRepo) Delete(ctx context.Context, id int64) error {
	panic("Delete not implemented")
}

type fakeValidationAPIClient struct{}

func (fakeValidationAPIClient) Get(context.Context, string, map[string]any) api.APIAnswer {
	return api.APIAnswer{Ok: true, Status: 200, Data: map[string]any{}}
}

func jsonValues(values map[string]any) map[string]any {
	data, err := json.Marshal(values)
	if err != nil {
		panic(err)
	}
	var res map[string]any
	if err := json.Unmarshal(data, &res); err != nil {
		panic(err)
	}
	return res
}
