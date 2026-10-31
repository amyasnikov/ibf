package db

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	mapset "github.com/deckarep/golang-set/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/sm"

	domblock "github.com/amyasnikov/infrabuf/internal/domain/block"
	"github.com/amyasnikov/infrabuf/internal/domain/infra"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/provider"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
)

type InfraScopeRepository struct {
	db *connProxy
}

func (r *InfraScopeRepository) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(
		sm.Columns(psql.F("count", psql.Raw("*"))),
		sm.From("infra_scopes AS it"),
	)
	applyFiltersAndSearch(q, spec, "it")
	applyInfraScopeTeamAccess(q, spec)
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

func (r *InfraScopeRepository) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[infra.InfraScope]], error) {
	spec := repository.NewQuerySpec(opts...)
	q := baseInfraScopeSelect()
	applyFiltersAndSearch(q, spec, "it")
	applyInfraScopeTeamAccess(q, spec)
	applyOrder(q, spec.OrderBy, "name", "it")
	applyPagination(q, spec.Page, spec.PageSize)
	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return repository.PaginatedList[meta.WithMeta[infra.InfraScope]]{}, err
	}
	rows, err := r.db.getExec().Query(ctx, query, args...)
	if err != nil {
		return repository.PaginatedList[meta.WithMeta[infra.InfraScope]]{}, err
	}
	defer rows.Close()

	items := []meta.WithMeta[infra.InfraScope]{}
	for rows.Next() {
		item, err := scanInfraScope(rows)
		if err != nil {
			return repository.PaginatedList[meta.WithMeta[infra.InfraScope]]{}, err
		}
		items = append(items, item)
	}
	return repository.PaginatedList[meta.WithMeta[infra.InfraScope]]{
		Page:     spec.Page,
		PageSize: spec.PageSize,
		Items:    items,
	}, nil
}

func applyInfraScopeTeamAccess(q pgSelectQuery, spec repository.QuerySpec) {
	if spec.ComplexFilters.TeamAccess == nil {
		return
	}
	q.Apply(sm.Where(psql.Raw(
		`it.id IN (
			SELECT owned_scope.id
			FROM team_users tu
			JOIN infras owned_infra ON owned_infra.team_id = tu.team_id
			JOIN infra_scopes owned_scope ON owned_scope.infra_id = owned_infra.id
			WHERE tu.user_id = ?
			UNION
			SELECT granted_scope.id
			FROM team_users tu
			JOIN infra_scopes granted_scope ON granted_scope.granted_to = tu.team_id
			WHERE tu.user_id = ?
		)`,
		spec.ComplexFilters.TeamAccess.UserID,
		spec.ComplexFilters.TeamAccess.UserID,
	)))
}

func (r *InfraScopeRepository) GetByID(
	ctx context.Context,
	id int64,
) (meta.WithMeta[infra.InfraScope], error) {
	row := r.db.getExec().QueryRow(
		ctx,
		`SELECT it.id, it.infra_id, i.name, i.executable, i.type, i.dedup_length,
		        it.name, it.deduplicator, it.state, it.granted_to, gt.short_name,
		        it.default_provider_id, dp.name, it.created_at, it.updated_at, it.locked_by_job_id, lj.workflow
		 FROM infra_scopes it
		 INNER JOIN infras i ON it.infra_id = i.id
		 LEFT JOIN teams gt ON it.granted_to = gt.id
		 LEFT JOIN providers dp ON it.default_provider_id = dp.id
		 LEFT JOIN jobs lj ON it.locked_by_job_id = lj.id
		 WHERE it.id = $1`,
		id,
	)
	return scanInfraScopeDetail(row)
}

func (r *InfraScopeRepository) GetFullByID(ctx context.Context, id int64) (infra.FullInfraScope, error) {
	// TODO: The amount of data may be huge. Consider pagination
	item, err := r.GetByID(ctx, id)
	if err != nil {
		return infra.FullInfraScope{}, err
	}
	scope := item.Obj
	blocks, err := r.getScopeFullBlocks(ctx, id)
	if err != nil {
		return infra.FullInfraScope{}, err
	}
	providers, err := r.getInfraFullProviders(ctx, scope.Infra.ID)
	if err != nil {
		return infra.FullInfraScope{}, err
	}
	var stateProviderIDs []int64
	if err := r.db.getExec().QueryRow(
		ctx,
		`SELECT COALESCE(array_agg(provider_id), '{}')
		 FROM infra_scope_providers
		 WHERE scope_id = $1`,
		id,
	).Scan(&stateProviderIDs); err != nil {
		return infra.FullInfraScope{}, err
	}
	scope.StateProviderIDs = mapset.NewSet(stateProviderIDs...)
	if scope.DefaultProvider != nil {
		defaultProviderID := scope.DefaultProvider.ID
		scope.DefaultProvider = nil
		for i := range providers {
			if providers[i].ID == defaultProviderID {
				p := providers[i]
				scope.DefaultProvider = &p
				break
			}
		}
	}
	return infra.NewFullInfraScope(scope, blocks, providers), nil
}

