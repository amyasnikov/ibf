package db

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type InfraDataSourceRepository struct {
	db *connProxy
}

func (r *InfraDataSourceRepository) ApplyRefCountDelta(
	ctx context.Context,
	infraID int64,
	oldRefs, newRefs []int64,
) error {
	for _, dataSourceID := range oldRefs {
		if err := r.decrementRefCount(ctx, infraID, dataSourceID); err != nil {
			return err
		}
	}
	for _, dataSourceID := range newRefs {
		if err := r.incrementRefCount(ctx, infraID, dataSourceID); err != nil {
			return err
		}
	}
	return nil
}

func (r *InfraDataSourceRepository) incrementRefCount(
	ctx context.Context,
	infraID, dataSourceID int64,
) error {
	_, err := r.db.getExec().Exec(ctx,
		`INSERT INTO infra_data_sources (infra_id, data_source_id, ref_count)
		 VALUES ($1, $2, 1)
		 ON CONFLICT (infra_id, data_source_id)
		 DO UPDATE SET ref_count = infra_data_sources.ref_count + 1`,
		infraID, dataSourceID,
	)
	return err
}

func (r *InfraDataSourceRepository) decrementRefCount(
	ctx context.Context,
	infraID, dataSourceID int64,
) error {
	var refCount int
	err := r.db.getExec().QueryRow(ctx,
		`SELECT ref_count FROM infra_data_sources
		 WHERE infra_id = $1 AND data_source_id = $2`,
		infraID, dataSourceID,
	).Scan(&refCount)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf(
				"infra data source ref_count decrement failed for infra %d data source %d: %w",
				infraID, dataSourceID, repository.ErrNotFound,
			)
		}
		return err
	}
	if refCount <= 0 {
		return fmt.Errorf(
			"infra data source ref_count decrement failed for infra %d data source %d: invalid ref_count %d",
			infraID, dataSourceID, refCount,
		)
	}
	if refCount == 1 {
		_, err = r.db.getExec().Exec(ctx,
			`DELETE FROM infra_data_sources
			 WHERE infra_id = $1 AND data_source_id = $2`,
			infraID, dataSourceID,
		)
		return err
	}
	_, err = r.db.getExec().Exec(ctx,
		`UPDATE infra_data_sources
		 SET ref_count = ref_count - 1
		 WHERE infra_id = $1 AND data_source_id = $2`,
		infraID, dataSourceID,
	)
	return err
}
