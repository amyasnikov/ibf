package db

import (
	"context"
	"encoding/json"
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

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/provider"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
)

type ProviderRepository struct {
	db *connProxy
}

const providerDetailSelect = `SELECT p.id, p.infra_id, i.name, p.name, p.values, p.created_at, p.updated_at,
        pt.id, pt.name, pt.link, pt.version, pt.schema, pt.secret_overrides, pt.locked_by_job_id
 FROM providers p
 INNER JOIN provider_types pt ON p.provider_type_id = pt.id
 INNER JOIN infras i ON p.infra_id = i.id`

func (r *ProviderRepository) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(
		sm.Columns(psql.F("count", psql.Raw("*"))),
		sm.From("providers AS p"),
	)
	applyFiltersAndSearch(q, spec, "p")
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

func (r *ProviderRepository) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[provider.Provider]], error) {
	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(
		sm.Columns(
			"p.id",
			"p.infra_id",
			"i.name",
			"p.name",
			"p.created_at",
			"p.updated_at",
			"pt.id",
			"pt.name",
		),
		sm.From("providers AS p"),
		sm.InnerJoin("provider_types AS pt").On(psql.Quote("p", "provider_type_id").EQ(psql.Quote("pt", "id"))),
		sm.InnerJoin("infras AS i").On(psql.Quote("p", "infra_id").EQ(psql.Quote("i", "id"))),
	)
	applyFiltersAndSearch(q, spec, "p")
	applyOrder(q, spec.OrderBy, "name", "p")
	applyPagination(q, spec.Page, spec.PageSize)
	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return repository.PaginatedList[meta.WithMeta[provider.Provider]]{}, err
	}
	rows, err := r.db.getExec().Query(ctx, query, args...)
	if err != nil {
		return repository.PaginatedList[meta.WithMeta[provider.Provider]]{}, err
	}
	defer rows.Close()

	items := []meta.WithMeta[provider.Provider]{}
	for rows.Next() {
		item, err := scanProvider(rows, false)
		if err != nil {
			return repository.PaginatedList[meta.WithMeta[provider.Provider]]{}, err
		}
		items = append(items, item)
	}
	return repository.PaginatedList[meta.WithMeta[provider.Provider]]{
		Page:     spec.Page,
		PageSize: spec.PageSize,
		Items:    items,
	}, nil
}

func (r *ProviderRepository) GetByID(
	ctx context.Context,
	id int64,
) (meta.WithMeta[provider.Provider], error) {
	row := r.db.getExec().QueryRow(
		ctx,
		providerDetailSelect+" WHERE p.id = $1",
		id,
	)
	return scanProvider(row, true)
}

func (r *ProviderRepository) Create(
	ctx context.Context,
	infraID int64,
	p provider.Provider,
) (meta.WithMeta[provider.Provider], error) {
	row := r.db.getExec().QueryRow(
		ctx,
		`INSERT INTO providers (infra_id, provider_type_id, name, values)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, created_at, updated_at`,
		infraID,
		p.Type.ID,
		p.Name,
		valuesBytes(p.Values),
	)
	var result meta.WithMeta[provider.Provider]
	if err := row.Scan(&p.ID, &result.CreatedAt, &result.UpdatedAt); err != nil {
		if dupErr := mapProviderDuplicate(err, p, infraID); dupErr != nil {
			return result, dupErr
		}
		return result, err
	}
	result.SetLink("Infra", meta.Link{ID: infraID})
	return result.WithObj(p), nil
}

func (r *ProviderRepository) Update(
	ctx context.Context,
	p provider.Provider,
	fields ...repository.ProviderField,
) error {
	if len(fields) == 0 {
		fields = repository.AllProviderUpdateFields
	}
	setSQL, values, err := providerFieldResolver.getSQL(p, fields)
	if err != nil {
		return err
	}
	values = append([]any{p.ID}, values...)
	cmdTag, err := r.db.getExec().Exec(
		ctx,
		fmt.Sprintf("UPDATE providers SET %s, updated_at = DEFAULT WHERE id = $1", setSQL),
		values...,
	)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *ProviderRepository) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	scopes, err := r.scopesUsingProvider(ctx, id)
	if err != nil {
		return meta.DeletePreviewImpact{}, err
	}
	preventingDeletion := []meta.DeletePreviewEntity{}
	if len(scopes) > 0 {
		preventingDeletion = append(preventingDeletion, meta.DeletePreviewEntity{
			Entity: meta.EntityTypeInfraScope, Items: scopes,
		})
	}
	cascadeDeleted := []meta.DeletePreviewEntity{}
	if err := appendDeletePreviewEntity(
		ctx,
		r.db,
		&cascadeDeleted,
		meta.EntityTypeBlock,
		`WITH RECURSIVE dependent_blocks(id) AS (
			SELECT dr.src_block_id
			FROM dynamic_relations dr
			WHERE dr.type = $1
			  AND dr.dst_provider_id = $2
			  AND dr.src_block_id IS NOT NULL
			UNION
			SELECT dr.src_block_id
			FROM dynamic_relations dr
			INNER JOIN dependent_blocks db ON dr.dst_block_id = db.id
			WHERE dr.type = $3
			  AND dr.src_block_id IS NOT NULL
		)
		SELECT b.id, b.name
		FROM blocks b
		INNER JOIN dependent_blocks db ON db.id = b.id
		ORDER BY b.name, b.id`,
		dynamicRelationBlockProvider,
		id,
		dynamicRelationBlockBlock,
	); err != nil {
		return meta.DeletePreviewImpact{}, err
	}
	return meta.NewDeletePreviewImpact(preventingDeletion, cascadeDeleted), nil
}

