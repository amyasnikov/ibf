package db

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"time"

	mapset "github.com/deckarep/golang-set/v2"
	"github.com/jackc/pgx/v5"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/sm"

	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/domain/provider"
	"github.com/amyasnikov/ibf/internal/ports/repository"
)

// providerBatchSize is the most providers one bulk statement handles.
const providerBatchSize = 1000

// syncDeleteScopeBlockersSelect lists the scopes that keep providers $1 through their state or as their default.
const syncDeleteScopeBlockersSelect = `SELECT ref.provider_id, s.id, s.name
 FROM (
     SELECT provider_id, scope_id FROM infra_scope_providers WHERE provider_id = ANY($1)
     UNION
     SELECT default_provider_id, id FROM infra_scopes WHERE default_provider_id = ANY($1)
 ) AS ref
 INNER JOIN infra_scopes s ON s.id = ref.scope_id
 ORDER BY s.name, s.id`

// syncDeleteBlockBlockersSelect lists the blocks of relation type $1 that use providers $2.
const syncDeleteBlockBlockersSelect = `SELECT dr.dst_provider_id, b.id, b.name
 FROM dynamic_relations dr
 INNER JOIN blocks b ON b.id = dr.src_block_id
 WHERE dr.type = $1 AND dr.dst_provider_id = ANY($2)
 ORDER BY b.name, b.id`

type ProviderRepository struct {
	db *connProxy
}

