package block

import (
	"context"
	"encoding/json"

	mapset "github.com/deckarep/golang-set/v2"

	domblock "github.com/amyasnikov/iacinator/internal/domain/block"
	"github.com/amyasnikov/iacinator/internal/domain/infra"
	domainjob "github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	domainprovider "github.com/amyasnikov/iacinator/internal/domain/provider"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/api"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service/authz"
)

type fakeBlockRepo struct {
	countFunc                    func(ctx context.Context, opts ...repository.QueryOption) (int, error)
	getListFunc                  func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[domblock.Block], error)
	getByIDFunc                  func(ctx context.Context, id int64) (meta.WithMeta[domblock.Block], error)
	existFunc                    func(ctx context.Context, ids mapset.Set[int64]) (mapset.Set[int64], error)
	existWithOptsFunc            func(ctx context.Context, ids mapset.Set[int64], opts ...repository.QueryOption) (mapset.Set[int64], error)
	findCircularDependenciesFunc func(ctx context.Context, tenantID int64, sourceID int64, targetIDs mapset.Set[int64]) (mapset.Set[int64], error)
	createFunc                   func(ctx context.Context, tenantID int64, b domblock.Block) (meta.WithMeta[domblock.Block], error)
	updateFunc                   func(ctx context.Context, tenantID int64, b domblock.Block, fields ...repository.BlockField) error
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
	tenantID int64,
	sourceID int64,
	targetIDs mapset.Set[int64],
) (mapset.Set[int64], error) {
	if f.findCircularDependenciesFunc != nil {
		return f.findCircularDependenciesFunc(ctx, tenantID, sourceID, targetIDs)
	}
	panic("FindCircularDependencies not implemented")
}

func (f fakeBlockRepo) Create(
	ctx context.Context,
	tenantID int64,
	b domblock.Block,
) (meta.WithMeta[domblock.Block], error) {
	if f.createFunc != nil {
		return f.createFunc(ctx, tenantID, b)
	}
	panic("Create not implemented")
}

func (f fakeBlockRepo) Update(
	ctx context.Context,
	tenantID int64,
	b domblock.Block,
	fields ...repository.BlockField,
) error {
	if f.updateFunc != nil {
		return f.updateFunc(ctx, tenantID, b, fields...)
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

type fakeInfraTenantRepo struct {
	getByIDFunc                     func(ctx context.Context, id int64) (meta.WithMeta[infra.InfraTenant], error)
	lockForUpdateFunc               func(ctx context.Context, entityID int64) (*int64, error)
	setLockedByJobIDFunc            func(ctx context.Context, entityID, jobID int64) error
	clearLockedByJobIDIfMatchesFunc func(ctx context.Context, entityID, jobID int64) error
}

func (f fakeInfraTenantRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	panic("Count not implemented")
}

func (f fakeInfraTenantRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[infra.InfraTenant]], error) {
	panic("GetList not implemented")
}

func (f fakeInfraTenantRepo) GetByID(
	ctx context.Context,
	id int64,
) (meta.WithMeta[infra.InfraTenant], error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeInfraTenantRepo) GetFullByID(
	ctx context.Context,
	id int64,
) (infra.FullInfraTenant, error) {
	panic("GetFullByID not implemented")
}

func (f fakeInfraTenantRepo) LockForUpdateAndGetLockedByJobID(ctx context.Context, entityID int64) (*int64, error) {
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
	t infra.InfraTenant,
) (meta.WithMeta[infra.InfraTenant], error) {
	panic("Create not implemented")
}

func (f fakeInfraTenantRepo) Update(
	ctx context.Context,
	grantedToID *int64,
	t infra.InfraTenant,
	fields ...repository.InfraTenantField,
) error {
	panic("Update not implemented")
}

func (f fakeInfraTenantRepo) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	panic("GetDeletePreview not implemented")
}

func (f fakeInfraTenantRepo) Delete(ctx context.Context, id int64) error {
	panic("Delete not implemented")
}

type fakeBlockUoW struct {
	blockRepo         repository.BlockRepository
	blockTemplateRepo repository.BlockTemplateRepository
	permissionRepo    repository.PermissionRepository
	providerRepo      repository.ProviderRepository
	infraTenantRepo   repository.InfraTenantRepository
	jobRepo           repository.JobRepository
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
	return u.permissionRepo
}

func (u fakeBlockUoW) ProviderRepo() repository.ProviderRepository {
	return u.providerRepo
}

func (u fakeBlockUoW) InfraTenantRepo() repository.InfraTenantRepository {
	if u.infraTenantRepo == nil {
		return fakeInfraTenantRepo{}
	}
	return u.infraTenantRepo
}

func (u fakeBlockUoW) JobRepo() repository.JobRepository {
	if u.jobRepo == nil {
		return fakeBlockJobRepo{}
	}
	return u.jobRepo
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
	requireTenantGranteeFunc func(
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

func (f fakeBlockAuthorizer) RequireTenantGrantee(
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

type fakeBlockJobRepo struct {
	getByIDFunc func(ctx context.Context, id int64) (domainjob.Job, error)
}

func (f fakeBlockJobRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	panic("Count not implemented")
}

func (f fakeBlockJobRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[domainjob.Job], error) {
	panic("GetList not implemented")
}

func (f fakeBlockJobRepo) GetByID(ctx context.Context, id int64) (domainjob.Job, error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeBlockJobRepo) Update(ctx context.Context, jb domainjob.Job) error {
	panic("Update not implemented")
}

func (f fakeBlockJobRepo) StartNew(
	ctx context.Context,
	startedByUserID int64,
	wf domainjob.Workflow,
	arguments []byte,
) (domainjob.Job, error) {
	panic("StartNew not implemented")
}

func (f fakeBlockJobRepo) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	panic("GetDeletePreview not implemented")
}

func (f fakeBlockJobRepo) Delete(ctx context.Context, id int64) error {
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
