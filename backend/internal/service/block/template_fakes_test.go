package block

import (
	"context"
	"time"

	mapset "github.com/deckarep/golang-set/v2"

	domblock "github.com/amyasnikov/infrabuf/internal/domain/block"
	"github.com/amyasnikov/infrabuf/internal/domain/datasource"
	domaininfra "github.com/amyasnikov/infrabuf/internal/domain/infra"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	domainprovider "github.com/amyasnikov/infrabuf/internal/domain/provider"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/internal/service/authz"
)

type fakeBlockTemplateRepo struct {
	countFunc                    func(ctx context.Context, opts ...repository.QueryOption) (int, error)
	getListFunc                  func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[domblock.BlockTemplate], error)
	getByIDFunc                  func(ctx context.Context, id int64) (meta.WithMeta[domblock.BlockTemplate], error)
	existFunc                    func(ctx context.Context, ids mapset.Set[int64]) (mapset.Set[int64], error)
	existWithOptsFunc            func(ctx context.Context, ids mapset.Set[int64], opts ...repository.QueryOption) (mapset.Set[int64], error)
	findCircularDependenciesFunc func(ctx context.Context, infraID int64, sourceID int64, targetIDs mapset.Set[int64]) (mapset.Set[int64], error)
	createFunc                   func(ctx context.Context, infraID int64, t domblock.BlockTemplate) (meta.WithMeta[domblock.BlockTemplate], error)
	updateFunc                   func(ctx context.Context, infraID int64, t domblock.BlockTemplate, fields ...repository.BlockTemplateField) error
	getDeletePreviewFunc         func(ctx context.Context, id int64) (meta.DeletePreviewImpact, error)
	deleteFunc                   func(ctx context.Context, id int64) error
}

func (f fakeBlockTemplateRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	if f.countFunc != nil {
		return f.countFunc(ctx, opts...)
	}
	panic("Count not implemented")
}

func (f fakeBlockTemplateRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[domblock.BlockTemplate]], error) {
	if f.getListFunc != nil {
		items, err := f.getListFunc(ctx, opts...)
		if err != nil {
			return repository.PaginatedList[meta.WithMeta[domblock.BlockTemplate]]{}, err
		}
		spec := repository.NewQuerySpec(opts...)
		return repository.PaginatedList[meta.WithMeta[domblock.BlockTemplate]]{
			Page:     spec.Page,
			PageSize: spec.PageSize,
			Items:    items,
		}, nil
	}
	panic("GetList not implemented")
}

func (f fakeBlockTemplateRepo) GetByID(
	ctx context.Context,
	id int64,
) (meta.WithMeta[domblock.BlockTemplate], error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeBlockTemplateRepo) Exist(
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

func (f fakeBlockTemplateRepo) FindCircularDependencies(
	ctx context.Context,
	infraID int64,
	sourceID int64,
	targetIDs mapset.Set[int64],
) (mapset.Set[int64], error) {
	if f.findCircularDependenciesFunc != nil {
		return f.findCircularDependenciesFunc(ctx, infraID, sourceID, targetIDs)
	}
	panic("FindCircularDependencies not implemented")
}

func (f fakeBlockTemplateRepo) Create(
	ctx context.Context,
	infraID int64,
	t domblock.BlockTemplate,
) (meta.WithMeta[domblock.BlockTemplate], error) {
	if f.createFunc != nil {
		return f.createFunc(ctx, infraID, t)
	}
	panic("Create not implemented")
}

func (f fakeBlockTemplateRepo) Update(
	ctx context.Context,
	infraID int64,
	t domblock.BlockTemplate,
	fields ...repository.BlockTemplateField,
) error {
	if f.updateFunc != nil {
		return f.updateFunc(ctx, infraID, t, fields...)
	}
	panic("Update not implemented")
}

func (f fakeBlockTemplateRepo) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	if f.getDeletePreviewFunc != nil {
		return f.getDeletePreviewFunc(ctx, id)
	}
	panic("GetDeletePreview not implemented")
}

