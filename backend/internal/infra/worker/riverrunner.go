package worker

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"

	"github.com/amyasnikov/ibf/internal/domain/job"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	portsjobrunner "github.com/amyasnikov/ibf/internal/ports/jobrunner"
)

type RiverRunner struct {
	client     *river.Client[pgx.Tx]
	txProvider transactionProvider
}

type transactionProvider interface {
	CurrentTx() (pgx.Tx, error)
}

func NewRiverClient(pool *pgxpool.Pool, workers *river.Workers) (*river.Client[pgx.Tx], error) {
	return river.NewClient(riverpgxv5.New(pool), &river.Config{
		Workers: workers,
	})
}

func NewRiverRunner(client *river.Client[pgx.Tx], txProvider transactionProvider) *RiverRunner {
	return &RiverRunner{
		client:     client,
		txProvider: txProvider,
	}
}

func (r *RiverRunner) RunJob(
	ctx context.Context,
	startedBy meta.Link,
	ownerTeams []int64,
	args portsjobrunner.JobArgs,
) (job.Job, error) {
	tx, err := r.txProvider.CurrentTx()
	if err != nil {
		return job.Job{}, err
	}
	applicationArgs, err := json.Marshal(args)
	if err != nil {
		return job.Job{}, err
	}
	insertResult, err := r.client.InsertTx(ctx, tx, args, nil)
	if err != nil {
		return job.Job{}, err
	}
	row := tx.QueryRow(
		ctx,
		`INSERT INTO jobs (workflow, status, river_job_id, arguments, started_by, owner_teams)
		 VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		args.Kind(),
		job.JobStatusPending,
		insertResult.Job.ID,
		applicationArgs,
		startedBy.Name,
		ownerTeams,
	)
	var id int64
	if err := row.Scan(&id); err != nil {
		return job.Job{}, err
	}
	args.SetJobID(id)
	riverArgs, err := json.Marshal(args)
	if err != nil {
		return job.Job{}, err
	}
	if _, err := tx.Exec(
		ctx,
		"UPDATE river_job SET args = $2 WHERE id = $1",
		insertResult.Job.ID,
		riverArgs,
	); err != nil {
		return job.Job{}, err
	}
	return job.Job{
		ID:         id,
		RiverJobID: insertResult.Job.ID,
		Workflow:   job.Workflow(args.Kind()),
		Status:     job.JobStatusPending,
		Arguments:  applicationArgs,
		StartedBy:  startedBy,
		OwnerTeams: ownerTeams,
	}, nil
}

func (r *RiverRunner) CancelJob(ctx context.Context, jobID int64) (bool, error) {
	tx, err := r.txProvider.CurrentTx()
	if err != nil {
		return false, err
	}
	var riverJobID int64
	var status job.JobStatus
	if err := tx.QueryRow(
		ctx,
		"SELECT river_job_id, status FROM jobs WHERE id = $1 FOR UPDATE",
		jobID,
	).Scan(&riverJobID, &status); err != nil {
		return false, err
	}
	if status != job.JobStatusPending && status != job.JobStatusRunning {
		return false, meta.NewConflictError("job is no longer pending or running")
	}
	riverJob, err := r.client.JobCancelTx(ctx, tx, riverJobID)
	// River removes finalized jobs after a retention period; such a job has no worker left to wait for.
	if err != nil && !errors.Is(err, river.ErrNotFound) {
		return false, err
	}
	if err == nil && riverJob.State == rivertype.JobStateRunning {
		return true, nil
	}
	_, err = tx.Exec(
		ctx,
		"UPDATE jobs SET status = $2, finished_at = NOW() WHERE id = $1",
		jobID,
		job.JobStatusCancelled,
	)
	return false, err
}
