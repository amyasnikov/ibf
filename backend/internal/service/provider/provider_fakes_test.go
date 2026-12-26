package provider

import (
	"context"

	mapset "github.com/deckarep/golang-set/v2"

	"github.com/amyasnikov/ibf/internal/domain/meta"
	domainprovider "github.com/amyasnikov/ibf/internal/domain/provider"
	"github.com/amyasnikov/ibf/internal/ports/repository"
)

type fakeProviderRepo struct {
	repository.ProviderRepository
	countFunc            func(ctx context.Context, opts ...repository.QueryOption) (int, error)
	getListFunc          func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[domainprovider.Provider], error)
	getByIDFunc          func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.Provider], error)
	getMissingValuesFunc func(ctx context.Context, typeID int64, keys []string, limit int) ([]meta.Link, error)
	createFunc           func(ctx context.Context, infraID int64, p domainprovider.Provider) (meta.WithMeta[domainprovider.Provider], error)
	updateFunc           func(ctx context.Context, p domainprovider.Provider, fields ...repository.ProviderField) error
	getDeletePreviewFunc func(ctx context.Context, id int64) (meta.DeletePreviewImpact, error)
	deleteFunc           func(ctx context.Context, id int64) error
	existFunc            func(ctx context.Context, ids mapset.Set[int64]) (mapset.Set[int64], error)
}

func (f fakeProviderRepo) LockForUpdate(context.Context, int64) error { return nil }

func (f fakeProviderRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	if f.countFunc != nil {
		return f.countFunc(ctx, opts...)
	}
	panic("Count not implemented")
}

func (f fakeProviderRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[domainprovider.Provider]], error) {
	if f.getListFunc != nil {
		items, err := f.getListFunc(ctx, opts...)
		if err != nil {
			return repository.PaginatedList[meta.WithMeta[domainprovider.Provider]]{}, err
		}
		spec := repository.NewQuerySpec(opts...)
		return repository.PaginatedList[meta.WithMeta[domainprovider.Provider]]{
			Page:     spec.Page,
			PageSize: spec.PageSize,
			Items:    items,
		}, nil
	}
	panic("GetList not implemented")
}

func (f fakeProviderRepo) GetByID(
	ctx context.Context,
	id int64,
) (meta.WithMeta[domainprovider.Provider], error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeProviderRepo) GetProvidersMissingValues(
	ctx context.Context,
	typeID int64,
	keys []string,
	limit int,
) ([]meta.Link, error) {
	if f.getMissingValuesFunc != nil {
		return f.getMissingValuesFunc(ctx, typeID, keys, limit)
	}
	return []meta.Link{}, nil
}

func (f fakeProviderRepo) Create(
	ctx context.Context,
	infraID int64,
	p domainprovider.Provider,
) (meta.WithMeta[domainprovider.Provider], error) {
	if f.createFunc != nil {
		return f.createFunc(ctx, infraID, p)
	}
	panic("Create not implemented")
}

func (f fakeProviderRepo) Update(
	ctx context.Context,
	p domainprovider.Provider,
	fields ...repository.ProviderField,
) error {
	if f.updateFunc != nil {
		return f.updateFunc(ctx, p, fields...)
	}
	panic("Update not implemented")
}

func (f fakeProviderRepo) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	if f.getDeletePreviewFunc != nil {
		return f.getDeletePreviewFunc(ctx, id)
	}
	panic("GetDeletePreview not implemented")
}

func (f fakeProviderRepo) Delete(ctx context.Context, id int64) error {
	if f.deleteFunc != nil {
		return f.deleteFunc(ctx, id)
	}
	panic("Delete not implemented")
}

func (f fakeProviderRepo) Exist(
	ctx context.Context,
	ids mapset.Set[int64],
	opts ...repository.QueryOption,
) (mapset.Set[int64], error) {
	if f.existFunc != nil {
		return f.existFunc(ctx, ids)
	}
	panic("Exist not implemented")
}

type fakeProviderUoW struct {
	providerRepo     repository.ProviderRepository
	providerTypeRepo repository.ProviderTypeRepository
	permissionRepo   repository.PermissionRepository
}

func (fakeProviderUoW) InfraRepo() repository.InfraRepository { return fakeInfraRepo{} }

func (fakeProviderUoW) AuditRepo() repository.AuditRepository { return fakeAuditRepo{} }

func (fakeProviderUoW) JobRepo() repository.JobRepository { return nil }

func (u fakeProviderUoW) Begin(ctx context.Context) error    { return nil }
func (u fakeProviderUoW) Commit(ctx context.Context) error   { return nil }
func (u fakeProviderUoW) Rollback(ctx context.Context) error { return nil }

func (u fakeProviderUoW) ProviderRepo() repository.ProviderRepository {
	return u.providerRepo
}

func (u fakeProviderUoW) ProviderTypeRepo() repository.ProviderTypeRepository {
	return u.providerTypeRepo
}

func (u fakeProviderUoW) PermissionRepo() repository.PermissionRepository {
	return u.permissionRepo
}

func fakeWithProviderUoW(uow ProviderUoW, err error) withProviderUoW {
	return func(ctx context.Context, fn func(ProviderUoW) error) error {
		if err != nil {
			return err
		}
		return fn(uow)
	}
}

// fakeSyncProviderRepo answers the bulk calls of a provider sync from its fields and records what it was asked.
type fakeSyncProviderRepo struct {
	repository.ProviderRepository
	created  mapset.Set[string]
	locked   mapset.Set[int64]
	changed  int
	previews map[int64]meta.DeletePreviewImpact

	calls        []string
	createdNames []string
	lockedIDs    []int64
	updatedIDs   []int64
	previewedIDs []int64
	deletedIDs   []int64
}

func (f *fakeSyncProviderRepo) BulkCreate(
	_ context.Context,
	_ int64,
	providers []domainprovider.Provider,
) (mapset.Set[string], error) {
	f.calls = append(f.calls, "BulkCreate")
	for i := range providers {
		f.createdNames = append(f.createdNames, providers[i].Name)
	}
	return f.created, nil
}

func (f *fakeSyncProviderRepo) LockManagedBySync(_ context.Context, _ int64, ids []int64) (mapset.Set[int64], error) {
	f.calls = append(f.calls, "LockManagedBySync")
	f.lockedIDs = ids
	return f.locked, nil
}

func (f *fakeSyncProviderRepo) BulkUpdateSyncValues(
	_ context.Context,
	providers []domainprovider.Provider,
) (int, error) {
	f.calls = append(f.calls, "BulkUpdateSyncValues")
	for i := range providers {
		f.updatedIDs = append(f.updatedIDs, providers[i].ID)
	}
	return f.changed, nil
}

func (f *fakeSyncProviderRepo) GetSyncDeletePreviews(
	_ context.Context,
	ids []int64,
) (map[int64]meta.DeletePreviewImpact, error) {
	f.calls = append(f.calls, "GetSyncDeletePreviews")
	f.previewedIDs = ids
	return f.previews, nil
}

func (f *fakeSyncProviderRepo) BulkDelete(_ context.Context, ids []int64) error {
	f.calls = append(f.calls, "BulkDelete")
	f.deletedIDs = ids
	return nil
}
