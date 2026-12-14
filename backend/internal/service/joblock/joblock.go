package joblock

import (
	"context"
	"errors"

	"github.com/amyasnikov/ibf/internal/domain/job"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	portsjobrunner "github.com/amyasnikov/ibf/internal/ports/jobrunner"
	"github.com/amyasnikov/ibf/internal/ports/repository"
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
	if err := JobLockAvailable(ctx, locker, jobs, input.EntityID); err != nil {
		return job.Job{}, err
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

// JobLockAvailable db-locks the entity row until the transaction ends
// and raises an error if the entity is already job-locked
func JobLockAvailable(ctx context.Context, locker Locker, jobs repository.JobRepository, entityID int64) error {
	lockedByJob, err := locker.LockForSchedule(ctx, entityID)
	if err != nil || lockedByJob == nil {
		return err
	}
	lockingJob, err := jobs.GetByID(ctx, *lockedByJob)
	if err != nil {
		return err
	}
	return meta.LockedError(locker.EntityType(), entityID, lockingJob.AsLink())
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

func RejectInfraScopeLocked(
	ctx context.Context,
	scopeRepo repository.InfraScopeRepository,
	jobRepo repository.JobRepository,
	scopeID int64,
) error {
	item, err := scopeRepo.GetByID(ctx, scopeID)
	if err != nil {
		return err
	}
	return ConflictIfLocked(
		ctx,
		jobRepo,
		meta.EntityTypeInfraScope,
		scopeID,
		item.Obj.LockedByJob,
	)
}
