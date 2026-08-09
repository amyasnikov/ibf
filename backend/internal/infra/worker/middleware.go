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
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type contextKey string

const loggerContextKey contextKey = "logger"

type handledJobError struct {
	cause error
}

func (e *handledJobError) Error() string {
	return e.cause.Error()
}

func (e *handledJobError) Unwrap() error {
	return e.cause
}

// Wraps job execution with Job DB object. Inserts logger into context.
type JobLogMiddleware struct {
	river.MiddlewareDefaults
	withUoWTX withJobUoW
}

func NewJobLogMiddleware(withUoWTX withJobUoW) *JobLogMiddleware {
	return &JobLogMiddleware{
		withUoWTX: withUoWTX,
	}
}

func (m *JobLogMiddleware) Work(
	ctx context.Context,
	job *rivertype.JobRow,
	doInner func(ctx context.Context) error,
) error {
	slog.Info("Job started", "river_job_id", job.ID, "kind", job.Kind, "args", string(job.EncodedArgs))
	dbJobID := m.extractJobID(job)
	var dbJob jobs.Job
	if err := m.withUoWTX(ctx, func(db JobUoW) error {
		var err error
		dbJob, err = m.ensureJob(ctx, db, dbJobID)
		return err
	}); err != nil {
		slog.Error("Job middleware failed", "river_job_id", job.ID, "error", err)
		if errors.Is(context.Cause(ctx), river.ErrJobCancelledRemotely) {
			return river.JobCancel(river.ErrJobCancelledRemotely)
		}
		return nil
	}
	if dbJob.Status == jobs.JobStatusCancelled || errors.Is(context.Cause(ctx), river.ErrJobCancelledRemotely) {
		return river.JobCancel(river.ErrJobCancelledRemotely)
	}

	logger := &jobs.JobLogger{}
	ctx = context.WithValue(ctx, loggerContextKey, logger)
	ctx = jobs.ContextWithJobID(ctx, dbJob.ID)
	workErr := doInner(ctx)
	if errors.Is(context.Cause(ctx), river.ErrJobCancelledRemotely) {
		return river.JobCancel(river.ErrJobCancelledRemotely)
	}

	var jobErr *handledJobError
	if err := m.withUoWTX(ctx, func(db JobUoW) error {
		currentJob, err := db.JobRepo().GetByID(ctx, dbJob.ID)
		if err != nil {
			return err
		}
		if currentJob.Status == jobs.JobStatusCancelled {
			jobErr = &handledJobError{cause: river.ErrJobCancelledRemotely}
			return nil
		}
		if workErr != nil {
			if err := m.failJob(ctx, db, currentJob, logger, workErr); err != nil {
				return err
			}
			jobErr = &handledJobError{cause: workErr}
			return nil
		}
		return m.completeJob(ctx, db, currentJob, logger)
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

func (m *JobLogMiddleware) ensureJob(ctx context.Context, db JobUoW, jobID int64) (jobs.Job, error) {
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
	if err := db.JobRepo().Update(ctx, job, repository.JobFieldStatus, repository.JobFieldStartedAt); err != nil {
		return jobs.Job{}, err
	}
	return job, nil
}

func (m *JobLogMiddleware) extractJobID(job *rivertype.JobRow) int64 {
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

func (m *JobLogMiddleware) failJob(
	ctx context.Context,
	db JobUoW,
	dbJob jobs.Job,
	logger *jobs.JobLogger,
	cause error,
) error {
	if logger != nil {
		dbJob.Logs = append(dbJob.Logs, logger.Logs()...)
	}
	dbJob.Fail(cause.Error())
	if err := db.JobRepo().Update(
		ctx,
		dbJob,
		repository.JobFieldStatus,
		repository.JobFieldLogs,
		repository.JobFieldFinishedAt,
	); err != nil {
		return err
	}
	return nil
}

func (m *JobLogMiddleware) completeJob(
	ctx context.Context,
	db JobUoW,
	dbJob jobs.Job,
	logger *jobs.JobLogger,
) error {
	if logger != nil {
		dbJob.Logs = append(dbJob.Logs, logger.Logs()...)
	}
	dbJob.Complete()
	return db.JobRepo().Update(
		ctx,
		dbJob,
		repository.JobFieldStatus,
		repository.JobFieldLogs,
		repository.JobFieldFinishedAt,
	)
}
