package joblock

import (
	"context"
	"errors"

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

type ScheduleInput struct {
	EntityID   int64
	StartedBy  meta.Link
	OwnerTeams []int64
	Args       portsjobrunner.JobArgs
}

func Schedule(
	ctx context.Context,
	locker Locker,
	jobs repository.JobRepository,
	runner portsjobrunner.JobRunner,
	input ScheduleInput,
) (job.Job, error) {
	lockedByJob, err := locker.LockForSchedule(ctx, input.EntityID)
	if err != nil {
		return job.Job{}, err
	}
	if lockedByJob != nil {
		lockingJob, err := jobs.GetByID(ctx, *lockedByJob)
		if err != nil {
			return job.Job{}, err
		}
		return job.Job{}, meta.LockedError(locker.EntityType(), input.EntityID, lockingJob.AsLink())
	}
	jb, err := runner.RunJob(ctx, input.StartedBy, input.OwnerTeams, input.Args)
	if err != nil {
		return job.Job{}, err
	}
	if err := locker.SetLockedByJobID(ctx, input.EntityID, jb.ID); err != nil {
		return job.Job{}, err
	}
	return jb, nil
}

func SetForNew(ctx context.Context, locker Locker, entityID, jobID int64) error {
	return locker.SetLockedByJobID(ctx, entityID, jobID)
}

func AssertOwned(lockedByJob meta.Link, jobID int64) error {
	if lockedByJob.IsEmpty() {
		return ErrLockNotOwned
	}
	if lockedByJob.ID != jobID {
		return ErrLockNotOwned
	}
	return nil
}

func Release(ctx context.Context, locker Locker, entityID, jobID int64) error {
	_, err := locker.ClearLockedByJobID(ctx, entityID, jobID)
	return err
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
	return meta.LockedError(entity, entityID, lockedByJob)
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
