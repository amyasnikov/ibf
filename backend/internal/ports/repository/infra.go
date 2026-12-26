package repository

import (
	"context"

	mapset "github.com/deckarep/golang-set/v2"

	"github.com/amyasnikov/ibf/internal/domain/infra"
	"github.com/amyasnikov/ibf/internal/domain/meta"
)

type InfraRepository interface {
	Count(ctx context.Context, opts ...QueryOption) (int, error)
	GetList(ctx context.Context, opts ...QueryOption) (PaginatedList[meta.WithMeta[infra.Infra]], error)
	GetByID(ctx context.Context, id int64) (meta.WithMeta[infra.Infra], error)
	Create(ctx context.Context, i infra.Infra) (meta.WithMeta[infra.Infra], error)
	Update(ctx context.Context, i infra.Infra, fields ...InfraField) error
	GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error)
	Delete(ctx context.Context, id int64) error
	LockForUpdate(ctx context.Context, id int64) error
	LockForSchedule(ctx context.Context, id int64) (*int64, error)
	FindLockedScope(ctx context.Context, infraID int64) (scopeID int64, lockedBy meta.Link, err error)
	SetLockedByJobID(ctx context.Context, id, jobID int64) error
	ClearLockedByJobID(ctx context.Context, id, jobID int64) (bool, error)
	ApplyDataSourceRefCountDelta(ctx context.Context, infraID int64, oldRefs, newRefs []int64) error
}

type InfraScopeRepository interface {
	Count(ctx context.Context, opts ...QueryOption) (int, error)
	GetList(ctx context.Context, opts ...QueryOption) (PaginatedList[meta.WithMeta[infra.InfraScope]], error)
	GetByID(ctx context.Context, id int64) (meta.WithMeta[infra.InfraScope], error)
	GetFullByID(ctx context.Context, id int64) (infra.FullInfraScope, error)
	LockForSchedule(ctx context.Context, id int64) (lockedByJobID *int64, err error)
	SetLockedByJobID(ctx context.Context, id, jobID int64) error
	ClearLockedByJobID(ctx context.Context, id, jobID int64) (bool, error)
	Create(ctx context.Context, t infra.InfraScope) (meta.WithMeta[infra.InfraScope], error)
	Update(ctx context.Context, t infra.InfraScope, fields ...InfraScopeField) error
	// SetStateProviders replaces the providers recorded in the scope state.
	SetStateProviders(ctx context.Context, scopeID int64, providerIDs mapset.Set[int64]) error
	GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error)
	Delete(ctx context.Context, id int64) error
}

// filters both infra and scope by RW accessibility for a certain user
func WithTeamAccess(userID int64) QueryOption {
	return func(qs *QuerySpec) {
		qs.ComplexFilters.TeamAccess = &teamAccess{
			UserID: userID,
		}
	}
}
