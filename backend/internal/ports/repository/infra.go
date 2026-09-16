package repository

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/infra"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

type InfraRepository interface {
	Count(ctx context.Context, opts ...QueryOption) (int, error)
	GetList(ctx context.Context, opts ...QueryOption) (PaginatedList[meta.WithMeta[infra.Infra]], error)
	GetByID(ctx context.Context, id int64) (meta.WithMeta[infra.Infra], error)
	Create(ctx context.Context, teamID int64, i infra.Infra) (meta.WithMeta[infra.Infra], error)
	Update(ctx context.Context, teamID int64, i infra.Infra, fields ...InfraField) error
	GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error)
	Delete(ctx context.Context, id int64) error
	LockForUpdate(ctx context.Context, id int64) error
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
	Create(
		ctx context.Context,
		grantedToID *int64,
		t infra.InfraScope,
	) (meta.WithMeta[infra.InfraScope], error)
	Update(ctx context.Context, grantedToID *int64, t infra.InfraScope, fields ...InfraScopeField) error
	GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error)
	Delete(ctx context.Context, id int64) error
}

// filters both infra and scope by RW accessibility for a certain user
func WithTeamAccess(userID int64) QueryOption {
	return func(qs *QuerySpec) {
		qs.ComplexFilters["team_access"] = map[string]any{
			"user_id": userID,
		}
	}
}
