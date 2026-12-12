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
	LockForUpdate(ctx context.Context, id int64) error
	Create(ctx context.Context, infraID int64, p provider.Provider) (meta.WithMeta[provider.Provider], error)
	Update(ctx context.Context, p provider.Provider, fields ...ProviderField) error
	UpdateSyncValues(ctx context.Context, id int64, values map[string]any) (changed bool, err error)
	ClearManagedBySync(ctx context.Context, providerTypeID int64) error
	GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error)
	GetSyncDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error)
	Delete(ctx context.Context, id int64) error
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
