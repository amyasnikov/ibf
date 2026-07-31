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

	domblock "github.com/amyasnikov/iacinator/internal/domain/block"
	"github.com/amyasnikov/iacinator/internal/domain/infra"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/provider"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type InfraTenantRepository struct {
	db *connProxy
}

func (r *InfraTenantRepository) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(
		sm.Columns(psql.F("count", psql.Raw("*"))),
		sm.From("infra_tenants AS it"),
	)
	applyFiltersAndSearch(q, spec, "it")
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

func (r *InfraTenantRepository) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[infra.InfraTenant]], error) {
	spec := repository.NewQuerySpec(opts...)
	q := baseInfraTenantSelect()
	applyFiltersAndSearch(q, spec, "it")
	applyOrder(q, spec.OrderBy, "name", "it")
	applyPagination(q, spec.Page, spec.PageSize)
	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return repository.PaginatedList[meta.WithMeta[infra.InfraTenant]]{}, err
	}
	rows, err := r.db.getExec().Query(ctx, query, args...)
	if err != nil {
		return repository.PaginatedList[meta.WithMeta[infra.InfraTenant]]{}, err
	}
	defer rows.Close()

	items := []meta.WithMeta[infra.InfraTenant]{}
	for rows.Next() {
		item, err := scanInfraTenant(rows)
		if err != nil {
			return repository.PaginatedList[meta.WithMeta[infra.InfraTenant]]{}, err
		}
		items = append(items, item)
	}
	return repository.PaginatedList[meta.WithMeta[infra.InfraTenant]]{
		Page:     spec.Page,
		PageSize: spec.PageSize,
		Items:    items,
	}, nil
}

func (r *InfraTenantRepository) GetByID(
	ctx context.Context,
	id int64,
) (meta.WithMeta[infra.InfraTenant], error) {
	row := r.db.getExec().QueryRow(
		ctx,
		`SELECT it.id, it.infra_id, i.name, i.executable, i.type, i.dedup_length, i.dedup_is_suffix,
		        it.name, it.deduplicator, it.state, it.last_diff, it.last_diff_at, it.granted_to, gt.short_name,
		        it.default_provider_id, dp.name, it.created_at, it.updated_at, it.locked_by_job_id, lj.workflow
		 FROM infra_tenants it
		 INNER JOIN infras i ON it.infra_id = i.id
		 LEFT JOIN teams gt ON it.granted_to = gt.id
		 LEFT JOIN providers dp ON it.default_provider_id = dp.id
		 LEFT JOIN jobs lj ON it.locked_by_job_id = lj.id
		 WHERE it.id = $1`,
		id,
	)
	return scanInfraTenantDetail(row)
}

func (r *InfraTenantRepository) GetFullByID(ctx context.Context, id int64) (infra.FullInfraTenant, error) {
	// TODO: The amount of data may be huge. Consider pagination
	item, err := r.GetByID(ctx, id)
	if err != nil {
		return infra.FullInfraTenant{}, err
	}
	tenant := item.Obj
	blocks, err := r.getTenantFullBlocks(ctx, id)
	if err != nil {
		return infra.FullInfraTenant{}, err
	}
	providers, err := r.getInfraFullProviders(ctx, tenant.Infra.ID)
	if err != nil {
		return infra.FullInfraTenant{}, err
	}
	if tenant.DefaultProvider != nil {
		defaultProviderID := tenant.DefaultProvider.ID
		tenant.DefaultProvider = nil
		for i := range providers {
			if providers[i].ID == defaultProviderID {
				p := providers[i]
				tenant.DefaultProvider = &p
				break
			}
		}
	}
	return infra.NewFullInfraTenant(tenant, blocks, providers), nil
}

func (r *InfraTenantRepository) LockForSchedule(ctx context.Context, id int64) (*int64, error) {
	return lockedByJobIDForUpdate(ctx, r.db, "infra_tenants", id)
}

