package repository

import (
	"context"

	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/domain/provider"

	mapset "github.com/deckarep/golang-set/v2"
)

type ProviderTypeRepository interface {
	Count(ctx context.Context, opts ...QueryOption) (int, error)
	GetList(ctx context.Context, opts ...QueryOption) (PaginatedList[meta.WithMeta[provider.ProviderType]], error)
	GetByID(ctx context.Context, id int64) (meta.WithMeta[provider.ProviderType], error)
	Create(
		ctx context.Context,
		infraID int64,
		pt provider.ProviderType,
	) (meta.WithMeta[provider.ProviderType], error)
	Update(ctx context.Context, pt provider.ProviderType, fields ...ProviderTypeField) error
	UpdateFields(ctx context.Context, id int64, fields ...Field) error
	LockForSchedule(ctx context.Context, id int64) (lockedByJobID *int64, err error)
	SetLockedByJobID(ctx context.Context, id, jobID int64) error
	ClearLockedByJobID(ctx context.Context, id, jobID int64) (bool, error)
	GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error)
	Delete(ctx context.Context, id int64) error
	Exist(
		ctx context.Context,
		IDs mapset.Set[int64],
		opts ...QueryOption,
	) (mapset.Set[int64], error) // returns new Set with IDs that exist in the DB
}

type ProviderRepository interface {
	Count(ctx context.Context, opts ...QueryOption) (int, error)
	GetList(ctx context.Context, opts ...QueryOption) (PaginatedList[meta.WithMeta[provider.Provider]], error)
	GetByID(ctx context.Context, id int64) (meta.WithMeta[provider.Provider], error)
	GetProvidersMissingValues(
		ctx context.Context,
		providerTypeID int64,
		valueKeys []string,
		limit int,
	) ([]meta.Link, error)
	LockForUpdate(ctx context.Context, id int64) error
	Create(ctx context.Context, infraID int64, p provider.Provider) (meta.WithMeta[provider.Provider], error)
	// BulkCreate skips providers whose name the infra already has and returns the names it inserted.
	BulkCreate(
		ctx context.Context,
		infraID int64,
		providers []provider.Provider,
	) (created mapset.Set[string], err error)
	// LockManagedBySync locks the given providers that are of the type and managed by sync, in ID order, and returns
	// the IDs it locked.
	LockManagedBySync(ctx context.Context, providerTypeID int64, ids []int64) (mapset.Set[int64], error)
	Update(ctx context.Context, p provider.Provider, fields ...ProviderField) error
	// BulkUpdateSyncValues writes the values of the given providers and returns how many of them changed.
	BulkUpdateSyncValues(ctx context.Context, providers []provider.Provider) (changed int, err error)
	ClearManagedBySync(ctx context.Context, providerTypeID int64) error
	GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error)
	// GetSyncDeletePreviews returns the delete impact of each provider that sync cannot delete. Unlike a manual
	// delete, sync does not delete a scope default. A provider that nothing blocks has no entry.
	GetSyncDeletePreviews(ctx context.Context, ids []int64) (map[int64]meta.DeletePreviewImpact, error)
	Delete(ctx context.Context, id int64) error
	BulkDelete(ctx context.Context, ids []int64) error
	Exist(
		ctx context.Context,
		IDs mapset.Set[int64],
		opts ...QueryOption,
	) (mapset.Set[int64], error) // returns new Set with IDs that exist in the DB
}

func WithInfraID(id int64) QueryOption {
	return func(qs *QuerySpec) {
		qs.Filters = append(qs.Filters, Filter{
			Field: "infra_id",
			Op:    OpEq,
			Value: id,
		})
	}
}

func WithProviderTypeID(id int64) QueryOption {
	return func(qs *QuerySpec) {
		qs.Filters = append(qs.Filters, Filter{
			Field: "provider_type_id",
			Op:    OpEq,
			Value: id,
		})
	}
}
