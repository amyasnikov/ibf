package joblock

import (
	"context"
	"errors"
	"fmt"

	"github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	portsjobrunner "github.com/amyasnikov/iacinator/internal/ports/jobrunner"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

var ErrLockNotOwned = errors.New("entity lock is not owned by this job")

type Locker interface {
	LockForSchedule(ctx context.Context, entityID int64) (lockedByJobID *int64, err error)
	SetLockedByJobID(ctx context.Context, entityID, jobID int64) error
	ClearLockedByJobID(ctx context.Context, entityID, jobID int64) (bool, error)
	EntityType() meta.EntityType
}

func Schedule(
	ctx context.Context,
	locker Locker,
	jobs repository.JobRepository,
	runner portsjobrunner.JobRunner,
	entityID int64,
	starterID int64,
	args portsjobrunner.JobArgs,
) (job.Job, error) {
	lockedByJob, err := locker.LockForSchedule(ctx, entityID)
	if err != nil {
		return job.Job{}, err
	}
	if lockedByJob != nil {
		lockingJob, err := jobs.GetByID(ctx, *lockedByJob)
		if err != nil {
			return job.Job{}, err
		}
		return job.Job{}, LockedError(locker.EntityType(), entityID, lockingJob)
	}
	jb, err := runner.RunJob(ctx, starterID, args)
	if err != nil {
		return job.Job{}, err
	}
	if err := locker.SetLockedByJobID(ctx, entityID, jb.ID); err != nil {
		return job.Job{}, err
	}
	return jb, nil
}

func SetForNew(ctx context.Context, locker Locker, entityID, jobID int64) error {
	return locker.SetLockedByJobID(ctx, entityID, jobID)
}

func AssertOwned(lockedByJobID *int64, jobID int64) error {
	if lockedByJobID == nil || *lockedByJobID != jobID {
		return fmt.Errorf("%w", ErrLockNotOwned)
	}
	return nil
}

func Release(ctx context.Context, locker Locker, entityID, jobID int64) error {
	_, err := locker.ClearLockedByJobID(ctx, entityID, jobID)
	return err
}

func LockedError(entity meta.EntityType, entityID int64, lockingJob job.Job) meta.EntityLockedError {
	return meta.EntityLockedError{
		Entity:   entity,
		EntityID: entityID,
		JobID:    lockingJob.ID,
		Reason:   string(lockingJob.Workflow),
	}
}

func ConflictIfLocked(
	ctx context.Context,
	jobs repository.JobRepository,
	entity meta.EntityType,
	entityID int64,
	lockedByJob meta.Link,
) error {
	if lockedByJob.IsEmpty() {
		return nil
	}
	lockingJob, err := jobs.GetByID(ctx, lockedByJob.ID)
	if err != nil {
		return err
	}
	return LockedError(entity, entityID, lockingJob)
}

func RejectInfraTenantLocked(
	ctx context.Context,
	tenantRepo repository.InfraTenantRepository,
	jobRepo repository.JobRepository,
	tenantID int64,
) error {
	item, err := tenantRepo.GetByID(ctx, tenantID)
	if err != nil {
		return err
	}
	return ConflictIfLocked(
		ctx,
		jobRepo,
		meta.EntityTypeInfraTenant,
		tenantID,
		item.Obj.LockedByJob,
	)
}
