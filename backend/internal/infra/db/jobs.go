package db

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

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
			"j.output",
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
			outputJSON    []byte
			logsJSON      []byte
			startedByID   int64
			startedByName string
		)
		if err := rows.Scan(
			&jb.ID,
			&workflow,
			&status,
			&argsJSON,
			&outputJSON,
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
		jb.Output = normalizeJobOutput(outputJSON)
		jb.Logs = parsedLogs
		jb.StartedBy = meta.Link{ID: startedByID, Name: startedByName}
		jobs = append(jobs, jb)
	}
	return jobs, nil
}

func (r *JobRepository) GetByID(ctx context.Context, id int64) (job.Job, error) {
	row := r.db.getExec().QueryRow(
		ctx,
		`SELECT j.id, j.workflow, j.status, j.arguments, j.output, j.logs, j.river_job_id, j.started_at, j.finished_at,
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
		outputJSON    []byte
		logsJSON      []byte
		startedByID   int64
		startedByName string
	)
	if err := row.Scan(
		&jb.ID,
		&workflow,
		&status,
		&argsJSON,
		&outputJSON,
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
	jb.Output = normalizeJobOutput(outputJSON)
	jb.Logs = logs
	jb.StartedBy = meta.Link{ID: startedByID, Name: startedByName}
	return jb, nil
}

func (r *JobRepository) Update(ctx context.Context, jb job.Job, fields ...repository.JobField) error {
	assignments := make([]string, 0, len(fields))
	args := []any{jb.ID}
	for _, field := range fields {
		value, ok := jobFieldValue(jb, field)
		if !ok {
			return fmt.Errorf("unsupported job field %q", field)
		}
		assignments = append(assignments, fmt.Sprintf("%s = $%d", field, len(args)+1))
		args = append(args, value)
	}
	if len(assignments) == 0 {
		return nil
	}
	cmdTag, err := r.db.getExec().Exec(
		ctx,
		"UPDATE jobs SET "+strings.Join(assignments, ", ")+" WHERE id = $1",
		args...,
	)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func jobFieldValue(jb job.Job, field repository.JobField) (any, bool) {
	switch field {
	case repository.JobFieldStatus:
		return jb.Status, true
	case repository.JobFieldLogs:
		return jb.Logs, true
	case repository.JobFieldStartedAt:
		return jb.StartedAt, true
	case repository.JobFieldFinishedAt:
		return jb.FinishedAt, true
	case repository.JobFieldOutput:
		return normalizeJobOutput(jb.Output), true
	default:
		return nil, false
	}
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

func normalizeJobArguments(argsJSON []byte) []byte {
	if len(argsJSON) == 0 {
		return []byte("{}")
	}
	return argsJSON
}

func normalizeJobOutput(outputJSON []byte) []byte {
	if len(outputJSON) == 0 {
		return []byte("{}")
	}
	return outputJSON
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
