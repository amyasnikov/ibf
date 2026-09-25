package db

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/sm"

	"github.com/amyasnikov/iacinator/internal/domain/customfilter"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type CustomFilterRepository struct {
	db *connProxy
}

func (r *CustomFilterRepository) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(
		sm.Columns(psql.F("count", psql.Raw("*"))),
		sm.From("custom_filters AS cf"),
	)
	applyFiltersAndSearch(q, spec, "cf")
	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return 0, err
	}
	var count int
	if err := r.db.getExec().QueryRow(ctx, query, args...).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func (r *CustomFilterRepository) List(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[customfilter.CustomFilter]], error) {
	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(
		sm.Columns(
			"cf.id",
			"cf.scope_id",
			"cf.name",
			"cf.belongs_to_owner",
			"cf.weight",
			"cf.filters",
			"cf.created_at",
			"cf.updated_at",
		),
		sm.From("custom_filters AS cf"),
	)
	applyFiltersAndSearch(q, spec, "cf")
	applyOrder(q, []string{"weight", "name"}, "", "cf")
	applyPagination(q, spec.Page, spec.PageSize)
	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return repository.PaginatedList[meta.WithMeta[customfilter.CustomFilter]]{}, err
	}
	rows, err := r.db.getExec().Query(ctx, query, args...)
	if err != nil {
		return repository.PaginatedList[meta.WithMeta[customfilter.CustomFilter]]{}, err
	}
	defer rows.Close()

	items := []meta.WithMeta[customfilter.CustomFilter]{}
	for rows.Next() {
		item, err := scanCustomFilter(rows)
		if err != nil {
			return repository.PaginatedList[meta.WithMeta[customfilter.CustomFilter]]{}, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return repository.PaginatedList[meta.WithMeta[customfilter.CustomFilter]]{}, err
	}
	return repository.PaginatedList[meta.WithMeta[customfilter.CustomFilter]]{
		Page: spec.Page, PageSize: spec.PageSize, Items: items,
	}, nil
}

func (r *CustomFilterRepository) GetByID(
	ctx context.Context,
	id int64,
) (meta.WithMeta[customfilter.CustomFilter], error) {
	row := r.db.getExec().QueryRow(ctx,
		`SELECT cf.id, cf.scope_id, cf.name, cf.belongs_to_owner,
		        cf.weight, cf.filters, cf.created_at, cf.updated_at
		 FROM custom_filters cf
		 WHERE cf.id = $1 AND cf.scope_id IS NOT NULL`,
		id,
	)
	return scanCustomFilter(row)
}

func (r *CustomFilterRepository) Create(
	ctx context.Context,
	filter customfilter.CustomFilter,
) (meta.WithMeta[customfilter.CustomFilter], error) {
	scopeID, err := customFilterScopeID(filter)
	if err != nil {
		return meta.WithMeta[customfilter.CustomFilter]{}, err
	}
	filtersJSON, err := json.Marshal(filter.Filters)
	if err != nil {
		return meta.WithMeta[customfilter.CustomFilter]{}, err
	}
	row := r.db.getExec().QueryRow(ctx,
		`INSERT INTO custom_filters (scope_id, name, belongs_to_owner, weight, filters)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, created_at, updated_at`,
		scopeID, filter.Name, filter.BelongsToOwner, filter.Weight, filtersJSON,
	)
	var createdAt, updatedAt time.Time
	if err := row.Scan(&filter.ID, &createdAt, &updatedAt); err != nil {
		if duplicate := mapCustomFilterDuplicate(err, filter); duplicate != nil {
			return meta.WithMeta[customfilter.CustomFilter]{}, duplicate
		}
		return meta.WithMeta[customfilter.CustomFilter]{}, err
	}
	return meta.NewMeta(filter, createdAt, updatedAt), nil
}

func (r *CustomFilterRepository) Update(
	ctx context.Context,
	filter customfilter.CustomFilter,
) error {
	filtersJSON, err := json.Marshal(filter.Filters)
	if err != nil {
		return err
	}
	cmd, err := r.db.getExec().Exec(
		ctx,
		`UPDATE custom_filters
		 SET name = $2, belongs_to_owner = $3, weight = $4, filters = $5, updated_at = DEFAULT
		 WHERE id = $1 AND scope_id IS NOT NULL`,
		filter.ID, filter.Name, filter.BelongsToOwner, filter.Weight, filtersJSON,
	)
	if err != nil {
		if duplicate := mapCustomFilterDuplicate(err, filter); duplicate != nil {
			return duplicate
		}
		return err
	}
	if cmd.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *CustomFilterRepository) Delete(ctx context.Context, id int64) error {
	cmd, err := r.db.getExec().Exec(ctx, "DELETE FROM custom_filters WHERE id = $1 AND scope_id IS NOT NULL", id)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func scanCustomFilter(row scannable) (meta.WithMeta[customfilter.CustomFilter], error) {
	var filter customfilter.CustomFilter
	var filtersJSON []byte
	var createdAt, updatedAt time.Time
	if err := row.Scan(
		&filter.ID, &filter.BoundTo, &filter.Name, &filter.BelongsToOwner,
		&filter.Weight, &filtersJSON, &createdAt, &updatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return meta.WithMeta[customfilter.CustomFilter]{}, repository.ErrNotFound
		}
		return meta.WithMeta[customfilter.CustomFilter]{}, err
	}
	if err := json.Unmarshal(filtersJSON, &filter.Filters); err != nil {
		return meta.WithMeta[customfilter.CustomFilter]{}, err
	}
	filter.Type = customfilter.BlockCustomFilterType
	return meta.NewMeta(filter, createdAt, updatedAt), nil
}

func customFilterScopeID(filter customfilter.CustomFilter) (int64, error) {
	if filter.Type != customfilter.BlockCustomFilterType {
		return 0, fmt.Errorf("unsupported custom filter type %q", filter.Type)
	}
	return filter.BoundTo, nil
}

func mapCustomFilterDuplicate(err error, filter customfilter.CustomFilter) error {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	if !ok || pgErr.Code != "23505" ||
		pgErr.ConstraintName != "custom_filters_scope_name_uniq" {
		return nil
	}
	return meta.NewDuplicateFieldError("CustomFilter", map[string]string{
		"Name": filter.Name,
	})
}