func (f fakeBlockTemplateRepo) Delete(ctx context.Context, id int64) error {
	if f.deleteFunc != nil {
		return f.deleteFunc(ctx, id)
	}
	panic("Delete not implemented")
}

type fakeProviderTypeRepo struct {
	existFunc         func(ctx context.Context, ids mapset.Set[int64]) (mapset.Set[int64], error)
	existWithOptsFunc func(ctx context.Context, ids mapset.Set[int64], opts ...repository.QueryOption) (mapset.Set[int64], error)
}

func (f fakeProviderTypeRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	panic("Count not implemented")
}

func (f fakeProviderTypeRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[domainprovider.ProviderType]], error) {
	panic("GetList not implemented")
}

func (f fakeProviderTypeRepo) GetByID(
	ctx context.Context,
	id int64,
) (meta.WithMeta[domainprovider.ProviderType], error) {
	panic("GetByID not implemented")
}

func (f fakeProviderTypeRepo) Create(
	ctx context.Context,
	infraID int64,
	pt domainprovider.ProviderType,
) (meta.WithMeta[domainprovider.ProviderType], error) {
	panic("Create not implemented")
}

func (f fakeProviderTypeRepo) Update(
	ctx context.Context,
	pt domainprovider.ProviderType,
	fields ...repository.ProviderTypeField,
) error {
	panic("Update not implemented")
}

func (f fakeProviderTypeRepo) UpdateFields(ctx context.Context, id int64, fields ...repository.Field) error {
	panic("UpdateFields not implemented")
}

func (f fakeProviderTypeRepo) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	panic("GetDeletePreview not implemented")
}

func (f fakeProviderTypeRepo) Delete(ctx context.Context, id int64) error {
	panic("Delete not implemented")
}

func (f fakeProviderTypeRepo) Exist(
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

func (f fakeProviderTypeRepo) LockForSchedule(context.Context, int64) (*int64, error) {
	return nil, nil
}

func (f fakeProviderTypeRepo) SetLockedByJobID(context.Context, int64, int64) error {
	return nil
}

func (f fakeProviderTypeRepo) ClearLockedByJobID(context.Context, int64, int64) (bool, error) {
	return true, nil
}

type fakeDataSourceRepo struct {
	getByIDFunc func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error)
}

func (f fakeDataSourceRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	panic("Count not implemented")
}

func (f fakeDataSourceRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[datasource.GenericDataSource]], error) {
	panic("GetList not implemented")
}

func (f fakeDataSourceRepo) GetByID(
	ctx context.Context,
	id int64,
) (meta.WithMeta[datasource.GenericDataSource], error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeDataSourceRepo) GetByDataFileID(
	ctx context.Context,
	id int64,
) (meta.WithMeta[datasource.GenericDataSource], error) {
	panic("GetByDataFileID not implemented")
}

func (f fakeDataSourceRepo) Create(
	ctx context.Context,
	teamID int64,
	ds datasource.GenericDataSource,
) (meta.WithMeta[datasource.GenericDataSource], error) {
	panic("Create not implemented")
}

func (f fakeDataSourceRepo) Update(
	ctx context.Context,
	ds datasource.GenericDataSource,
	fields ...repository.DataSourceField,
) error {
	panic("Update not implemented")
}

func (f fakeDataSourceRepo) UpdateFields(ctx context.Context, id int64, fields ...repository.Field) error {
	panic("UpdateFields not implemented")
}

func (f fakeDataSourceRepo) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	panic("GetDeletePreview not implemented")
}

func (f fakeDataSourceRepo) Delete(ctx context.Context, id int64) error {
	panic("Delete not implemented")
}

func (f fakeDataSourceRepo) LockForSchedule(context.Context, int64) (*int64, error) {
	return nil, nil
}

func (f fakeDataSourceRepo) SetLockedByJobID(context.Context, int64, int64) error {
	return nil
}

func (f fakeDataSourceRepo) ClearLockedByJobID(context.Context, int64, int64) (bool, error) {
	return true, nil
}

