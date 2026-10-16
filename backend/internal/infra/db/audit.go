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
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
)

type AuditRepository struct {
	db *connProxy
}

const auditBriefColumns = `a.id, a.created_at, a.actor_id, a.actor_name,
	a.object_type, a.object_id, a.object_name,
	a.context_type, a.context_id, a.context_name,
	a.action, a.workflow, a.job_id`

func (r *AuditRepository) Create(ctx context.Context, entry audit.Entry) error {
	diff, err := json.Marshal(entry.Diff)
	if err != nil {
		return err
	}
	_, err = r.db.getExec().Exec(ctx, `INSERT INTO audit_entries
		(actor_id, actor_name, object_type, object_id, object_name,
		 context_type, context_id, context_name, action, workflow, job_id,
		 diff, owner_teams)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8,
		 $9, $10, $11, $12, $13)`,
		entry.Actor.ID, entry.Actor.Name, entry.Object.EntityType, entry.Object.ID, entry.Object.Name,
		entry.Context.EntityType, entry.Context.ID, entry.Context.Name, entry.Action,
		entry.Workflow, entry.Job.ID, diff, entry.OwnerTeams,
	)
	return err
}

func (r *AuditRepository) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(sm.Columns(psql.F("count", psql.Raw("*"))), sm.From("audit_entries AS a"))
	applyFiltersAndSearch(q, spec, "a")
	applyAuditScopeFilter(q, spec)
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
	applyAuditScopeFilter(q, spec)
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
		var entry audit.BriefEntry
		if err := rows.Scan(auditBriefDest(&entry)...); err != nil {
			return repository.PaginatedList[audit.BriefEntry]{}, err
		}
		entry.Job.Name = entry.Workflow
		items = append(items, entry)
	}
	return repository.PaginatedList[audit.BriefEntry]{
		Page:     spec.Page,
		PageSize: spec.PageSize,
		Items:    items,
	}, rows.Err()
}

func (r *AuditRepository) GetByID(ctx context.Context, id int64) (audit.Entry, error) {
	var entry audit.Entry
	dest := append(auditBriefDest(&entry.BriefEntry), &entry.Diff, &entry.OwnerTeams)
	err := r.db.getExec().QueryRow(ctx,
		"SELECT "+auditBriefColumns+", a.diff, a.owner_teams FROM audit_entries a WHERE a.id = $1",
		id,
	).
		Scan(dest...)
	if errors.Is(err, pgx.ErrNoRows) {
		return entry, repository.ErrNotFound
	}
	entry.Job.Name = entry.Workflow
	return entry, err
}

func applyAuditScopeFilter(q pgSelectQuery, spec repository.QuerySpec) {
	if spec.ComplexFilters.AuditScopeID == nil {
		return
	}
	scopeID := *spec.ComplexFilters.AuditScopeID
	q.Apply(sm.Where(psql.Raw(
		`((a.context_type = ? AND a.context_id = ?) OR (a.object_type = ? AND a.object_id = ?))`,
		meta.EntityTypeInfraScope, scopeID, meta.EntityTypeInfraScope, scopeID,
	)))
}

func auditBriefDest(entry *audit.BriefEntry) []any {
	return []any{
		&entry.ID, &entry.CreatedAt, &entry.Actor.ID, &entry.Actor.Name,
		&entry.Object.EntityType, &entry.Object.ID, &entry.Object.Name,
		&entry.Context.EntityType, &entry.Context.ID, &entry.Context.Name,
		&entry.Action, &entry.Workflow, &entry.Job.ID,
	}
}
