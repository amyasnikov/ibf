package repository

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/customfilter"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

type CustomFilterRepository interface {
	Count(ctx context.Context, opts ...QueryOption) (int, error)
	List(ctx context.Context, opts ...QueryOption) (
		PaginatedList[meta.WithMeta[customfilter.CustomFilter]], error,
	)
	GetByID(ctx context.Context, id int64) (meta.WithMeta[customfilter.CustomFilter], error)
	Create(
		ctx context.Context,
		filter customfilter.CustomFilter,
	) (meta.WithMeta[customfilter.CustomFilter], error)
	Update(ctx context.Context, filter customfilter.CustomFilter) error
	Delete(ctx context.Context, id int64) error
}