func (r *InfraTenantRepository) SetLockedByJobID(ctx context.Context, id, jobID int64) error {
	return setEntityLockedByJobID(ctx, r.db, "infra_tenants", id, jobID)
}

func (r *InfraTenantRepository) ClearLockedByJobID(ctx context.Context, id, jobID int64) (bool, error) {
	return clearEntityLockedByJobID(ctx, r.db, "infra_tenants", id, jobID)
}

func (r *InfraTenantRepository) Create(
	ctx context.Context,
	grantedToID *int64,
	t infra.InfraTenant,
) (meta.WithMeta[infra.InfraTenant], error) {
	row := r.db.getExec().QueryRow(
		ctx,
		`INSERT INTO infra_tenants (infra_id, name, deduplicator, granted_to, default_provider_id)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, created_at, updated_at`,
		t.Infra.ID,
		t.Name,
		t.Deduplicator,
		grantedToID,
		defaultProviderID(t.DefaultProvider),
	)
	var result meta.WithMeta[infra.InfraTenant]
	if err := row.Scan(&t.ID, &result.CreatedAt, &result.UpdatedAt); err != nil {
		if dupErr := mapInfraTenantDuplicate(err, t); dupErr != nil {
			return result, dupErr
		}
		return result, err
	}
	if grantedToID != nil {
		result.SetLink("GrantedTo", meta.Link{ID: *grantedToID})
	}
	return result.WithObj(t), nil
}

func (r *InfraTenantRepository) Update(
	ctx context.Context,
	grantedToID *int64,
	t infra.InfraTenant,
	fields ...repository.InfraTenantField,
) error {
	if len(fields) == 0 {
		fields = repository.AllInfraTenantUpdateFields
	}
	update := infraTenantUpdate{InfraTenant: t, GrantedToID: grantedToID}
	setSQL, values, err := infraTenantFieldResolver.getSQL(update, fields)
	if err != nil {
		return err
	}
	values = append([]any{t.ID}, values...)
	cmdTag, err := r.db.getExec().Exec(
		ctx,
		fmt.Sprintf("UPDATE infra_tenants SET %s, updated_at = DEFAULT WHERE id = $1", setSQL),
		values...,
	)
	if err != nil {
		if dupErr := mapInfraTenantDuplicate(err, t); dupErr != nil {
			return dupErr
		}
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *InfraTenantRepository) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	cascadeDeleted := []meta.DeletePreviewEntity{}
	if err := appendDeletePreviewEntity(
		ctx,
		r.db,
		&cascadeDeleted,
		meta.EntityTypeBlock,
		`SELECT id, name
		 FROM blocks
		 WHERE tenant_id = $1
		 ORDER BY name, id`,
		id,
	); err != nil {
		return meta.DeletePreviewImpact{}, err
	}
	return meta.NewDeletePreviewImpact(nil, cascadeDeleted), nil
}