type fakeDataFileRepo struct {
	getByIDFunc                func(ctx context.Context, id int64) (meta.WithMeta[datasource.DataFile], error)
	getByDataSourceAndPathFunc func(
		ctx context.Context,
		dataSourceID int64,
		path string,
	) (meta.WithMeta[datasource.DataFile], error)
	fillContentsFunc func(ctx context.Context, df *datasource.DataFile) error
}

func (f fakeDataFileRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	panic("Count not implemented")
}

func (f fakeDataFileRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[datasource.DataFile]], error) {
	panic("GetList not implemented")
}

func (f fakeDataFileRepo) FillContents(ctx context.Context, df *datasource.DataFile) error {
	if f.fillContentsFunc != nil {
		return f.fillContentsFunc(ctx, df)
	}
	panic("FillContents not implemented")
}

func (f fakeDataFileRepo) BulkCreate(
	ctx context.Context,
	datasourceID int64,
	datafiles []datasource.DataFile,
) error {
	panic("BulkCreate not implemented")
}

func (f fakeDataFileRepo) BulkUpdate(ctx context.Context, datafiles []datasource.DataFile) error {
	panic("BulkUpdate not implemented")
}

func (f fakeDataFileRepo) BulkDelete(ctx context.Context, ids []int64) error {
	panic("BulkDelete not implemented")
}

func (f fakeDataFileRepo) GetByID(
	ctx context.Context,
	id int64,
) (meta.WithMeta[datasource.DataFile], error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeDataFileRepo) GetByDataSourceAndPath(
	ctx context.Context,
	dataSourceID int64,
	path string,
) (meta.WithMeta[datasource.DataFile], error) {
	if f.getByDataSourceAndPathFunc != nil {
		return f.getByDataSourceAndPathFunc(ctx, dataSourceID, path)
	}
	panic("GetByDataSourceAndPath not implemented")
}

func (f fakeDataFileRepo) Create(
	ctx context.Context,
	datasourceID int64,
	datafile datasource.DataFile,
) (meta.WithMeta[datasource.DataFile], error) {
	panic("Create not implemented")
}

func (f fakeDataFileRepo) Update(
	ctx context.Context,
	datafile datasource.DataFile,
	fields ...repository.DataFileField,
) error {
	panic("Update not implemented")
}

func (f fakeDataFileRepo) Delete(ctx context.Context, id int64) error {
	panic("Delete not implemented")
}

type fakePermissionRepo struct {
	getOwnerTeamIDFunc func(ctx context.Context, entityType meta.EntityType, entityID int64) (int64, error)
}

func (f fakePermissionRepo) GetOwnerTeamID(
	ctx context.Context,
	entityType meta.EntityType,
	entityID int64,
) (int64, error) {
	if f.getOwnerTeamIDFunc != nil {
		return f.getOwnerTeamIDFunc(ctx, entityType, entityID)
	}
	panic("GetOwnerTeamID not implemented")
}

func (f fakePermissionRepo) GetConsumerTeamID(
	ctx context.Context,
	entityType meta.EntityType,
	entityID int64,
) (int64, error) {
	panic("GetConsumerTeamID not implemented")
}

func (f fakePermissionRepo) GetAllConsumerTeamIDs(
	ctx context.Context,
	entityType meta.EntityType,
	entityID int64,
) ([]int64, error) {
	panic("GetAllConsumerTeamIDs not implemented")
}

func (f fakePermissionRepo) GetUserTeamIDs(_ context.Context, _ int64) (mapset.Set[int64], error) {
	panic("GetUserTeamIDs not implemented")
}

func (f fakePermissionRepo) IsUserInTeams(
	ctx context.Context,
	userID int64,
	teamIDs ...int64,
) (bool, error) {
	panic("IsUserInTeams not implemented")
}

type fakeBlockTemplateUoW struct {
	blockTemplateRepo repository.BlockTemplateRepository
	providerTypeRepo  repository.ProviderTypeRepository
	permissionRepo    repository.PermissionRepository
	dataSourceRepo    repository.DataSourceRepository
	dataFileRepo      repository.DataFileRepository
	infraRepo         repository.InfraRepository
}

