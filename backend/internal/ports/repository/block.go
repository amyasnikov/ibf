package repository

import (
	"context"

	mapset "github.com/deckarep/golang-set/v2"

	"github.com/amyasnikov/iacinator/internal/domain/block"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

type BlockTemplateRepository interface {
	Count(ctx context.Context, opts ...QueryOption) (int, error)
	GetList(ctx context.Context, opts ...QueryOption) (PaginatedList[meta.WithMeta[block.BlockTemplate]], error)
	GetByID(ctx context.Context, id int64) (meta.WithMeta[block.BlockTemplate], error)
	Exist(
		ctx context.Context,
		IDs mapset.Set[int64],
		opts ...QueryOption,
	) (mapset.Set[int64], error) // returns new Set with IDs that exist in the DB
	FindCircularDependencies(
		ctx context.Context,
		infraID int64,
		sourceID int64,
		targetIDs mapset.Set[int64],
	) (mapset.Set[int64], error)
	Create(ctx context.Context, infraID int64, t block.BlockTemplate) (meta.WithMeta[block.BlockTemplate], error)
	Update(ctx context.Context, infraID int64, t block.BlockTemplate, fields ...BlockTemplateField) error
	GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error)
	Delete(ctx context.Context, id int64) error
}

type BlockRepository interface {
	Count(ctx context.Context, opts ...QueryOption) (int, error)
	GetList(ctx context.Context, opts ...QueryOption) (PaginatedList[meta.WithMeta[block.Block]], error)
	GetByID(ctx context.Context, id int64) (meta.WithMeta[block.Block], error)
	Exist(
		ctx context.Context,
		IDs mapset.Set[int64],
		opts ...QueryOption,
	) (mapset.Set[int64], error) // returns new Set with IDs that exist in the DB
	FindCircularDependencies(
		ctx context.Context,
		scopeID int64,
		sourceID int64,
		targetIDs mapset.Set[int64],
	) (mapset.Set[int64], error)
	Create(ctx context.Context, scopeID int64, b block.Block) (meta.WithMeta[block.Block], error)
	Update(ctx context.Context, scopeID int64, b block.Block, fields ...BlockField) error
	BulkUpdate(ctx context.Context, blocks []block.Block, fields ...BlockField) error
	GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error)
	Delete(ctx context.Context, id int64) error
}

func WithScopeID(id int64) QueryOption {
	return func(qs *QuerySpec) {
		qs.Filters = append(qs.Filters, Filter{
			Field: "scope_id",
			Op:    OpEq,
			Value: id,
		})
	}
}

func WithBlockTemplateID(id int64) QueryOption {
	return func(qs *QuerySpec) {
		qs.Filters = append(qs.Filters, Filter{
			Field: "block_template_id",
			Op:    OpEq,
			Value: id,
		})
	}
}

func WithBlockValues(values map[string][]string) QueryOption {
	return func(qs *QuerySpec) {
		qs.ComplexFilters.BlockValues = &blockValues{
			Values: values,
		}
	}
}
