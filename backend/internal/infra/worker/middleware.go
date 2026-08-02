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

const loggerContextKey contextKey = "logger"

var ErrJob = errors.New("job error")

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
	var err error
	if txErr := m.withUoWTX(ctx, func(db JobUoW) error {
		e := m.work(ctx, job, doInner, db)
		if e != nil && errors.Is(e, ErrJob) {
			err = e
			return nil
		}
		return e
	}); txErr != nil {
		return txErr
	}
	if errors.Is(err, river.ErrJobCancelledRemotely) {
		return river.JobCancel(err)
	}
	if err != nil {
		slog.Error("Job failed", "river_job_id", job.ID, "error", err)
	} else {
		slog.Info("Job completed", "river_job_id", job.ID)
	}
	return nil // do not retry
}

func (m *JobLogMiddleware) work(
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
	logger := &jobs.JobLogger{}
	ctx = context.WithValue(ctx, loggerContextKey, logger)
	ctx = jobs.ContextWithJobID(ctx, dbJob.ID)
	if errors.Is(context.Cause(ctx), river.ErrJobCancelledRemotely) {
		return m.cancelJob(ctx, db, dbJob, logger)
	}
	if jobErr := doInner(ctx); jobErr != nil {
		if errors.Is(context.Cause(ctx), river.ErrJobCancelledRemotely) {
			return m.cancelJob(ctx, db, dbJob, logger)
		}
		if err := m.failJob(ctx, db, dbJob, logger, jobErr); err != nil {
			return err
		}
		return fmt.Errorf("%w: %w", ErrJob, jobErr)
	}
	if errors.Is(context.Cause(ctx), river.ErrJobCancelledRemotely) {
		return m.cancelJob(ctx, db, dbJob, logger)
	}
	return m.completeJob(ctx, db, dbJob, logger)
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
		return jobs.Job{}, river.JobCancel(river.ErrJobCancelledRemotely)
	}
	job.Start()
	if err := db.JobRepo().Update(ctx, job); err != nil {
		return jobs.Job{}, err
	}
	return job, nil
}

func (m *JobLogMiddleware) cancelJob(
	ctx context.Context,
	db JobUoW,
	dbJob jobs.Job,
	logger *jobs.JobLogger,
) error {
	if logger != nil {
		dbJob.Logs = append(dbJob.Logs, logger.Logs()...)
	}
	dbJob.Cancel()
	if err := db.JobRepo().Update(ctx, dbJob); err != nil {
		return err
	}
	return fmt.Errorf("%w: %w", ErrJob, river.ErrJobCancelledRemotely)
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
	if err := db.JobRepo().Update(ctx, dbJob); err != nil {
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
	return db.JobRepo().Update(ctx, dbJob)
}
