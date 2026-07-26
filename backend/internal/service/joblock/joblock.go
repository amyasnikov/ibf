package joblock

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	domainjob "github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	portsjobrunner "github.com/amyasnikov/iacinator/internal/ports/jobrunner"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

func LockedByJobIDPtr(link meta.Link) *int64 {
	if link.ID == 0 {
		return nil
	}
	id := link.ID
	return &id
}

type TxJobScheduler interface {
	ScheduleInTx(
		ctx context.Context,
		tx pgx.Tx,
		startedByUserID int64,
		args portsjobrunner.JobArgs,
	) (domainjob.Job, error)
}

func AcquireForSchedule(
	ctx context.Context,
	tx pgx.Tx,
	entityType meta.EntityType,
	entityID int64,
	startedByUserID int64,
	locker repository.EntityJobLocker,
	jobRepo repository.JobRepository,
	scheduler TxJobScheduler,
	args portsjobrunner.JobArgs,
) (domainjob.Job, error) {
	lockedBy, err := locker.LockForUpdateAndGetLockedByJobID(ctx, entityID)
	if err != nil {
		return domainjob.Job{}, err
	}
	if lockedBy != nil {
		lockingJob, err := jobRepo.GetByID(ctx, *lockedBy)
		if err != nil {
			return domainjob.Job{}, err
		}
		return domainjob.Job{}, LockedError(entityType, entityID, lockingJob)
	}
	jb, err := scheduler.ScheduleInTx(ctx, tx, startedByUserID, args)
	if err != nil {
		return domainjob.Job{}, err
	}
	if err := locker.SetLockedByJobID(ctx, entityID, jb.ID); err != nil {
		return domainjob.Job{}, err
	}
	return jb, nil
}

func RejectIfLocked(
	ctx context.Context,
	entityType meta.EntityType,
	entityID int64,
	lockedByJobID *int64,
	jobRepo repository.JobRepository,
) error {
	if lockedByJobID == nil {
		return nil
	}
	lockingJob, err := jobRepo.GetByID(ctx, *lockedByJobID)
	if err != nil {
		return err
	}
	return LockedError(entityType, entityID, lockingJob)
}

func AssertOwned(lockedByJobID *int64, jobID int64) error {
	if lockedByJobID == nil || *lockedByJobID != jobID {
		return errors.New("entity is not locked by this job")
	}
	return nil
}

func Release(
	ctx context.Context,
	locker repository.EntityJobLocker,
	entityID int64,
	jobID int64,
) error {
	return locker.ClearLockedByJobIDIfMatches(ctx, entityID, jobID)
}

func PgxTxFromUoW(uow any) (pgx.Tx, error) {
	src, ok := uow.(interface {
		PgxTx() (pgx.Tx, error)
	})
	if !ok {
		return nil, errors.New("unit of work does not provide a database transaction")
	}
	return src.PgxTx()
}

func LockedError(
	entityType meta.EntityType,
	entityID int64,
	lockingJob domainjob.Job,
) meta.EntityLockedError {
	return meta.EntityLockedError{
		Entity:   entityType,
		EntityID: entityID,
		JobID:    lockingJob.ID,
		Reason:   string(lockingJob.Workflow),
	}
}
