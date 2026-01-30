package worker

import (
	"context"
	"encoding/json"

	"log/slog"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	jobs "github.com/amyasnikov/iacinator/internal/domain/job"
)

type contextKey string

const loggerContextKey contextKey = "logger"

// Wraps job execution with Job DB object. Inserts logger into context.
type JobLogMiddleware struct {
	river.MiddlewareDefaults
	withUoWTX WithJobUoW
}

func NewJobLogMiddleware(withUoWTX WithJobUoW) *JobLogMiddleware {
	return &JobLogMiddleware{
		withUoWTX: withUoWTX,
	}
}

func (m *JobLogMiddleware) Work(
	ctx context.Context,
	job *rivertype.JobRow,
	doInner func(ctx context.Context) error,
) error {
	err := m.withUoWTX(ctx, func(db JobUoW) error {
		return m.work(ctx, job, doInner, db)
	})
	if err != nil {
		slog.Error("Job failed", "error", err)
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
	dbJob, err := m.ensureJob(ctx, db, dbJobID, jobs.Workflow(job.Kind), job.EncodedArgs)
	if err != nil {
		return err
	}
	logger := &jobs.JobLogger{}
	ctx = context.WithValue(ctx, loggerContextKey, logger)
	if err := doInner(ctx); err != nil {
		return m.failJob(ctx, db, dbJob, logger, err)
	} else {
		return m.completeJob(ctx, db, dbJob, logger)
	}
}

func (m *JobLogMiddleware) ensureJob(
	ctx context.Context,
	db JobUoW,
	jobID int64,
	workflow jobs.Workflow,
	encodedArgs []byte,
) (jobs.Job, error) {
	if jobID == 0 {
		return db.JobRepo().StartNew(ctx, workflow, encodedArgs)
	}
	return db.JobRepo().GetByID(ctx, jobID)
}

func (m *JobLogMiddleware) extractJobID(job *rivertype.JobRow) int64 {
	if len(job.EncodedArgs) == 0 {
		return 0
	}
	var args struct {
		JobID int64 `json:"JobID"`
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
	return cause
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
