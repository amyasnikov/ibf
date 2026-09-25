package repository

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/savedfilter"
)

type SavedFilterRepository interface {
	Count(ctx context.Context, opts ...QueryOption) (int, error)
	List(ctx context.Context, opts ...QueryOption) (
		PaginatedList[meta.WithMeta[savedfilter.SavedFilter]], error,
	)
	GetByID(ctx context.Context, id int64) (meta.WithMeta[savedfilter.SavedFilter], error)
	Create(
		ctx context.Context,
		filter savedfilter.SavedFilter,
	) (meta.WithMeta[savedfilter.SavedFilter], error)
	Update(ctx context.Context, filter savedfilter.SavedFilter) error
	Delete(ctx context.Context, id int64) error
}
