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

	"github.com/amyasnikov/ibf/internal/domain/audit"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/ports/repository"
)

type AuditRepository struct {
	db *connProxy
}

// auditObjectTables lists the tables holding the current names of audited objects.
// Supporting audit for a new entity type requires adding it here.
var auditObjectTables = []struct {
	entityType meta.EntityType
	table      string
	nameColumn string
}{
	{meta.EntityTypeBlock, "blocks", "name"},
	{meta.EntityTypeBlockTemplate, "block_templates", "name"},
	{meta.EntityTypeInfraScope, "infra_scopes", "name"},
	{meta.EntityTypeInfra, "infras", "name"},
	{meta.EntityTypeProvider, "providers", "name"},
	{meta.EntityTypeProviderType, "provider_types", "name"},
	{meta.EntityTypeDataSource, "data_sources", "name"},
	{meta.EntityTypeDataFile, "data_files", "path"},
}

// auditSource resolves contexts to the most specific surviving FK and prefers current names over snapshots.
var auditSource = buildAuditSource()

func buildAuditSource() string {
	var objectNames, objectJoins strings.Builder
	for i, t := range auditObjectTables {
		alias := fmt.Sprintf("o%d", i)
		objectNames.WriteString(alias)
		objectNames.WriteString(".")
		objectNames.WriteString(t.nameColumn)
		objectNames.WriteString(", ")
		fmt.Fprintf(&objectJoins, "\n\tLEFT JOIN %s %s ON a.object_type = '%s' AND %s.id = a.object_id",
			t.table, alias, t.entityType, alias)
	}
	return `(SELECT a.id, a.created_at, a.actor_id, a.actor_name, a.object_type, a.object_id,
	COALESCE(` + objectNames.String() + `a.object_name) AS object_name,
	CASE WHEN a.context_scope IS NOT NULL THEN 'infra_scope'
		WHEN a.context_infra IS NOT NULL THEN 'infra'
		WHEN a.context_datasource IS NOT NULL THEN 'data_source'
		WHEN a.context_team IS NOT NULL THEN 'team' ELSE '' END AS context_type,
	COALESCE(a.context_scope, a.context_infra, a.context_datasource, a.context_team, 0) AS context_id,
	COALESCE(cs.name, ci.name, cd.name, ct.short_name, a.context_name) AS context_name,
	a.context_scope, a.context_infra, a.context_team, a.context_datasource,
	a.action, a.job_name, a.job_id, a.details, a.owner_teams
	FROM audit_entries a
	LEFT JOIN infra_scopes cs ON cs.id = a.context_scope
	LEFT JOIN infras ci ON ci.id = a.context_infra
	LEFT JOIN data_sources cd ON cd.id = a.context_datasource
	LEFT JOIN teams ct ON ct.id = a.context_team` + objectJoins.String() + `) AS a`
}

const auditBriefColumns = `a.id, a.created_at, a.actor_id, a.actor_name,
	a.object_type, a.object_id, a.object_name,
	a.context_type, a.context_id, a.context_name,
	a.action, a.job_name, a.job_id`

// auditContextLookups resolve a context to its scope, infra, team and data source; a missing row yields NULLs.
var auditContextLookups = map[meta.EntityType]string{
	meta.EntityTypeInfraScope: `SELECT s.id, i.id, i.team_id, NULL::bigint FROM infra_scopes s
		JOIN infras i ON i.id = s.infra_id WHERE s.id = $12`,
	meta.EntityTypeInfra: `SELECT NULL::bigint, i.id, i.team_id, NULL::bigint FROM infras i WHERE i.id = $12`,
	meta.EntityTypeTeam:  `SELECT NULL::bigint, NULL::bigint, t.id, NULL::bigint FROM teams t WHERE t.id = $12`,
	meta.EntityTypeDataSource: `SELECT NULL::bigint, NULL::bigint, d.team_id, d.id
		FROM data_sources d WHERE d.id = $12`,
}