const providerDetailSelect = `SELECT p.id, p.infra_id, i.name, p.name, p.managed_by_sync, p.values, pt.default_values, p.created_at, p.updated_at,
        pt.id, pt.name, pt.link, pt.version, pt.schema, pt.secret_overrides, pt.locked_by_job_id, pt.sync_rule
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
			"p.managed_by_sync",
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

func (r *ProviderRepository) GetProvidersMissingValues(
	ctx context.Context,
	providerTypeID int64,
	valueKeys []string,
	limit int,
) ([]meta.Link, error) {
	rows, err := r.db.getExec().Query(ctx, `
		SELECT p.id, p.name
		FROM providers p
		WHERE p.provider_type_id = $1
		  AND EXISTS (
		      SELECT 1 FROM unnest($2::text[]) AS required(field)
		      WHERE NOT (p.values ? required.field)
		  )
		ORDER BY p.id
		LIMIT $3`, providerTypeID, valueKeys, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	links := []meta.Link{}
	for rows.Next() {
		var link meta.Link
		if err := rows.Scan(&link.ID, &link.Name); err != nil {
			return nil, err
		}
		links = append(links, link)
	}
	return links, rows.Err()
}

func (r *ProviderRepository) Create(
	ctx context.Context,
	infraID int64,
	p provider.Provider,
) (meta.WithMeta[provider.Provider], error) {
	if p.Values == nil {
		p.Values = map[string]any{}
	}
	encodedValues, err := providerValuesBytes(p.Values)
	if err != nil {
		return meta.WithMeta[provider.Provider]{}, err
	}
	row := r.db.getExec().QueryRow(
		ctx,
		`INSERT INTO providers (infra_id, provider_type_id, name, values, managed_by_sync)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (infra_id, name) DO NOTHING
		 RETURNING id, created_at, updated_at`,
		infraID,
		p.Type.ID,
		p.Name,
		encodedValues,
		p.ManagedBySync,
	)
	var result meta.WithMeta[provider.Provider]
	if err := row.Scan(&p.ID, &result.CreatedAt, &result.UpdatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return result, duplicateProviderName(p, infraID)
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

func (r *ProviderRepository) BulkCreate(
	ctx context.Context,
	infraID int64,
	providers []provider.Provider,
) (mapset.Set[string], error) {
	created := mapset.NewSetWithSize[string](len(providers))
	for batch := range slices.Chunk(providers, providerBatchSize) {
		data, err := bulkProviderData(batch)
		if err != nil {
			return nil, err
		}
		rows, err := r.db.getExec().Query(ctx, `
			INSERT INTO providers (infra_id, provider_type_id, name, values, managed_by_sync)
			SELECT $1, input.type_id, input.name, input.vals, input.managed
			FROM jsonb_to_recordset($2::jsonb) AS input(type_id bigint, name text, vals jsonb, managed boolean)
			ON CONFLICT (infra_id, name) DO NOTHING
			RETURNING name`, infraID, data,
		)
		if err != nil {
			return nil, err
		}
		names, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return nil, err
		}
		created.Append(names...)
	}
	return created, nil
}

func (r *ProviderRepository) LockManagedBySync(
	ctx context.Context,
	providerTypeID int64,
	ids []int64,
) (mapset.Set[int64], error) {
	// Row locks live in the rows themselves, so one statement can lock any number of them.
	rows, err := r.db.getExec().Query(ctx, `
		SELECT id FROM providers
		WHERE id = ANY($1) AND provider_type_id = $2 AND managed_by_sync
		ORDER BY id
		FOR UPDATE`, ids, providerTypeID,
	)
	if err != nil {
		return nil, err
	}
	locked, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return nil, err
	}
	return mapset.NewSet(locked...), nil
}

func (r *ProviderRepository) BulkUpdateSyncValues(ctx context.Context, providers []provider.Provider) (int, error) {
	var changed int
	for batch := range slices.Chunk(providers, providerBatchSize) {
		data, err := bulkProviderData(batch)
		if err != nil {
			return 0, err
		}
		tag, err := r.db.getExec().Exec(ctx, `
			UPDATE providers AS p SET values = input.vals, updated_at = DEFAULT
			FROM jsonb_to_recordset($1::jsonb) AS input(id bigint, vals jsonb)
			WHERE p.id = input.id AND p.values IS DISTINCT FROM input.vals`, data,
		)
		if err != nil {
			return 0, err
		}
		changed += int(tag.RowsAffected())
	}
	return changed, nil
}

func (r *ProviderRepository) ClearManagedBySync(ctx context.Context, providerTypeID int64) error {
	_, err := r.db.getExec().Exec(ctx, `
		UPDATE providers SET managed_by_sync = FALSE, updated_at = DEFAULT
		WHERE provider_type_id = $1 AND managed_by_sync`, providerTypeID,
	)
	return err
}

func (r *ProviderRepository) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	preventingDeletion := []meta.DeletePreviewEntity{}
	if err := appendDeletePreviewEntity(
		ctx,
		r.db,
		&preventingDeletion,
		meta.EntityTypeInfraScope,
		`SELECT s.id, s.name FROM infra_scopes s
		 WHERE s.id IN (SELECT scope_id FROM infra_scope_providers WHERE provider_id = $1)
		 ORDER BY s.name, s.id`,
		id,
	); err != nil {
		return meta.DeletePreviewImpact{}, err
	}
	if err := appendDeletePreviewEntity(
		ctx,
		r.db,
		&preventingDeletion,
		meta.EntityTypeBlock,
		`SELECT b.id, b.name
		 FROM dynamic_relations dr
		 INNER JOIN blocks b ON b.id = dr.src_block_id
		 WHERE dr.type = $1
		   AND dr.dst_provider_id = $2
		 ORDER BY b.name, b.id`,
		dynamicRelationBlockProvider,
		id,
	); err != nil {
		return meta.DeletePreviewImpact{}, err
	}
	return meta.NewDeletePreviewImpact(preventingDeletion, nil), nil
}

func (r *ProviderRepository) GetSyncDeletePreviews(
	ctx context.Context,
	ids []int64,
) (map[int64]meta.DeletePreviewImpact, error) {
	blockers := map[int64][]meta.DeletePreviewEntity{}
	for batch := range slices.Chunk(ids, providerBatchSize) {
		rows, err := r.db.getExec().Query(ctx, syncDeleteScopeBlockersSelect, batch)
		if err != nil {
			return nil, err
		}
		scopes, err := collectLinksByID(rows)
		if err != nil {
			return nil, err
		}
		rows, err = r.db.getExec().Query(ctx, syncDeleteBlockBlockersSelect, dynamicRelationBlockProvider, batch)
		if err != nil {
			return nil, err
		}
		blocks, err := collectLinksByID(rows)
		if err != nil {
			return nil, err
		}
		for id, links := range scopes {
			blockers[id] = append(
				blockers[id],
				meta.DeletePreviewEntity{Entity: meta.EntityTypeInfraScope, Items: links},
			)
		}
		for id, links := range blocks {
			blockers[id] = append(blockers[id], meta.DeletePreviewEntity{Entity: meta.EntityTypeBlock, Items: links})
		}
	}
	previews := make(map[int64]meta.DeletePreviewImpact, len(blockers))
	for id, entities := range blockers {
		previews[id] = meta.NewDeletePreviewImpact(entities, nil)
	}
	return previews, nil
}

func (r *ProviderRepository) LockForUpdate(ctx context.Context, id int64) error {
	var lockedID int64
	err := r.db.getExec().QueryRow(ctx, "SELECT id FROM providers WHERE id = $1 FOR UPDATE", id).Scan(&lockedID)
	if errors.Is(err, pgx.ErrNoRows) {
		return repository.ErrNotFound
	}
	return err
}

func (r *ProviderRepository) Delete(ctx context.Context, id int64) error {
	return r.BulkDelete(ctx, []int64{id})
}

func (r *ProviderRepository) BulkDelete(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	// report usage by a scope state or a block on the delete itself rather than at commit
	if _, err := r.db.getExec().
		Exec(ctx, `SET CONSTRAINTS
			infra_scope_providers_provider_id_fkey,
			dynamic_relations_dst_provider_id_fkey
			IMMEDIATE`); err != nil {
		return err
	}
	for batch := range slices.Chunk(ids, providerBatchSize) {
		cmdTag, err := r.db.getExec().Exec(ctx, "DELETE FROM providers WHERE id = ANY($1)", batch)
		if err != nil {
			if deletionBlockedErr := mapDeletionBlocked(err); deletionBlockedErr != nil {
				return deletionBlockedErr
			}
			return err
		}
		if cmdTag.RowsAffected() != int64(len(batch)) {
			return repository.ErrNotFound
		}
	}
	return nil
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
		p            provider.Provider
		infraID      int64
		infraName    string
		valuesJSON   []byte
		defaultsJSON []byte
		schemaJSON   []byte
		lockedBy     *int64
		createdAt    time.Time
		updatedAt    time.Time
	)
	fields := []any{
		&p.ID,
		&infraID,
		&infraName,
		&p.Name,
		&p.ManagedBySync,
	}
	if includeDetails {
		fields = append(fields, &valuesJSON, &defaultsJSON)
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
			&p.Type.SyncRule,
		)
	}
	if err := row.Scan(fields...); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return meta.WithMeta[provider.Provider]{}, repository.ErrNotFound
		}
		return meta.WithMeta[provider.Provider]{}, err
	}
	if includeDetails {
		var err error
		p.Values, err = decodeValueObject(valuesJSON, "provider values")
		if err != nil {
			return meta.WithMeta[provider.Provider]{}, err
		}
		p.Type.DefaultValues, err = decodeValueObject(defaultsJSON, "provider type default values")
		if err != nil {
			return meta.WithMeta[provider.Provider]{}, err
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

func valuesBytes(value json.RawMessage) []byte {
	if len(value) == 0 {
		return []byte("{}")
	}
	return value
}

// bulkProviderRow is a provider in the JSON that bulk statements read with jsonb_to_recordset.
type bulkProviderRow struct {
	ID      int64           `json:"id"`
	TypeID  int64           `json:"type_id"`
	Name    string          `json:"name"`
	Values  json.RawMessage `json:"vals"`
	Managed bool            `json:"managed"`
}

func bulkProviderData(providers []provider.Provider) ([]byte, error) {
	rows := make([]bulkProviderRow, len(providers))
	for i := range providers {
		p := &providers[i]
		values, err := providerValuesBytes(p.Values)
		if err != nil {
			return nil, err
		}
		rows[i] = bulkProviderRow{ID: p.ID, TypeID: p.Type.ID, Name: p.Name, Values: values, Managed: p.ManagedBySync}
	}
	return json.Marshal(rows)
}

func providerValuesBytes(values map[string]any) ([]byte, error) {
	if values == nil {
		values = map[string]any{}
	}
	encoded, err := json.Marshal(values)
	if err != nil {
		return nil, fmt.Errorf("encode provider values: %w", err)
	}
	return encoded, nil
}

func decodeValueObject(data []byte, field string) (map[string]any, error) {
	if len(data) == 0 {
		return map[string]any{}, nil
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var values map[string]any
	if err := decoder.Decode(&values); err != nil {
		return nil, fmt.Errorf("decode %s as object: %w", field, err)
	}
	if values == nil {
		return nil, fmt.Errorf("decode %s as object: expected object", field)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("decode %s as object: multiple JSON values", field)
	}
	return values, nil
}

func duplicateProviderName(p provider.Provider, infraID int64) error {
	return meta.NewDuplicateFieldError("Provider", map[string]string{
		"InfraID": strconv.FormatInt(infraID, 10),
		"Name":    p.Name,
	})
}
