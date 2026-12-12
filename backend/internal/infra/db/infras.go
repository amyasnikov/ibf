package db

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/sm"

	"github.com/amyasnikov/ibf/internal/domain/infra"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/ports/repository"
)

type InfraRepository struct {
	db *connProxy
}

func (r *InfraRepository) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(
		sm.Columns(psql.F("count", psql.Raw("*"))),
		sm.From("infras AS i"),
	)
	applyFiltersAndSearch(q, spec, "i")
	applyInfraTeamAccess(q, spec)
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

func (r *InfraRepository) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[infra.Infra]], error) {
	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(
		sm.Columns(
			"i.id",
			"i.team_id",
			"t.short_name",
			"i.name",
			"i.description",
			"i.executable",
			"i.type",
			"i.dedup_length",
			"i.created_at",
			"i.updated_at",
			psql.Raw("COUNT(it.id) AS scope_count"),
			"i.provider_sync_data_source_id", "ds.name", "i.locked_by_job_id", "lj.workflow",
		),
		sm.From("infras AS i"),
		sm.InnerJoin("teams AS t").On(psql.Quote("i", "team_id").EQ(psql.Quote("t", "id"))),
		sm.LeftJoin("infra_scopes AS it").On(psql.Quote("it", "infra_id").EQ(psql.Quote("i", "id"))),
		sm.LeftJoin("data_sources AS ds").
			On(psql.Quote("i", "provider_sync_data_source_id").EQ(psql.Quote("ds", "id"))),
		sm.LeftJoin("jobs AS lj").On(psql.Quote("i", "locked_by_job_id").EQ(psql.Quote("lj", "id"))),
		sm.GroupBy(
			psql.Raw(
				"i.id, t.short_name, ds.name, lj.workflow",
			),
		),
	)
	applyFiltersAndSearch(q, spec, "i")
	applyInfraTeamAccess(q, spec)
	applyOrder(q, spec.OrderBy, "name", "i")
	applyPagination(q, spec.Page, spec.PageSize)
	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return repository.PaginatedList[meta.WithMeta[infra.Infra]]{}, err
	}
	rows, err := r.db.getExec().Query(ctx, query, args...)
	if err != nil {
		return repository.PaginatedList[meta.WithMeta[infra.Infra]]{}, err
	}
	defer rows.Close()

	items := []meta.WithMeta[infra.Infra]{}
	for rows.Next() {
		item, err := scanInfra(rows)
		if err != nil {
			return repository.PaginatedList[meta.WithMeta[infra.Infra]]{}, err
		}
		items = append(items, item)
	}
	return repository.PaginatedList[meta.WithMeta[infra.Infra]]{
		Page:     spec.Page,
		PageSize: spec.PageSize,
		Items:    items,
	}, nil
}

func applyInfraTeamAccess(q pgSelectQuery, spec repository.QuerySpec) {
	if spec.ComplexFilters.TeamAccess == nil {
		return
	}
	q.Apply(sm.Where(psql.Raw(
		`i.team_id IN (SELECT team_id FROM team_users WHERE user_id = ?)`,
		spec.ComplexFilters.TeamAccess.UserID,
	)))
}

func (r *InfraRepository) GetByID(ctx context.Context, id int64) (meta.WithMeta[infra.Infra], error) {
	row := r.db.getExec().QueryRow(ctx,
		`SELECT i.id, i.team_id, t.short_name, i.name, i.description, i.executable, i.type, i.dedup_length, i.created_at, i.updated_at, COUNT(it.id) AS scope_count,
		        i.provider_sync_data_source_id, ds.name, i.locked_by_job_id, lj.workflow
		 FROM infras i
		 INNER JOIN teams t ON i.team_id = t.id
		 LEFT JOIN infra_scopes it ON it.infra_id = i.id
		 LEFT JOIN data_sources ds ON ds.id = i.provider_sync_data_source_id
		 LEFT JOIN jobs lj ON lj.id = i.locked_by_job_id
		 WHERE i.id = $1
		 GROUP BY i.id, t.short_name, ds.name, lj.workflow`, id,
	)
	return scanInfra(row)
}

func (r *InfraRepository) Create(
	ctx context.Context,
	i infra.Infra,
) (meta.WithMeta[infra.Infra], error) {
	row := r.db.getExec().QueryRow(ctx,
		`INSERT INTO infras (team_id, name, description, executable, type, dedup_length)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, created_at, updated_at`,
		i.Team.ID, i.Name, i.Description, i.Executable, i.Type, i.DedupLength,
	)
	var metaInfra meta.WithMeta[infra.Infra]
	if err := row.Scan(&i.ID, &metaInfra.CreatedAt, &metaInfra.UpdatedAt); err != nil {
		if dupErr := mapInfraDuplicate(err, i); dupErr != nil {
			return metaInfra, dupErr
		}
		return metaInfra, err
	}
	return metaInfra.WithObj(i), nil
}

