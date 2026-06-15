package db

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/sm"

	"github.com/amyasnikov/iacinator/internal/domain/infra"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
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
		`SELECT it.id, it.infra_id, i.name, i.dedup_length, it.name, it.deduplicator,
		        it.granted_to, gt.short_name, it.created_at, it.updated_at
		 FROM infra_tenants it
		 INNER JOIN infras i ON it.infra_id = i.id
		 LEFT JOIN teams gt ON it.granted_to = gt.id
		 WHERE it.id = $1`,
		id,
	)
	return scanInfraTenant(row)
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
		return tenantLockedError(activeLock)
	}
	return nil
}

func (r *InfraTenantRepository) ReleaseTenantLock(ctx context.Context, tenantID int64) error {
	_, err := r.db.getExec().Exec(ctx, "DELETE FROM infra_tenant_locks WHERE tenant_id = $1", tenantID)
	return err
}

func (r *InfraTenantRepository) EnsureTenantUnlocked(ctx context.Context, tenantID int64) error {
	lock, err := r.GetTenantLock(ctx, tenantID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	return tenantLockedError(lock)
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
		`INSERT INTO infra_tenants (infra_id, name, deduplicator, granted_to)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, created_at, updated_at`,
		t.Infra.ID,
		t.Name,
		t.Deduplicator,
		grantedToID,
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
) error {
	cmdTag, err := r.db.getExec().Exec(
		ctx,
		`UPDATE infra_tenants
		 SET name = $2, deduplicator = $3, granted_to = $4, updated_at = DEFAULT
		 WHERE id = $1`,
		t.ID,
		t.Name,
		t.Deduplicator,
		grantedToID,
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

func tenantLockedError(lock infra.TenantLock) meta.EntityLockedError {
	if lock.JobID == nil {
		return meta.EntityLockedError{
			Entity:         meta.EntityTypeInfraTenant,
			EntityID:       lock.TenantID,
			LockedByUserID: lock.LockedByUserID,
			Reason:         string(lock.Reason),
			CreatedAt:      lock.CreatedAt,
			ExpiresAt:      lock.ExpiresAt,
		}
	}
	return meta.NewEntityLockedError(
		meta.EntityTypeInfraTenant,
		lock.TenantID,
		lock.LockedByUserID,
		*lock.JobID,
		string(lock.Reason),
		lock.CreatedAt,
		lock.ExpiresAt,
	)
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
			"it.granted_to",
			"gt.short_name",
			"it.created_at",
			"it.updated_at",
		),
		sm.From("infra_tenants AS it"),
		sm.InnerJoin("infras AS i").On(psql.Quote("it", "infra_id").EQ(psql.Quote("i", "id"))),
		sm.LeftJoin("teams AS gt").On(psql.Quote("it", "granted_to").EQ(psql.Quote("gt", "id"))),
	)
}

func scanInfraTenant(row scannable) (meta.WithMeta[infra.InfraTenant], error) {
	var (
		t             infra.InfraTenant
		infraID       int64
		infraName     string
		grantedToID   *int64
		grantedToName *string
		createdAt     time.Time
		updatedAt     time.Time
	)
	if err := row.Scan(
		&t.ID,
		&infraID,
		&infraName,
		&t.Infra.DedupLength,
		&t.Name,
		&t.Deduplicator,
		&grantedToID,
		&grantedToName,
		&createdAt,
		&updatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return meta.WithMeta[infra.InfraTenant]{}, repository.ErrNotFound
		}
		return meta.WithMeta[infra.InfraTenant]{}, err
	}
	t.Infra.ID = infraID
	t.Infra.Name = infraName
	result := meta.NewMeta(t, createdAt, updatedAt)
	if grantedToID != nil {
		name := ""
		if grantedToName != nil {
			name = *grantedToName
		}
		result.SetLink("GrantedTo", meta.Link{ID: *grantedToID, Name: name})
	}
	return result, nil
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
