package db

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/amyasnikov/iacinator/internal/domain/job"
)

type JobRepository struct {
	db *connProxy
}

func (r *JobRepository) GetAllPage(ctx context.Context, page, pageSize int) ([]job.Job, error) {
	return r.getList(
		ctx,
		`SELECT
			id,
			workflow,
			status,
			arguments,
			logs,
			started_at,
			finished_at
		FROM jobs
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2`,
		pageSize,
		getPageOffset(page, pageSize),
	)
}

func (r *JobRepository) getList(ctx context.Context, sql string, args ...any) ([]job.Job, error) {
	rows, err := r.db.getExec().Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	jobs := []job.Job{}
	for rows.Next() {
		var (
			jb       job.Job
			workflow string
			status   string
			argsJSON []byte
			logsJSON []byte
		)
		if err := rows.Scan(
			&jb.ID,
			&workflow,
			&status,
			&argsJSON,
			&logsJSON,
			&jb.StartedAt,
			&jb.FinishedAt,
		); err != nil {
			return nil, err
		}
		jb.Workflow = job.Workflow(workflow)
		jb.Status = job.JobStatus(status)
		parsedLogs, err := parseJobLogs(logsJSON)
		if err != nil {
			return nil, err
		}
		jb.Arguments = normalizeJobArguments(argsJSON)
		jb.Logs = parsedLogs
		jobs = append(jobs, jb)
	}
	return jobs, nil
}

func (r *JobRepository) GetByID(ctx context.Context, id int64) (job.Job, error) {
	row := r.db.getExec().QueryRow(
		ctx,
		"SELECT id, workflow, status, arguments, logs, started_at, finished_at FROM jobs WHERE id = $1",
		id,
	)
	var (
		jb       job.Job
		workflow string
		status   string
		argsJSON []byte
		logsJSON []byte
	)
	if err := row.Scan(
		&jb.ID,
		&workflow,
		&status,
		&argsJSON,
		&logsJSON,
		&jb.StartedAt,
		&jb.FinishedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return job.Job{}, ErrNotFound
		}
		return job.Job{}, err
	}
	jb.Workflow = job.Workflow(workflow)
	jb.Status = job.JobStatus(status)
	logs, err := parseJobLogs(logsJSON)
	if err != nil {
		return job.Job{}, err
	}
	jb.Arguments = normalizeJobArguments(argsJSON)
	jb.Logs = logs
	return jb, nil
}

func (r *JobRepository) Update(ctx context.Context, jb job.Job) error {
	cmdTag, err := r.db.getExec().Exec(
		ctx,
		`UPDATE jobs
		SET workflow = $2,
			status = $3,
			arguments = $4,
			logs = COALESCE($5, logs),
			started_at = COALESCE($6, started_at),
			finished_at = COALESCE($7, finished_at)
		WHERE id = $1`,
		jb.ID,
		jb.Workflow,
		jb.Status,
		jb.Arguments,
		jb.Logs,
		jb.StartedAt,
		jb.FinishedAt,
	)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *JobRepository) Delete(ctx context.Context, id int64) error {
	cmdTag, err := r.db.getExec().Exec(ctx, "DELETE FROM jobs WHERE id = $1", id)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *JobRepository) StartNew(
	ctx context.Context,
	wf job.Workflow,
	arguments []byte,
) (job.Job, error) {
	jb := job.Job{
		Workflow: wf,
		Status:   job.JobStatusRunning,
	}
	jb.Start()
	if err := r.newJob(ctx, &jb, arguments); err != nil {
		return job.Job{}, err
	}
	return jb, nil
}

func (r *JobRepository) Count(ctx context.Context) (int, error) {
	row := r.db.getExec().QueryRow(ctx, "SELECT COUNT(*) FROM jobs")
	var count int
	err := row.Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *JobRepository) newJob(ctx context.Context, jb *job.Job, arguments []byte) error {
	arguments = normalizeJobArguments(arguments)

	jb.Arguments = arguments
	row := r.db.getExec().QueryRow(
		ctx,
		`INSERT INTO jobs (workflow, status, arguments, started_at, finished_at)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id`,
		jb.Workflow,
		jb.Status,
		arguments,
		jb.StartedAt,
		jb.FinishedAt,
	)
	if err := row.Scan(&jb.ID); err != nil {
		return err
	}
	return nil
}

func normalizeJobArguments(argsJSON []byte) []byte {
	if len(argsJSON) == 0 {
		return []byte("{}")
	}
	return argsJSON
}

func parseJobLogs(logsJSON []byte) ([]job.LogMessage, error) {
	if len(logsJSON) == 0 {
		return []job.LogMessage{}, nil
	}
	var logs []job.LogMessage
	if err := json.Unmarshal(logsJSON, &logs); err != nil {
		return nil, err
	}
	if logs == nil {
		logs = []job.LogMessage{}
	}
	return logs, nil
}
