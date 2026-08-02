package db

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/sm"

	"github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type JobRepository struct {
	db *connProxy
}

func (r *JobRepository) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[job.Job], error) {
	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(
		sm.Columns(
			"j.id",
			"j.workflow",
			"j.status",
			"j.arguments",
			"j.logs",
			"j.river_job_id",
			"j.started_at",
			"j.finished_at",
			"j.started_by_user_id",
			"u.username",
		),
		sm.From("jobs AS j"),
		sm.InnerJoin("users AS u").On(psql.Quote("j", "started_by_user_id").EQ(psql.Quote("u", "id"))),
	)
	applyFiltersAndSearch(q, spec, "j")
	applyOrder(q, spec.OrderBy, "-created_at", "j")
	applyPagination(q, spec.Page, spec.PageSize)
	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return repository.PaginatedList[job.Job]{}, err
	}
	items, err := r.scanJobs(ctx, query, args...)
	if err != nil {
		return repository.PaginatedList[job.Job]{}, err
	}
	return repository.PaginatedList[job.Job]{
		Page:     spec.Page,
		PageSize: spec.PageSize,
		Items:    items,
	}, nil
}

func (r *JobRepository) scanJobs(ctx context.Context, sql string, args ...any) ([]job.Job, error) {
	rows, err := r.db.getExec().Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	jobs := []job.Job{}
	for rows.Next() {
		var (
			jb            job.Job
			workflow      string
			status        string
			argsJSON      []byte
			logsJSON      []byte
			startedByID   int64
			startedByName string
		)
		if err := rows.Scan(
			&jb.ID,
			&workflow,
			&status,
			&argsJSON,
			&logsJSON,
			&jb.RiverJobID,
			&jb.StartedAt,
			&jb.FinishedAt,
			&startedByID,
			&startedByName,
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
		jb.StartedBy = meta.Link{ID: startedByID, Name: startedByName}
		jobs = append(jobs, jb)
	}
	return jobs, nil
}

func (r *JobRepository) GetByID(ctx context.Context, id int64) (job.Job, error) {
	row := r.db.getExec().QueryRow(
		ctx,
		`SELECT j.id, j.workflow, j.status, j.arguments, j.logs, j.river_job_id, j.started_at, j.finished_at,
		        j.started_by_user_id, u.username
		 FROM jobs j
		 INNER JOIN users u ON j.started_by_user_id = u.id
		 WHERE j.id = $1`,
		id,
	)
	var (
		jb            job.Job
		workflow      string
		status        string
		argsJSON      []byte
		logsJSON      []byte
		startedByID   int64
		startedByName string
	)
	if err := row.Scan(
		&jb.ID,
		&workflow,
		&status,
		&argsJSON,
		&logsJSON,
		&jb.RiverJobID,
		&jb.StartedAt,
		&jb.FinishedAt,
		&startedByID,
		&startedByName,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return job.Job{}, repository.ErrNotFound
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
	jb.StartedBy = meta.Link{ID: startedByID, Name: startedByName}
	return jb, nil
}

func (r *JobRepository) Cancel(ctx context.Context, id int64) (bool, error) {
	cmdTag, err := r.db.getExec().Exec(
		ctx,
		`UPDATE jobs
		 SET status = $2, finished_at = NOW()
		 WHERE id = $1 AND status IN ($3, $4)`,
		id,
		job.JobStatusCancelled,
		job.JobStatusPending,
		job.JobStatusRunning,
	)
	if err != nil {
		return false, err
	}
	return cmdTag.RowsAffected() > 0, nil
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
		return repository.ErrNotFound
	}
	return nil
}

func (r *JobRepository) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	return meta.NewDeletePreviewImpact(nil, nil), nil
}

func (r *JobRepository) Delete(ctx context.Context, id int64) error {
	cmdTag, err := r.db.getExec().Exec(ctx, "DELETE FROM jobs WHERE id = $1", id)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *JobRepository) StartNew(
	ctx context.Context,
	startedByUserID int64,
	wf job.Workflow,
	arguments []byte,
) (job.Job, error) {
	jb := job.Job{
		Workflow:  wf,
		Status:    job.JobStatusRunning,
		StartedBy: meta.Link{ID: startedByUserID},
	}
	jb.Start()
	if err := r.newJob(ctx, &jb, startedByUserID, arguments); err != nil {
		return job.Job{}, err
	}
	return jb, nil
}

func (r *JobRepository) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(
		sm.Columns(psql.F("count", psql.Raw("*"))),
		sm.From("jobs"),
	)
	applyFiltersAndSearch(q, spec, "")
	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return 0, err
	}
	row := r.db.getExec().QueryRow(ctx, query, args...)
	var count int
	if err := row.Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func (r *JobRepository) newJob(
	ctx context.Context,
	jb *job.Job,
	startedByUserID int64,
	arguments []byte,
) error {
	arguments = normalizeJobArguments(arguments)

	jb.Arguments = arguments
	row := r.db.getExec().QueryRow(
		ctx,
		`INSERT INTO jobs (workflow, status, arguments, started_at, finished_at, started_by_user_id)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id`,
		jb.Workflow,
		jb.Status,
		arguments,
		jb.StartedAt,
		jb.FinishedAt,
		startedByUserID,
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
