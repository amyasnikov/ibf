package worker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"log/slog"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	jobs "github.com/amyasnikov/iacinator/internal/domain/job"
)

type contextKey string

const keeperContextKey contextKey = "keeper"

type handledJobError struct {
	cause error
}

func (e *handledJobError) Error() string {
	return e.cause.Error()
}

func (e *handledJobError) Unwrap() error {
	return e.cause
}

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
	var jobErr *handledJobError
	if err := m.withUoWTX(ctx, func(db JobUoW) error {
		workErr := m.work(ctx, job, doInner, db)
		if errors.As(workErr, &jobErr) {
			return nil
		}
		return workErr
	}); err != nil {
		slog.Error("Job middleware failed", "river_job_id", job.ID, "error", err)
		if errors.Is(context.Cause(ctx), river.ErrJobCancelledRemotely) {
			return river.JobCancel(river.ErrJobCancelledRemotely)
		}
		return nil
	}
	if jobErr == nil {
		slog.Info("Job completed", "river_job_id", job.ID)
		return nil
	}
	if errors.Is(jobErr, river.ErrJobCancelledRemotely) {
		return river.JobCancel(jobErr)
	}
	slog.Error("Job failed", "river_job_id", job.ID, "error", jobErr)
	return nil // do not retry
}

func (m *JobKeepMiddleware) work(
	ctx context.Context,
	job *rivertype.JobRow,
	doInner func(ctx context.Context) error,
	db JobUoW,
) error {
	dbJobID := m.extractJobID(job)
	dbJob, err := m.ensureJob(ctx, db, dbJobID)
	if err != nil {
		return err
	}
	if dbJob.Status == jobs.JobStatusCancelled || errors.Is(context.Cause(ctx), river.ErrJobCancelledRemotely) {
		return &handledJobError{cause: river.ErrJobCancelledRemotely}
	}
	keeper := &jobs.JobKeeper{}
	ctx = context.WithValue(ctx, keeperContextKey, keeper)
	ctx = jobs.ContextWithJobID(ctx, dbJob.ID)
	jobErr := doInner(ctx)
	if errors.Is(context.Cause(ctx), river.ErrJobCancelledRemotely) {
		return &handledJobError{cause: river.ErrJobCancelledRemotely}
	}
	if jobErr != nil {
		if err := m.failJob(ctx, db, dbJob, keeper, jobErr); err != nil {
			return err
		}
		return &handledJobError{cause: jobErr}
	}
	return m.completeJob(ctx, db, dbJob, keeper)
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
		return job, nil
	}
	job.Start()
	if err := db.JobRepo().Update(ctx, job); err != nil {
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
	if keeper != nil {
		dbJob.Logs = append(dbJob.Logs, keeper.Logs()...)
	}
	dbJob.Fail(cause.Error())
	if err := db.JobRepo().Update(ctx, dbJob); err != nil {
		return err
	}
	return nil
}

func (m *JobKeepMiddleware) completeJob(
	ctx context.Context,
	db JobUoW,
	dbJob jobs.Job,
	keeper *jobs.JobKeeper,
) error {
	if keeper != nil {
		dbJob.Logs = append(dbJob.Logs, keeper.Logs()...)
	}
	dbJob.Complete()
	out, err := json.Marshal(keeper.Output())
	if err != nil {
		return fmt.Errorf("cannot marshal job output: %w", err)
	}
	dbJob.Output = out
	return db.JobRepo().Update(ctx, dbJob)
}
