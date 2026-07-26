package worker

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"

	"github.com/amyasnikov/iacinator/internal/domain/job"
	portsjobrunner "github.com/amyasnikov/iacinator/internal/ports/jobrunner"
)

func (r *RiverRunner) ScheduleInTx(
	ctx context.Context,
	tx pgx.Tx,
	startedByUserID int64,
	args portsjobrunner.JobArgs,
) (job.Job, error) {
	marshalledArgs, err := json.Marshal(args)
	if err != nil {
		return job.Job{}, err
	}
	row := tx.QueryRow(
		ctx,
		`INSERT INTO jobs (workflow, status, arguments, started_by_user_id)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id`,
		args.Kind(),
		job.JobStatusPending,
		marshalledArgs,
		startedByUserID,
	)
	var id int64
	if err := row.Scan(&id); err != nil {
		return job.Job{}, err
	}
	args.SetJobID(id)
	marshalledArgs, err = json.Marshal(args)
	if err != nil {
		return job.Job{}, err
	}
	if _, err := tx.Exec(
		ctx,
		`UPDATE jobs SET arguments = $2 WHERE id = $1`,
		id,
		marshalledArgs,
	); err != nil {
		return job.Job{}, err
	}
	if _, err := r.client.InsertTx(ctx, tx, args, nil); err != nil {
		return job.Job{}, err
	}
	return job.Job{
		ID:              id,
		Workflow:        job.Workflow(args.Kind()),
		Status:          job.JobStatusPending,
		Arguments:       marshalledArgs,
		StartedByUserID: startedByUserID,
	}, nil
}
