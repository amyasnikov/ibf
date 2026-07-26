package repository

import "context"

// EntityJobLocker serializes long-running work per entity via locked_by_job_id.
type EntityJobLocker interface {
	LockForUpdateAndGetLockedByJobID(ctx context.Context, entityID int64) (*int64, error)
	SetLockedByJobID(ctx context.Context, entityID, jobID int64) error
	ClearLockedByJobIDIfMatches(ctx context.Context, entityID, jobID int64) error
}