func (fakeBlockTemplateUoW) AuditRepo() repository.AuditRepository { return fakeBlockAuditRepo{} }

func (u fakeBlockTemplateUoW) Begin(ctx context.Context) error    { return nil }
func (u fakeBlockTemplateUoW) Commit(ctx context.Context) error   { return nil }
func (u fakeBlockTemplateUoW) Rollback(ctx context.Context) error { return nil }

func (u fakeBlockTemplateUoW) BlockTemplateRepo() repository.BlockTemplateRepository {
	return u.blockTemplateRepo
}

func (u fakeBlockTemplateUoW) PermissionRepo() repository.PermissionRepository {
	return u.permissionRepo
}

func (u fakeBlockTemplateUoW) ProviderTypeRepo() repository.ProviderTypeRepository {
	return u.providerTypeRepo
}

func (u fakeBlockTemplateUoW) DataSourceRepo() repository.DataSourceRepository {
	return u.dataSourceRepo
}

func (u fakeBlockTemplateUoW) DataFileRepo() repository.DataFileRepository {
	return u.dataFileRepo
}

func (u fakeBlockTemplateUoW) InfraRepo() repository.InfraRepository {
	if u.infraRepo != nil {
		return u.infraRepo
	}
	return fakeBlockTemplateInfraRepo{}
}

type fakeBlockTemplateInfraRepo struct {
	lockForUpdateFunc                func(ctx context.Context, id int64) error
	applyDataSourceRefCountDeltaFunc func(
		ctx context.Context,
		infraID int64,
		oldRefs, newRefs []int64,
	) error
}

func (f fakeBlockTemplateInfraRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	panic("Count not implemented")
}

func (f fakeBlockTemplateInfraRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[domaininfra.Infra]], error) {
	panic("GetList not implemented")
}

func (f fakeBlockTemplateInfraRepo) GetByID(
	ctx context.Context,
	id int64,
) (meta.WithMeta[domaininfra.Infra], error) {
	return meta.NewMeta(
		domaininfra.Infra{ID: id, Name: "core", Team: meta.Link{ID: 1, Name: "NET"}},
		time.Time{},
		time.Time{},
	), nil
}

func (f fakeBlockTemplateInfraRepo) Create(
	ctx context.Context,
	i domaininfra.Infra,
) (meta.WithMeta[domaininfra.Infra], error) {
	panic("Create not implemented")
}

func (f fakeBlockTemplateInfraRepo) Update(
	ctx context.Context,
	i domaininfra.Infra,
	fields ...repository.InfraField,
) error {
	panic("Update not implemented")
}

func (f fakeBlockTemplateInfraRepo) GetDeletePreview(
	ctx context.Context,
	id int64,
) (meta.DeletePreviewImpact, error) {
	panic("GetDeletePreview not implemented")
}

func (f fakeBlockTemplateInfraRepo) Delete(ctx context.Context, id int64) error {
	panic("Delete not implemented")
}

func (f fakeBlockTemplateInfraRepo) LockForUpdate(ctx context.Context, id int64) error {
	if f.lockForUpdateFunc != nil {
		return f.lockForUpdateFunc(ctx, id)
	}
	return nil
}

func (f fakeBlockTemplateInfraRepo) ApplyDataSourceRefCountDelta(
	ctx context.Context,
	infraID int64,
	oldRefs, newRefs []int64,
) error {
	if f.applyDataSourceRefCountDeltaFunc != nil {
		return f.applyDataSourceRefCountDeltaFunc(ctx, infraID, oldRefs, newRefs)
	}
	return nil
}

func fakeWithBlockTemplateUoW(uow BlockTemplateUoW, err error) withBlockTemplateUoW {
	return func(ctx context.Context, fn func(BlockTemplateUoW) error) error {
		if err != nil {
			return err
		}
		return fn(uow)
	}
}

type fakeBlockTemplateAuthorizer struct {
	requireOwnerFunc func(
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

func (f fakeBlockTemplateAuthorizer) RequireOwner(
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

func (f fakeBlockTemplateAuthorizer) RequireAnyConsumer(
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
