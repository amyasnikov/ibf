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
		`SELECT it.id, it.infra_id, i.name, i.type, i.dedup_length, i.dedup_is_suffix,
		        it.name, it.deduplicator, it.state, it.last_diff, it.last_diff_at, it.granted_to, gt.short_name,
		        it.default_provider_id, dp.name, it.created_at, it.updated_at
		 FROM infra_tenants it
		 INNER JOIN infras i ON it.infra_id = i.id
		 LEFT JOIN teams gt ON it.granted_to = gt.id
		 LEFT JOIN providers dp ON it.default_provider_id = dp.id
		 WHERE it.id = $1`,
		id,
	)
	return scanInfraTenantDetail(row)
}

func (r *InfraTenantRepository) GetFullByID(ctx context.Context, id int64) (infra.FullInfraTenant, error) {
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

func (r *InfraTenantRepository) AcquireTenantLock(ctx context.Context, lock infra.TenantLock) error {
	if err := lockInfraTenantRow(ctx, r.db, lock.TenantID); err != nil {
		return err
	}
	if err := deleteStaleTenantLock(ctx, r.db, lock.TenantID); err != nil {
		return err
	}
	cmdTag, err := r.db.getExec().Exec(
		ctx,
		`INSERT INTO infra_tenant_locks (
			tenant_id,
			locked_by_user_id,
			job_id,
			reason,
			created_at,
			expires_at
		)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (tenant_id) DO NOTHING`,
		lock.TenantID,
		lock.LockedByUserID,
		lock.JobID,
		string(lock.Reason),
		lock.CreatedAt,
		lock.ExpiresAt,
	)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		activeLock, err := r.GetTenantLock(ctx, lock.TenantID)
		if err != nil {
			return err
		}
		return activeLock.EntityLockedError()
	}
	return nil
}

func (r *InfraTenantRepository) ReleaseTenantLock(ctx context.Context, tenantID int64) error {
	_, err := r.db.getExec().Exec(ctx, "DELETE FROM infra_tenant_locks WHERE tenant_id = $1", tenantID)
	return err
}

func (r *InfraTenantRepository) GetTenantLock(ctx context.Context, tenantID int64) (infra.TenantLock, error) {
	if err := lockInfraTenantRow(ctx, r.db, tenantID); err != nil {
		return infra.TenantLock{}, err
	}
	if err := deleteStaleTenantLock(ctx, r.db, tenantID); err != nil {
		return infra.TenantLock{}, err
	}
	row := r.db.getExec().QueryRow(
		ctx,
		`SELECT tenant_id, locked_by_user_id, job_id, reason, created_at, expires_at
		 FROM infra_tenant_locks
		 WHERE tenant_id = $1`,
		tenantID,
	)
	return scanTenantLock(row)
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
	rows, err := r.db.getExec().Query(ctx, "SELECT id FROM blocks WHERE tenant_id = $1 ORDER BY id", tenantID)
	if err != nil {
		return nil, err
	}

	ids := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	blockRepo := BlockRepository{db: r.db}
	blocks := make([]domblock.Block, 0, len(ids))
	for _, id := range ids {
		item, err := blockRepo.GetByID(ctx, id)
		if err != nil {
			return nil, err
		}
		blocks = append(blocks, item.Obj)
	}
	return blocks, nil
}

func (r *InfraTenantRepository) getInfraFullProviders(ctx context.Context, infraID int64) ([]provider.Provider, error) {
	rows, err := r.db.getExec().Query(ctx, "SELECT id FROM providers WHERE infra_id = $1 ORDER BY id", infraID)
	if err != nil {
		return nil, err
	}

	ids := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	providerRepo := ProviderRepository{db: r.db}
	providers := make([]provider.Provider, 0, len(ids))
	for _, id := range ids {
		item, err := providerRepo.GetByID(ctx, id)
		if err != nil {
			return nil, err
		}
		providers = append(providers, item.Obj)
	}
	return providers, nil
}

func lockInfraTenantRow(ctx context.Context, db *connProxy, tenantID int64) error {
	var id int64
	err := db.getExec().QueryRow(
		ctx,
		"SELECT id FROM infra_tenants WHERE id = $1 FOR UPDATE",
		tenantID,
	).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return repository.ErrNotFound
		}
		return err
	}
	return nil
}

func deleteStaleTenantLock(ctx context.Context, db *connProxy, tenantID int64) error {
	_, err := db.getExec().Exec(
		ctx,
		"DELETE FROM infra_tenant_locks WHERE tenant_id = $1 AND expires_at <= NOW()",
		tenantID,
	)
	return err
}

func scanTenantLock(row scannable) (infra.TenantLock, error) {
	var (
		lock      infra.TenantLock
		reasonStr string
	)
	if err := row.Scan(
		&lock.TenantID,
		&lock.LockedByUserID,
		&lock.JobID,
		&reasonStr,
		&lock.CreatedAt,
		&lock.ExpiresAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return infra.TenantLock{}, repository.ErrNotFound
		}
		return infra.TenantLock{}, err
	}
	lock.Reason = infra.TenantLockReason(reasonStr)
	return lock, nil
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
		),
		sm.From("infra_tenants AS it"),
		sm.InnerJoin("infras AS i").On(psql.Quote("it", "infra_id").EQ(psql.Quote("i", "id"))),
		sm.LeftJoin("teams AS gt").On(psql.Quote("it", "granted_to").EQ(psql.Quote("gt", "id"))),
		sm.LeftJoin("providers AS dp").On(psql.Quote("it", "default_provider_id").EQ(psql.Quote("dp", "id"))),
	)
}

func scanInfraTenant(row scannable) (meta.WithMeta[infra.InfraTenant], error) {
	var (
		t             infra.InfraTenant
		grantedToID   *int64
		grantedToName *string
		providerID    *int64
		providerName  *string
		createdAt     time.Time
		updatedAt     time.Time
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
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return meta.WithMeta[infra.InfraTenant]{}, repository.ErrNotFound
		}
		return meta.WithMeta[infra.InfraTenant]{}, err
	}
	return infraTenantMeta(t, grantedToID, grantedToName, providerID, providerName, createdAt, updatedAt), nil
}

func scanInfraTenantDetail(row scannable) (meta.WithMeta[infra.InfraTenant], error) {
	var (
		t             infra.InfraTenant
		infraType     string
		grantedToID   *int64
		grantedToName *string
		providerID    *int64
		providerName  *string
		createdAt     time.Time
		updatedAt     time.Time
	)
	if err := row.Scan(
		&t.ID,
		&t.Infra.ID,
		&t.Infra.Name,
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
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return meta.WithMeta[infra.InfraTenant]{}, repository.ErrNotFound
		}
		return meta.WithMeta[infra.InfraTenant]{}, err
	}
	t.Infra.Type = infra.InfraType(infraType)
	return infraTenantMeta(t, grantedToID, grantedToName, providerID, providerName, createdAt, updatedAt), nil
}

func infraTenantMeta(
	t infra.InfraTenant,
	grantedToID *int64,
	grantedToName *string,
	providerID *int64,
	providerName *string,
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