func (r *ProviderRepository) Delete(ctx context.Context, id int64) error {
	scopes, err := r.scopesUsingProvider(ctx, id)
	if err != nil {
		return err
	}
	if len(scopes) > 0 {
		return meta.NewDeletionBlockedError(fmt.Sprintf(
			"provider is still referenced by state in scope %q; destroy its remaining resources before deleting it",
			scopes[0].Name,
		))
	}
	if err := deleteBlocksDependingOnProvider(ctx, r.db, id); err != nil {
		return err
	}
	cmdTag, err := r.db.getExec().Exec(ctx, "DELETE FROM providers WHERE id = $1", id)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *ProviderRepository) scopesUsingProvider(ctx context.Context, id int64) ([]meta.Link, error) {
	return deletePreviewLinks(ctx, r.db,
		`SELECT s.id, s.name
		 FROM infra_scopes s
		 INNER JOIN providers p ON p.infra_id = s.infra_id
		 WHERE p.id = $1 AND EXISTS (
			SELECT 1 FROM jsonb_path_query(s.state, '$.resources[*].provider') AS ref(address)
			WHERE starts_with(ref.address #>> '{}', 'provider[')
			  AND right(ref.address #>> '{}', length(p.name) + 2) = '].' || p.name
		 )
		 ORDER BY s.name, s.id`, id,
	)
}

func (r *ProviderRepository) Exist(
	ctx context.Context,
	ids mapset.Set[int64],
	opts ...repository.QueryOption,
) (mapset.Set[int64], error) {
	return existingIDs(ctx, r.db, "providers", "p", ids, opts...)
}

func scanProvider(row scannable, includeDetails bool) (meta.WithMeta[provider.Provider], error) {
	var (
		p          provider.Provider
		infraID    int64
		infraName  string
		valuesJSON []byte
		schemaJSON []byte
		lockedBy   *int64
		createdAt  time.Time
		updatedAt  time.Time
	)
	fields := []any{
		&p.ID,
		&infraID,
		&infraName,
		&p.Name,
	}
	if includeDetails {
		fields = append(fields, &valuesJSON)
	}
	fields = append(fields,
		&createdAt,
		&updatedAt,
		&p.Type.ID,
		&p.Type.Name,
	)
	if includeDetails {
		fields = append(
			fields,
			&p.Type.Link,
			&p.Type.Version,
			&schemaJSON,
			&p.Type.SecretOverrides,
			&lockedBy,
		)
	}
	if err := row.Scan(fields...); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return meta.WithMeta[provider.Provider]{}, repository.ErrNotFound
		}
		return meta.WithMeta[provider.Provider]{}, err
	}
	if includeDetails {
		if len(valuesJSON) == 0 {
			p.Values = json.RawMessage("{}")
		} else {
			p.Values = valuesJSON
		}
		if len(schemaJSON) == 0 {
			p.Type.Schema = provider.EmptyProviderSchema
		} else if err := json.Unmarshal(schemaJSON, &p.Type.Schema); err != nil {
			return meta.WithMeta[provider.Provider]{}, err
		}
	}
	return meta.NewMeta(
		p,
		createdAt,
		updatedAt,
		meta.RelatedField{FieldName: "Infra", ID: infraID, DisplayName: infraName},
	), nil
}

func valuesBytes(v json.RawMessage) []byte {
	if len(v) == 0 {
		return []byte("{}")
	}
	return v
}

func mapProviderDuplicate(err error, p provider.Provider, infraID int64) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		return nil
	}
	if pgErr.ConstraintName == "providers_infra_name_uniq" {
		return meta.NewDuplicateFieldError("Provider", map[string]string{
			"InfraID": strconv.FormatInt(infraID, 10),
			"Name":    p.Name,
		})
	}
	return nil
}