func (r *InfraScopeRepository) LockForSchedule(ctx context.Context, id int64) (*int64, error) {
	return lockedByJobIDForUpdate(ctx, r.db, "infra_scopes", id)
}

func (r *InfraScopeRepository) SetLockedByJobID(ctx context.Context, id, jobID int64) error {
	return setEntityLockedByJobID(ctx, r.db, "infra_scopes", id, jobID)
}

func (r *InfraScopeRepository) ClearLockedByJobID(ctx context.Context, id, jobID int64) (bool, error) {
	return clearEntityLockedByJobID(ctx, r.db, "infra_scopes", id, jobID)
}

func (r *InfraScopeRepository) Create(
	ctx context.Context,
	t infra.InfraScope,
) (meta.WithMeta[infra.InfraScope], error) {
	row := r.db.getExec().QueryRow(
		ctx,
		`INSERT INTO infra_scopes (infra_id, name, deduplicator, granted_to, default_provider_id)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, created_at, updated_at`,
		t.Infra.ID,
		t.Name,
		t.Deduplicator,
		t.GrantedTo.IDPtr(),
		defaultProviderID(t.DefaultProvider),
	)
	var result meta.WithMeta[infra.InfraScope]
	if err := row.Scan(&t.ID, &result.CreatedAt, &result.UpdatedAt); err != nil {
		if dupErr := mapInfraScopeDuplicate(err, t); dupErr != nil {
			return result, dupErr
		}
		return result, err
	}
	return result.WithObj(t), nil
}

func (r *InfraScopeRepository) Update(
	ctx context.Context,
	t infra.InfraScope,
	fields ...repository.InfraScopeField,
) error {
	if len(fields) == 0 {
		fields = repository.AllInfraScopeUpdateFields
	}
	setSQL, values, err := infraScopeFieldResolver.getSQL(t, fields)
	if err != nil {
		return err
	}
	values = append([]any{t.ID}, values...)
	cmdTag, err := r.db.getExec().Exec(
		ctx,
		fmt.Sprintf("UPDATE infra_scopes SET %s, updated_at = DEFAULT WHERE id = $1", setSQL),
		values...,
	)
	if err != nil {
		if dupErr := mapInfraScopeDuplicate(err, t); dupErr != nil {
			return dupErr
		}
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *InfraScopeRepository) SetStateProviders(
	ctx context.Context,
	scopeID int64,
	providerIDs mapset.Set[int64],
) error {
	if _, err := r.db.getExec().
		Exec(ctx, "DELETE FROM infra_scope_providers WHERE scope_id = $1", scopeID); err != nil {
		return err
	}
	if providerIDs.IsEmpty() {
		return nil
	}
	_, err := r.db.getExec().Exec(
		ctx,
		`INSERT INTO infra_scope_providers (scope_id, provider_id)
		 SELECT $1, unnest($2::bigint[])`,
		scopeID,
		providerIDs.ToSlice(),
	)
	return err
}

func (r *InfraScopeRepository) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	cascadeDeleted := []meta.DeletePreviewEntity{}
	if err := appendDeletePreviewEntity(
		ctx,
		r.db,
		&cascadeDeleted,
		meta.EntityTypeBlock,
		`SELECT id, name
		 FROM blocks
		 WHERE scope_id = $1
		 ORDER BY name, id`,
		id,
	); err != nil {
		return meta.DeletePreviewImpact{}, err
	}
	return meta.NewDeletePreviewImpact(nil, cascadeDeleted), nil
}