func (r *AuditRepository) Create(ctx context.Context, entry audit.Entry) error {
	contextLookup, ok := auditContextLookups[entry.Context.EntityType]
	if !ok {
		return fmt.Errorf("unsupported audit context type %q", entry.Context.EntityType)
	}
	details, err := auditDetails(entry)
	if err != nil {
		return err
	}
	jobWorkflow, jobID := auditJobColumns(entry.Job)
	_, err = r.db.getExec().Exec(ctx, `INSERT INTO audit_entries
		(actor_id, actor_name, object_type, object_id, object_name, context_name,
		 action, job_name, job_id, details, owner_teams,
		 context_scope, context_infra, context_team, context_datasource)
		SELECT $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, c.*
		FROM (SELECT 1) one LEFT JOIN (`+contextLookup+`) c ON TRUE`,
		entry.Actor.ID, entry.Actor.Name, entry.Object.EntityType, entry.Object.ID, entry.Object.Name,
		entry.Context.Name, entry.Action, jobWorkflow, jobID, details, entry.OwnerTeams, entry.Context.ID,
	)
	return err
}

func (r *AuditRepository) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(sm.Columns(psql.F("count", psql.Raw("*"))), sm.From(psql.Raw(auditSource)))
	applyFiltersAndSearch(q, spec, "a")
	applyAuditObjectsFilter(q, spec)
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
) (repository.PaginatedList[audit.Entry], error) {
	spec := repository.NewQuerySpec(opts...)
	columns := auditBriefColumns
	if spec.AuditDetails {
		columns += ", a.details, a.owner_teams"
	}
	q := psql.Select(sm.Columns(psql.Raw(columns)), sm.From(psql.Raw(auditSource)))
	applyFiltersAndSearch(q, spec, "a")
	applyAuditObjectsFilter(q, spec)
	applyOrder(q, spec.OrderBy, "-created_at", "a")
	applyPagination(q, spec.Page, spec.PageSize)
	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return repository.PaginatedList[audit.Entry]{}, err
	}
	rows, err := r.db.getExec().Query(ctx, query, args...)
	if err != nil {
		return repository.PaginatedList[audit.Entry]{}, err
	}
	defer rows.Close()
	items := []audit.Entry{}
	for rows.Next() {
		var (
			row        auditBriefRow
			details    []byte
			ownerTeams []int64
		)
		dest := row.dest()
		if spec.AuditDetails {
			dest = append(dest, &details, &ownerTeams)
		}
		if err := rows.Scan(dest...); err != nil {
			return repository.PaginatedList[audit.Entry]{}, err
		}
		entry := audit.Entry{BriefEntry: row.briefEntry(), OwnerTeams: ownerTeams}
		if spec.AuditDetails {
			if err := setAuditDetails(&entry, details); err != nil {
				return repository.PaginatedList[audit.Entry]{}, err
			}
		}
		items = append(items, entry)
	}
	return repository.PaginatedList[audit.Entry]{
		Page:     spec.Page,
		PageSize: spec.PageSize,
		Items:    items,
	}, rows.Err()
}

func applyAuditObjectsFilter(q pgSelectQuery, spec repository.QuerySpec) {
	objects := spec.ComplexFilters.AuditObjects
	if len(objects) == 0 {
		return
	}
	types := make([]string, len(objects))
	ids := make([]int64, len(objects))
	for i, object := range objects {
		types[i], ids[i] = string(object.EntityType), object.ID
	}
	q.Apply(sm.Where(psql.Raw(
		`(a.object_type, a.object_id) IN (SELECT * FROM unnest(?::varchar[], ?::bigint[]))`, types, ids,
	)))
}

func (r *AuditRepository) GetByID(ctx context.Context, id int64) (audit.Entry, error) {
	var (
		row        auditBriefRow
		details    []byte
		ownerTeams []int64
	)
	err := r.db.getExec().QueryRow(ctx,
		"SELECT "+auditBriefColumns+", a.details, a.owner_teams FROM "+auditSource+" WHERE a.id = $1",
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
