package worker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"log/slog"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	jobs "github.com/amyasnikov/ibf/internal/domain/job"
	"github.com/amyasnikov/ibf/internal/ports/repository"
	servicejobs "github.com/amyasnikov/ibf/internal/service/jobs"
)

type contextKey string

const keeperContextKey contextKey = "keeper"

// Wraps job execution with Job DB object. Inserts job keeper into context.
type JobKeepMiddleware struct {
	river.MiddlewareDefaults
	withUoWTX withJobUoW
}

func NewJobLogMiddleware(withUoWTX withJobUoW) *JobKeepMiddleware {
	return &JobKeepMiddleware{
		withUoWTX: withUoWTX,
	}
}

func (m *JobKeepMiddleware) Work(
	ctx context.Context,
	job *rivertype.JobRow,
	doInner func(ctx context.Context) error,
) error {
	slog.Info("Job started", "river_job_id", job.ID, "kind", job.Kind, "args", string(job.EncodedArgs))
	err := m.work(ctx, job, doInner)
	if err == nil {
		slog.Info("Job completed", "river_job_id", job.ID)
		return nil
	}
	if errors.Is(err, river.ErrJobCancelledRemotely) {
		return river.JobCancel(err)
	}
	slog.Error("Job failed", "river_job_id", job.ID, "error", err)
	return nil // do not retry
}

func (m *JobKeepMiddleware) work(
	ctx context.Context,
	job *rivertype.JobRow,
	doInner func(ctx context.Context) error,
) error {
	jobID := m.extractJobID(job)
	dbJob, err := m.startJob(ctx, jobID)
	keeper := &jobs.JobKeeper{}
	if jobs.Workflow(job.Kind).HoldsInfraWorkLock() && jobID != 0 {
		if err == nil {
			workCtx := context.WithValue(ctx, keeperContextKey, keeper)
			err = doInner(jobs.ContextWithJobID(workCtx, dbJob.ID))
		}
		return m.finishInfraWork(ctx, jobID, keeper, err)
	}
	if err != nil {
		return err
	}
	ctx = context.WithValue(ctx, keeperContextKey, keeper)
	ctx = jobs.ContextWithJobID(ctx, dbJob.ID)
	return m.finishJob(ctx, dbJob.ID, keeper, doInner(ctx))
}

func (m *JobKeepMiddleware) finishInfraWork(
	ctx context.Context,
	jobID int64,
	keeper *jobs.JobKeeper,
	jobErr error,
) error {
	cancelled := errors.Is(context.Cause(ctx), river.ErrJobCancelledRemotely) ||
		errors.Is(jobErr, river.ErrJobCancelledRemotely)
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	err := m.withUoWTX(cleanupCtx, func(db JobUoW) error {
		jb, err := db.JobRepo().GetByID(cleanupCtx, jobID)
		if err != nil {
			return err
		}
		cancelled = cancelled || jb.Status == jobs.JobStatusCancelled
		if !jb.Terminated() {
			switch {
			case cancelled:
				jb.Logs = append(jb.Logs, keeper.Logs()...)
				jb.Cancel()
				err = m.persistFinishedJob(cleanupCtx, db, jb, keeper)
			case jobErr != nil:
				err = m.failJob(cleanupCtx, db, jb, keeper, jobErr)
			default:
				err = m.completeJob(cleanupCtx, db, jb, keeper)
			}
			if err != nil {
				return err
			}
		}
		return servicejobs.ReleaseInfraWorkLock(cleanupCtx, db, jb)
	})
	if err != nil {
		return err
	}
	if cancelled {
		return river.ErrJobCancelledRemotely
	}
	return jobErr
}

func (m *JobKeepMiddleware) startJob(ctx context.Context, jobID int64) (dbJob jobs.Job, err error) {
	err = m.withUoWTX(ctx, func(db JobUoW) error {
		dbJob, err = m.ensureJob(ctx, db, jobID)
		return err
	})
	return dbJob, err
}

func (m *JobKeepMiddleware) finishJob(
	ctx context.Context,
	jobID int64,
	keeper *jobs.JobKeeper,
	jobErr error,
) error {
	if errors.Is(context.Cause(ctx), river.ErrJobCancelledRemotely) {
		return river.ErrJobCancelledRemotely
	}
	if err := m.withUoWTX(ctx, func(db JobUoW) error {
		dbJob, err := db.JobRepo().GetByID(ctx, jobID)
		if err != nil {
			return err
		}
		if dbJob.Status == jobs.JobStatusCancelled {
			return river.ErrJobCancelledRemotely
		}
		if jobErr != nil {
			return m.failJob(ctx, db, dbJob, keeper, jobErr)
		}
		return m.completeJob(ctx, db, dbJob, keeper)
	}); err != nil {
		return err
	}
	return jobErr
}

func (m *JobKeepMiddleware) ensureJob(ctx context.Context, db JobUoW, jobID int64) (jobs.Job, error) {
	if jobID == 0 {
		return jobs.Job{}, fmt.Errorf("river job is missing application job_id")
	}
	job, err := db.JobRepo().GetByID(ctx, jobID)
	if err != nil {
		return jobs.Job{}, err
	}
	if job.Status == jobs.JobStatusCancelled {
		return jobs.Job{}, river.ErrJobCancelledRemotely
	}
	job.Start()
	if err := db.JobRepo().Update(ctx, job, repository.JobFieldStatus, repository.JobFieldStartedAt); err != nil {
		return jobs.Job{}, err
	}
	return job, nil
}

func (m *JobKeepMiddleware) extractJobID(job *rivertype.JobRow) int64 {
	if len(job.EncodedArgs) == 0 {
		return 0
	}
	var args struct {
		JobID int64 `json:"job_id"`
	}
	if err := json.Unmarshal(job.EncodedArgs, &args); err != nil {
		return 0
	}
	return args.JobID
}

func (m *JobKeepMiddleware) failJob(
	ctx context.Context,
	db JobUoW,
	dbJob jobs.Job,
	keeper *jobs.JobKeeper,
	cause error,
) error {
	dbJob.Logs = append(dbJob.Logs, keeper.Logs()...)
	dbJob.Fail(cause.Error())
	return m.persistFinishedJob(ctx, db, dbJob, keeper)
}

func (m *JobKeepMiddleware) completeJob(
	ctx context.Context,
	db JobUoW,
	dbJob jobs.Job,
	keeper *jobs.JobKeeper,
) error {
	dbJob.Logs = append(dbJob.Logs, keeper.Logs()...)
	if keeper.PartiallyCompleted() {
		dbJob.CompletePartially()
	} else {
		dbJob.Complete()
	}
	return m.persistFinishedJob(ctx, db, dbJob, keeper)
}

func (m *JobKeepMiddleware) persistFinishedJob(
	ctx context.Context,
	db JobUoW,
	dbJob jobs.Job,
	keeper *jobs.JobKeeper,
) error {
	out, err := json.Marshal(keeper.Output())
	if err != nil {
		return fmt.Errorf("cannot marshal job output: %w", err)
	}
	dbJob.Output = out
	return db.JobRepo().Update(
		ctx,
		dbJob,
		repository.JobFieldStatus,
		repository.JobFieldLogs,
		repository.JobFieldFinishedAt,
		repository.JobFieldOutput,
	)
}
