package db

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

func lockForUpdateLockedByJobID(
	ctx context.Context,
	exec queryExecutor,
	table string,
	entityID int64,
) (*int64, error) {
	var lockedBy *int64
	err := exec.QueryRow(
		ctx,
		"SELECT locked_by_job_id FROM "+table+" WHERE id = $1 FOR UPDATE",
		entityID,
	).Scan(&lockedBy)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, err
	}
	return lockedBy, nil
}

func setLockedByJobID(
	ctx context.Context,
	exec queryExecutor,
	table string,
	entityID int64,
	jobID int64,
) error {
	cmdTag, err := exec.Exec(
		ctx,
		"UPDATE "+table+" SET locked_by_job_id = $2 WHERE id = $1",
		entityID,
		jobID,
	)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func clearLockedByJobIDIfMatches(
	ctx context.Context,
	exec queryExecutor,
	table string,
	entityID int64,
	jobID int64,
) error {
	_, err := exec.Exec(
		ctx,
		"UPDATE "+table+" SET locked_by_job_id = NULL WHERE id = $1 AND locked_by_job_id = $2",
		entityID,
		jobID,
	)
	return err
}

func (r *DataSourceRepository) LockForUpdateAndGetLockedByJobID(
	ctx context.Context,
	entityID int64,
) (*int64, error) {
	return lockForUpdateLockedByJobID(ctx, r.db.getExec(), "data_sources", entityID)
}

func (r *DataSourceRepository) SetLockedByJobID(ctx context.Context, entityID, jobID int64) error {
	return setLockedByJobID(ctx, r.db.getExec(), "data_sources", entityID, jobID)
}

func (r *DataSourceRepository) ClearLockedByJobIDIfMatches(
	ctx context.Context,
	entityID int64,
	jobID int64,
) error {
	return clearLockedByJobIDIfMatches(ctx, r.db.getExec(), "data_sources", entityID, jobID)
}

func (r *ProviderTypeRepository) LockForUpdateAndGetLockedByJobID(
	ctx context.Context,
	entityID int64,
) (*int64, error) {
	return lockForUpdateLockedByJobID(ctx, r.db.getExec(), "provider_types", entityID)
}

func (r *ProviderTypeRepository) SetLockedByJobID(ctx context.Context, entityID, jobID int64) error {
	return setLockedByJobID(ctx, r.db.getExec(), "provider_types", entityID, jobID)
}

func (r *ProviderTypeRepository) ClearLockedByJobIDIfMatches(
	ctx context.Context,
	entityID int64,
	jobID int64,
) error {
	return clearLockedByJobIDIfMatches(ctx, r.db.getExec(), "provider_types", entityID, jobID)
}

func (r *InfraTenantRepository) LockForUpdateAndGetLockedByJobID(
	ctx context.Context,
	entityID int64,
) (*int64, error) {
	return lockForUpdateLockedByJobID(ctx, r.db.getExec(), "infra_tenants", entityID)
}

func (r *InfraTenantRepository) SetLockedByJobID(ctx context.Context, entityID, jobID int64) error {
	return setLockedByJobID(ctx, r.db.getExec(), "infra_tenants", entityID, jobID)
}

func (r *InfraTenantRepository) ClearLockedByJobIDIfMatches(
	ctx context.Context,
	entityID int64,
	jobID int64,
) error {
	return clearLockedByJobIDIfMatches(ctx, r.db.getExec(), "infra_tenants", entityID, jobID)
}
