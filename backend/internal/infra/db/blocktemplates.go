package db

import (
	"context"

	mapset "github.com/deckarep/golang-set/v2"
)

type BlockTemplateRepository struct {
	db *connProxy
}

func (r *BlockTemplateRepository) Exist(
	ctx context.Context,
	ids mapset.Set[int64],
) (mapset.Set[int64], error) {
	return existingIDs(ctx, r.db, "SELECT id FROM block_templates WHERE id = ANY($1::bigint[])", ids)
}
