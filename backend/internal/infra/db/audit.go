package db

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/sm"

	"github.com/amyasnikov/infrabuf/internal/domain/audit"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
)

type AuditRepository struct {
	db *connProxy
}

const auditBriefColumns = `a.id, a.created_at, a.actor_id, a.actor_name,
	a.object_type, a.object_id, a.object_name,
	a.context_type, a.context_id, a.context_name,
	a.action, a.job_name, a.job_id`

func (r *AuditRepository) Create(ctx context.Context, entry audit.Entry) error {
	details, err := auditDetails(entry)
	if err != nil {
		return err
	}
	jobWorkflow, jobID := auditJobColumns(entry.Job)
	_, err = r.db.getExec().Exec(ctx, `INSERT INTO audit_entries
		(actor_id, actor_name, object_type, object_id, object_name,
		 context_type, context_id, context_name, action, job_name, job_id,
		 details, owner_teams)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8,
		 $9, $10, $11, $12, $13)`,
		entry.Actor.ID, entry.Actor.Name, entry.Object.EntityType, entry.Object.ID, entry.Object.Name,
		entry.Context.EntityType, entry.Context.ID, entry.Context.Name, entry.Action,
		jobWorkflow, jobID, details, entry.OwnerTeams,
	)
	return err
}

func (r *AuditRepository) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(sm.Columns(psql.F("count", psql.Raw("*"))), sm.From("audit_entries AS a"))
	applyFiltersAndSearch(q, spec, "a")
	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return 0, err
	}
	var count int
	err = r.db.getExec().QueryRow(ctx, query, args...).Scan(&count)
	return count, err
}

func (r *AuditRepository) GetList(
	ctx context.Context, opts ...repository.QueryOption,
) (repository.PaginatedList[audit.BriefEntry], error) {
	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(sm.Columns(psql.Raw(auditBriefColumns)), sm.From("audit_entries AS a"))
	applyFiltersAndSearch(q, spec, "a")
	applyOrder(q, spec.OrderBy, "-created_at", "a")
	applyPagination(q, spec.Page, spec.PageSize)
	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return repository.PaginatedList[audit.BriefEntry]{}, err
	}
	rows, err := r.db.getExec().Query(ctx, query, args...)
	if err != nil {
		return repository.PaginatedList[audit.BriefEntry]{}, err
	}
	defer rows.Close()
	items := []audit.BriefEntry{}
	for rows.Next() {
		var row auditBriefRow
		if err := rows.Scan(row.dest()...); err != nil {
			return repository.PaginatedList[audit.BriefEntry]{}, err
		}
		items = append(items, row.briefEntry())
	}
	return repository.PaginatedList[audit.BriefEntry]{
		Page:     spec.Page,
		PageSize: spec.PageSize,
		Items:    items,
	}, rows.Err()
}

func (r *AuditRepository) GetByID(ctx context.Context, id int64) (audit.Entry, error) {
	var (
		row        auditBriefRow
		details    []byte
		ownerTeams []int64
	)
	err := r.db.getExec().QueryRow(ctx,
		"SELECT "+auditBriefColumns+", a.details, a.owner_teams FROM audit_entries a WHERE a.id = $1",
		id,
	).Scan(append(row.dest(), &details, &ownerTeams)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return audit.Entry{}, repository.ErrNotFound
	}
	if err != nil {
		return audit.Entry{}, err
	}
	entry := audit.Entry{BriefEntry: row.briefEntry(), OwnerTeams: ownerTeams}
	if err := setAuditDetails(&entry, details); err != nil {
		return audit.Entry{}, err
	}
	return entry, nil
}

type auditBriefRow struct {
	entry       audit.BriefEntry
	jobWorkflow *string
	jobID       *int64
}

func (row *auditBriefRow) dest() []any {
	entry := &row.entry
	return []any{
		&entry.ID, &entry.CreatedAt, &entry.Actor.ID, &entry.Actor.Name,
		&entry.Object.EntityType, &entry.Object.ID, &entry.Object.Name,
		&entry.Context.EntityType, &entry.Context.ID, &entry.Context.Name,
		&entry.Action, &row.jobWorkflow, &row.jobID,
	}
}

func (row *auditBriefRow) briefEntry() audit.BriefEntry {
	entry := row.entry
	entry.Job = auditJob(row.jobID, row.jobWorkflow)
	return entry
}

func auditJob(jobID *int64, jobWorkflow *string) *audit.Job {
	if jobID == nil {
		return nil
	}
	return &audit.Job{ID: *jobID, Workflow: *jobWorkflow}
}

func auditJobColumns(job *audit.Job) (*string, *int64) {
	if job == nil {
		return nil, nil
	}
	return &job.Workflow, &job.ID
}

// auditDetails stores job arguments for workflow entries and the diff for all other entries.
func auditDetails(entry audit.Entry) ([]byte, error) {
	var value any = entry.Diff
	if entry.Job != nil {
		value = entry.Job.Arguments
	}
	return json.Marshal(value)
}

func setAuditDetails(entry *audit.Entry, details []byte) error {
	if entry.Job != nil {
		entry.Job.Arguments = details
		return nil
	}
	entry.Diff = &audit.Diff{}
	return json.Unmarshal(details, entry.Diff)
}