func (r *InfraRepository) Update(
	ctx context.Context,
	i infra.Infra,
	fields ...repository.InfraField,
) error {
	if len(fields) == 0 {
		fields = repository.AllInfraUpdateFields
	}
	setSQL, values, err := infraFieldResolver.getSQL(i, fields)
	if err != nil {
		return err
	}
	values = append([]any{i.ID}, values...)
	cmdTag, err := r.db.getExec().Exec(
		ctx,
		fmt.Sprintf("UPDATE infras SET %s, updated_at = DEFAULT WHERE id = $1", setSQL),
		values...,
	)
	if err != nil {
		if dupErr := mapInfraDuplicate(err, i); dupErr != nil {
			return dupErr
		}
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *InfraRepository) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	cascadeDeleted := []meta.DeletePreviewEntity{}
	queries := []struct {
		entity meta.EntityType
		query  string
	}{
		{
			entity: meta.EntityTypeInfraScope,
			query: `SELECT id, name
			 FROM infra_scopes
			 WHERE infra_id = $1
			 ORDER BY name, id`,
		},
		{
			entity: meta.EntityTypeProviderType,
			query: `SELECT id, name
			 FROM provider_types
			 WHERE infra_id = $1
			 ORDER BY name, id`,
		},
		{
			entity: meta.EntityTypeProvider,
			query: `SELECT id, name
			 FROM providers
			 WHERE infra_id = $1
			 ORDER BY name, id`,
		},
		{
			entity: meta.EntityTypeBlockTemplate,
			query: `SELECT id, name
			 FROM block_templates
			 WHERE infra_id = $1
			 ORDER BY name, id`,
		},
		{
			entity: meta.EntityTypeBlock,
			query: `SELECT b.id, b.name
			 FROM blocks b
			 INNER JOIN infra_scopes it ON it.id = b.scope_id
			 WHERE it.infra_id = $1
			 ORDER BY b.name, b.id`,
		},
	}
	for _, q := range queries {
		if err := appendDeletePreviewEntity(ctx, r.db, &cascadeDeleted, q.entity, q.query, id); err != nil {
			return meta.DeletePreviewImpact{}, err
		}
	}
	return meta.NewDeletePreviewImpact(nil, cascadeDeleted), nil
}

func (r *InfraRepository) Delete(ctx context.Context, id int64) error {
	cmdTag, err := r.db.getExec().Exec(ctx, "DELETE FROM infras WHERE id = $1", id)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *InfraRepository) LockForUpdate(ctx context.Context, id int64) error {
	var lockedID int64
	err := r.db.getExec().QueryRow(ctx,
		"SELECT id FROM infras WHERE id = $1 FOR UPDATE",
		id,
	).Scan(&lockedID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return repository.ErrNotFound
		}
		return err
	}
	return nil
}

func scanInfra(row scannable) (meta.WithMeta[infra.Infra], error) {
	var i infra.Infra
	var createdAt, updatedAt time.Time
	var sourceID, lockedByID *int64
	var sourceName, lockedWorkflow *string
	scopeCount := meta.Counter{Name: "InfraScope", Count: 0}
	if err := row.Scan(
		&i.ID,
		&i.Team.ID,
		&i.Team.Name,
		&i.Name,
		&i.Description,
		&i.Executable,
		&i.Type,
		&i.DedupLength,
		&createdAt,
		&updatedAt,
		&scopeCount.Count,
		&sourceID, &sourceName, &lockedByID, &lockedWorkflow,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return meta.WithMeta[infra.Infra]{}, repository.ErrNotFound
		}
		return meta.WithMeta[infra.Infra]{}, err
	}
	i.ProviderSyncDataSource = lockedByLink(sourceID, sourceName)
	i.LockedByJob = lockedByLink(lockedByID, lockedWorkflow)
	return meta.NewMeta(
		i,
		createdAt,
		updatedAt,
		scopeCount,
	), nil
}

func (r *InfraRepository) FindLockedScope(ctx context.Context, infraID int64) (int64, meta.Link, error) {
	var scopeID int64
	var job meta.Link
	err := r.db.getExec().QueryRow(ctx, `
		SELECT s.id, j.id, j.workflow FROM infra_scopes s
		JOIN jobs j ON s.locked_by_job_id = j.id
		WHERE s.infra_id = $1 ORDER BY s.id LIMIT 1`, infraID,
	).Scan(&scopeID, &job.ID, &job.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, meta.EmptyLink, nil
	}
	return scopeID, job, err
}

func (r *InfraRepository) LockForSchedule(ctx context.Context, id int64) (*int64, error) {
	return lockedByJobIDForUpdate(ctx, r.db, "infras", id)
}

func (r *InfraRepository) SetLockedByJobID(ctx context.Context, id, jobID int64) error {
	return setEntityLockedByJobID(ctx, r.db, "infras", id, jobID)
}

func (r *InfraRepository) ClearLockedByJobID(ctx context.Context, id, jobID int64) (bool, error) {
	return clearEntityLockedByJobID(ctx, r.db, "infras", id, jobID)
}

func mapInfraDuplicate(err error, i infra.Infra) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" &&
		pgErr.ConstraintName == "infras_team_name_uniq" {
		return meta.NewDuplicateFieldError(
			"Infra",
			map[string]string{
				"TeamID": strconv.FormatInt(i.Team.ID, 10),
				"Name":   i.Name,
			},
		)
	}
	return nil
}