func (r *InfraScopeRepository) Delete(ctx context.Context, id int64) error {
	cmdTag, err := r.db.getExec().Exec(ctx, "DELETE FROM infra_scopes WHERE id = $1", id)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *InfraScopeRepository) getScopeFullBlocks(ctx context.Context, scopeID int64) ([]domblock.Block, error) {
	rows, err := r.db.getExec().Query(ctx, blockDetailSelect+" WHERE b.scope_id = $1 ORDER BY b.id", scopeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	blocks := []domblock.Block{}
	for rows.Next() {
		item, err := scanBlockDetail(rows)
		if err != nil {
			return nil, err
		}
		blocks = append(blocks, item.Obj)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return blocks, nil
}

func (r *InfraScopeRepository) getInfraFullProviders(ctx context.Context, infraID int64) ([]provider.Provider, error) {
	rows, err := r.db.getExec().Query(ctx, providerDetailSelect+" WHERE p.infra_id = $1 ORDER BY p.id", infraID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	providers := []provider.Provider{}
	for rows.Next() {
		item, err := scanProvider(rows, true)
		if err != nil {
			return nil, err
		}
		providers = append(providers, item.Obj)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return providers, nil
}

func baseInfraScopeSelect() pgSelectQuery {
	return psql.Select(
		sm.Columns(
			"it.id",
			"it.infra_id",
			"i.name",
			"i.dedup_length",
			"it.name",
			"it.deduplicator",
			"it.granted_to",
			"gt.short_name",
			"it.default_provider_id",
			"dp.name",
			"it.created_at",
			"it.updated_at",
			"it.locked_by_job_id",
			"lj.workflow",
		),
		sm.From("infra_scopes AS it"),
		sm.InnerJoin("infras AS i").On(psql.Quote("it", "infra_id").EQ(psql.Quote("i", "id"))),
		sm.LeftJoin("teams AS gt").On(psql.Quote("it", "granted_to").EQ(psql.Quote("gt", "id"))),
		sm.LeftJoin("providers AS dp").On(psql.Quote("it", "default_provider_id").EQ(psql.Quote("dp", "id"))),
		sm.LeftJoin("jobs AS lj").On(psql.Quote("it", "locked_by_job_id").EQ(psql.Quote("lj", "id"))),
	)
}

func scanInfraScope(row scannable) (meta.WithMeta[infra.InfraScope], error) {
	var (
		t              infra.InfraScope
		grantedToID    *int64
		grantedToName  *string
		providerID     *int64
		providerName   *string
		lockedByJobID  *int64
		lockedWorkflow *string
		createdAt      time.Time
		updatedAt      time.Time
	)
	if err := row.Scan(
		&t.ID,
		&t.Infra.ID,
		&t.Infra.Name,
		&t.Infra.DedupLength,
		&t.Name,
		&t.Deduplicator,
		&grantedToID,
		&grantedToName,
		&providerID,
		&providerName,
		&createdAt,
		&updatedAt,
		&lockedByJobID,
		&lockedWorkflow,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return meta.WithMeta[infra.InfraScope]{}, repository.ErrNotFound
		}
		return meta.WithMeta[infra.InfraScope]{}, err
	}
	return infraScopeMeta(
		t,
		grantedToID,
		grantedToName,
		providerID,
		providerName,
		lockedByJobID,
		lockedWorkflow,
		createdAt,
		updatedAt,
	), nil
}

func scanInfraScopeDetail(row scannable) (meta.WithMeta[infra.InfraScope], error) {
	var (
		t              infra.InfraScope
		infraType      string
		grantedToID    *int64
		grantedToName  *string
		providerID     *int64
		providerName   *string
		lockedByJobID  *int64
		lockedWorkflow *string
		createdAt      time.Time
		updatedAt      time.Time
	)
	if err := row.Scan(
		&t.ID,
		&t.Infra.ID,
		&t.Infra.Name,
		&t.Infra.Executable,
		&infraType,
		&t.Infra.DedupLength,
		&t.Name,
		&t.Deduplicator,
		&t.State,
		&grantedToID,
		&grantedToName,
		&providerID,
		&providerName,
		&createdAt,
		&updatedAt,
		&lockedByJobID,
		&lockedWorkflow,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return meta.WithMeta[infra.InfraScope]{}, repository.ErrNotFound
		}
		return meta.WithMeta[infra.InfraScope]{}, err
	}
	t.Infra.Type = infra.InfraType(infraType)
	return infraScopeMeta(
		t,
		grantedToID,
		grantedToName,
		providerID,
		providerName,
		lockedByJobID,
		lockedWorkflow,
		createdAt,
		updatedAt,
	), nil
}

func infraScopeMeta(
	t infra.InfraScope,
	grantedToID *int64,
	grantedToName *string,
	providerID *int64,
	providerName *string,
	lockedByJobID *int64,
	lockedWorkflow *string,
	createdAt time.Time,
	updatedAt time.Time,
) meta.WithMeta[infra.InfraScope] {
	if providerID != nil {
		name := ""
		if providerName != nil {
			name = *providerName
		}
		t.DefaultProvider = &provider.Provider{ID: *providerID, Name: name}
	}
	t.LockedByJob = lockedByLink(lockedByJobID, lockedWorkflow)
	if grantedToID != nil {
		name := ""
		if grantedToName != nil {
			name = *grantedToName
		}
		t.GrantedTo = meta.Link{ID: *grantedToID, Name: name}
	}
	return meta.NewMeta(t, createdAt, updatedAt)
}

func defaultProviderID(p *provider.Provider) *int64 {
	if p == nil || p.ID == 0 {
		return nil
	}
	id := p.ID
	return &id
}

func mapInfraScopeDuplicate(err error, t infra.InfraScope) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		return nil
	}
	switch pgErr.ConstraintName {
	case "infra_scopes_infra_name_uniq":
		return meta.NewDuplicateFieldError("InfraScope", map[string]string{
			"Infra": strconv.FormatInt(t.Infra.ID, 10),
			"Name":  t.Name,
		})
	case "infra_scopes_infra_deduplicator_uniq":
		return meta.NewDuplicateFieldError("InfraScope", map[string]string{
			"Infra":        strconv.FormatInt(t.Infra.ID, 10),
			"Deduplicator": t.Deduplicator,
		})
	default:
		return nil
	}
}
