package repository

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/customfilter"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

type CustomFilterRepository interface {
	Count(ctx context.Context, scopeID int64) (int, error)
	GetList(ctx context.Context, scopeID int64, page, pageSize int) (
		PaginatedList[meta.WithMeta[customfilter.CustomFilter]], error,
	)
	GetByID(ctx context.Context, id int64) (meta.WithMeta[customfilter.CustomFilter], error)
	Create(
		ctx context.Context,
		scopeID int64,
		filter customfilter.CustomFilter,
	) (meta.WithMeta[customfilter.CustomFilter], error)
	Update(ctx context.Context, filter customfilter.CustomFilter) error
	Delete(ctx context.Context, id int64) error
}