func (r *InfraTenantRepository) Delete(ctx context.Context, id int64) error {
	cmdTag, err := r.db.getExec().Exec(ctx, "DELETE FROM infra_tenants WHERE id = $1", id)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *InfraTenantRepository) getTenantFullBlocks(ctx context.Context, tenantID int64) ([]domblock.Block, error) {
	rows, err := r.db.getExec().Query(ctx, blockDetailSelect+" WHERE b.tenant_id = $1 ORDER BY b.id", tenantID)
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

func (r *InfraTenantRepository) getInfraFullProviders(ctx context.Context, infraID int64) ([]provider.Provider, error) {
	rows, err := r.db.getExec().Query(ctx, providerDetailSelect+" WHERE p.infra_id = $1 ORDER BY p.id", infraID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	providers := []provider.Provider{}
	for rows.Next() {
		item, err := scanProviderDetail(rows)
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

func baseInfraTenantSelect() pgSelectQuery {
	return psql.Select(
		sm.Columns(
			"it.id",
			"it.infra_id",
			"i.name",
			"i.dedup_length",
			"it.name",
			"it.deduplicator",
			"it.last_diff",
			"it.last_diff_at",
			"it.granted_to",
			"gt.short_name",
			"it.default_provider_id",
			"dp.name",
			"it.created_at",
			"it.updated_at",
			"it.locked_by_job_id",
			"lj.workflow",
		),
		sm.From("infra_tenants AS it"),
		sm.InnerJoin("infras AS i").On(psql.Quote("it", "infra_id").EQ(psql.Quote("i", "id"))),
		sm.LeftJoin("teams AS gt").On(psql.Quote("it", "granted_to").EQ(psql.Quote("gt", "id"))),
		sm.LeftJoin("providers AS dp").On(psql.Quote("it", "default_provider_id").EQ(psql.Quote("dp", "id"))),
		sm.LeftJoin("jobs AS lj").On(psql.Quote("it", "locked_by_job_id").EQ(psql.Quote("lj", "id"))),
	)
}

func scanInfraTenant(row scannable) (meta.WithMeta[infra.InfraTenant], error) {
	var (
		t              infra.InfraTenant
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
		&t.LastDiff,
		&t.LastDiffAt,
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
			return meta.WithMeta[infra.InfraTenant]{}, repository.ErrNotFound
		}
		return meta.WithMeta[infra.InfraTenant]{}, err
	}
	return infraTenantMeta(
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

func scanInfraTenantDetail(row scannable) (meta.WithMeta[infra.InfraTenant], error) {
	var (
		t              infra.InfraTenant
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
		&t.Infra.DedupIsSuffix,
		&t.Name,
		&t.Deduplicator,
		&t.State,
		&t.LastDiff,
		&t.LastDiffAt,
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
			return meta.WithMeta[infra.InfraTenant]{}, repository.ErrNotFound
		}
		return meta.WithMeta[infra.InfraTenant]{}, err
	}
	t.Infra.Type = infra.InfraType(infraType)
	return infraTenantMeta(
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

func infraTenantMeta(
	t infra.InfraTenant,
	grantedToID *int64,
	grantedToName *string,
	providerID *int64,
	providerName *string,
	lockedByJobID *int64,
	lockedWorkflow *string,
	createdAt time.Time,
	updatedAt time.Time,
) meta.WithMeta[infra.InfraTenant] {
	if providerID != nil {
		name := ""
		if providerName != nil {
			name = *providerName
		}
		t.DefaultProvider = &provider.Provider{ID: *providerID, Name: name}
	}
	result := meta.NewMeta(t, createdAt, updatedAt)
	if grantedToID != nil {
		name := ""
		if grantedToName != nil {
			name = *grantedToName
		}
		result.SetLink("GrantedTo", meta.Link{ID: *grantedToID, Name: name})
	}
	if lockedByJobID != nil {
		name := ""
		if lockedWorkflow != nil {
			name = *lockedWorkflow
		}
		result.SetLink("LockedBy", meta.Link{ID: *lockedByJobID, Name: name})
	}
	return result
}

func defaultProviderID(p *provider.Provider) *int64 {
	if p == nil || p.ID == 0 {
		return nil
	}
	id := p.ID
	return &id
}

func mapInfraTenantDuplicate(err error, t infra.InfraTenant) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		return nil
	}
	switch pgErr.ConstraintName {
	case "infra_tenants_infra_name_uniq":
		return meta.NewDuplicateFieldError("InfraTenant", map[string]string{
			"Infra": strconv.FormatInt(t.Infra.ID, 10),
			"Name":  t.Name,
		})
	case "infra_tenants_infra_deduplicator_uniq":
		return meta.NewDuplicateFieldError("InfraTenant", map[string]string{
			"Infra":        strconv.FormatInt(t.Infra.ID, 10),
			"Deduplicator": t.Deduplicator,
		})
	default:
		return nil
	}
}
