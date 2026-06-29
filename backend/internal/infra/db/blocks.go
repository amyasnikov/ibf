package db

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	mapset "github.com/deckarep/golang-set/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/sm"

	domblock "github.com/amyasnikov/iacinator/internal/domain/block"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type BlockRepository struct {
	db *connProxy
}

func (r *BlockRepository) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(
		sm.Columns(psql.F("count", psql.Raw("*"))),
		sm.From("blocks AS b"),
	)
	applyFiltersAndSearch(q, spec, "b")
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

func (r *BlockRepository) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[domblock.Block]], error) {
	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(
		sm.Columns(
			"b.id",
			"b.name",
			"b.values",
			"b.status",
			"b.requires_validation",
			"b.created_at",
			"b.updated_at",
			"it.id",
			"it.name",
			"bt.id",
			"bt.name",
		),
		sm.From("blocks AS b"),
		sm.InnerJoin("infra_tenants AS it").On(psql.Quote("b", "tenant_id").EQ(psql.Quote("it", "id"))),
		sm.InnerJoin("block_templates AS bt").On(psql.Quote("b", "block_template_id").EQ(psql.Quote("bt", "id"))),
	)
	applyFiltersAndSearch(q, spec, "b")
	applyOrder(q, spec.OrderBy, "name", "b")
	applyPagination(q, spec.Page, spec.PageSize)
	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return repository.PaginatedList[meta.WithMeta[domblock.Block]]{}, err
	}
	rows, err := r.db.getExec().Query(ctx, query, args...)
	if err != nil {
		return repository.PaginatedList[meta.WithMeta[domblock.Block]]{}, err
	}
	defer rows.Close()

	items := []meta.WithMeta[domblock.Block]{}
	for rows.Next() {
		item, err := scanBlockListItem(rows)
		if err != nil {
			return repository.PaginatedList[meta.WithMeta[domblock.Block]]{}, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return repository.PaginatedList[meta.WithMeta[domblock.Block]]{}, err
	}
	return repository.PaginatedList[meta.WithMeta[domblock.Block]]{
		Page:     spec.Page,
		PageSize: spec.PageSize,
		Items:    items,
	}, nil
}

func (r *BlockRepository) GetByID(ctx context.Context, id int64) (meta.WithMeta[domblock.Block], error) {
	row := r.db.getExec().QueryRow(
		ctx,
		`SELECT b.id, b.name, b.values, b.status, b.requires_validation, b.created_at, b.updated_at,
		        it.id, it.name, it.deduplicator, i.dedup_is_suffix,
		        bt.id, bt.infra_id, bi.name, bt.name, bt.form_fields,
		        bt.validator_type, bt.validator_data_source, vds.name, bt.validator_path, vf.id, vf.data,
		        bt.validator_context, bt.iac_data_source_id, ds.name, bt.iac_path
		 FROM blocks b
		 INNER JOIN infra_tenants it ON b.tenant_id = it.id
		 INNER JOIN infras i ON it.infra_id = i.id
		 INNER JOIN block_templates bt ON b.block_template_id = bt.id
		 INNER JOIN infras bi ON bt.infra_id = bi.id
		 INNER JOIN data_sources ds ON bt.iac_data_source_id = ds.id
		 LEFT JOIN data_sources vds ON bt.validator_data_source = vds.id
		 LEFT JOIN data_files vf ON bt.validator_data_source = vf.data_source_id AND bt.validator_path = vf.path
		 WHERE b.id = $1`,
		id,
	)
	return scanBlockDetail(row)
}

func (r *BlockRepository) Exist(
	ctx context.Context,
	ids mapset.Set[int64],
	opts ...repository.QueryOption,
) (mapset.Set[int64], error) {
	return existingIDs(ctx, r.db, "blocks", "b", ids, opts...)
}

func (r *BlockRepository) FindCircularDependencies(
	ctx context.Context,
	tenantID int64,
	sourceID int64,
	targetIDs mapset.Set[int64],
) (mapset.Set[int64], error) {
	return findCircularDynamicRelations(
		ctx,
		r.db,
		dynamicRelationGraphBlock,
		tenantID,
		sourceID,
		targetIDs,
		dynamicRelationBlockBlock,
		"src_block_id",
		"dst_block_id",
	)
}

func (r *BlockRepository) Create(
	ctx context.Context,
	tenantID int64,
	b domblock.Block,
) (meta.WithMeta[domblock.Block], error) {
	values, err := blockValuesBytes(b.Values)
	if err != nil {
		return meta.WithMeta[domblock.Block]{}, err
	}
	if b.Status == "" {
		b.Status = domblock.BlockStatusNew
	}
	row := r.db.getExec().QueryRow(
		ctx,
		`INSERT INTO blocks (tenant_id, block_template_id, name, values, status, requires_validation)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, created_at, updated_at`,
		tenantID,
		b.Template.ID,
		b.Name,
		values,
		string(b.Status),
		b.RequiresValidation,
	)
	var result meta.WithMeta[domblock.Block]
	if err := row.Scan(&b.ID, &result.CreatedAt, &result.UpdatedAt); err != nil {
		if dupErr := mapBlockDuplicate(err, b, tenantID); dupErr != nil {
			return result, dupErr
		}
		return result, err
	}
	if err := replaceBlockDynamicRelations(ctx, r.db, b); err != nil {
		return meta.WithMeta[domblock.Block]{}, err
	}
	return result.WithObj(b), nil
}

func (r *BlockRepository) Update(
	ctx context.Context,
	tenantID int64,
	b domblock.Block,
	fields ...repository.BlockField,
) error {
	if len(fields) == 0 {
		fields = repository.AllBlockUpdateFields
	}
	setSQL, args, err := blockFieldResolver.getSQL(b, fields)
	if err != nil {
		return err
	}
	args = append([]any{b.ID}, args...)
	cmdTag, err := r.db.getExec().Exec(
		ctx,
		fmt.Sprintf("UPDATE blocks SET %s, updated_at = DEFAULT WHERE id = $1", setSQL),
		args...,
	)
	if err != nil {
		if dupErr := mapBlockDuplicate(err, b, tenantID); dupErr != nil {
			return dupErr
		}
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return replaceBlockDynamicRelations(ctx, r.db, b)
}

func (r *BlockRepository) BulkUpdate(
	ctx context.Context,
	blocks []domblock.Block,
	fields ...repository.BlockField,
) error {
	if len(blocks) == 0 || len(fields) == 0 {
		return nil
	}
	rows, err := bulkBlockUpdateRows(blocks, fields)
	if err != nil {
		return err
	}
	data, err := json.Marshal(rows)
	if err != nil {
		return err
	}

	sets := make([]string, 0, len(fields)+1)
	declarations := []string{"id bigint"}
	for _, field := range fields {
		column, pgType, err := bulkBlockUpdateColumn(field)
		if err != nil {
			return err
		}
		quoted := quoteIdent(column)
		sets = append(sets, fmt.Sprintf("%s = bulk.%s", quoted, quoted))
		declarations = append(declarations, fmt.Sprintf("%s %s", quoted, pgType))
	}
	sets = append(sets, "updated_at = DEFAULT")

	cmdTag, err := r.db.getExec().Exec(
		ctx,
		fmt.Sprintf(
			`UPDATE blocks AS b
			 SET %s
			 FROM jsonb_to_recordset($1::jsonb) AS bulk(%s)
			 WHERE b.id = bulk.id`,
			strings.Join(sets, ", "),
			strings.Join(declarations, ", "),
		),
		data,
	)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() != int64(len(blocks)) {
		return repository.ErrNotFound
	}
	if !blockFieldsContain(fields, repository.BlockFieldValues) {
		return nil
	}
	for i := range blocks {
		fullBlock, err := r.GetByID(ctx, blocks[i].ID)
		if err != nil {
			return err
		}
		fullBlock.Obj.Values = blocks[i].Values
		if err := replaceBlockDynamicRelations(ctx, r.db, fullBlock.Obj); err != nil {
			return err
		}
	}
	return nil
}

func (r *BlockRepository) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	cascadeDeleted := []meta.DeletePreviewEntity{}
	if err := appendDeletePreviewEntity(
		ctx,
		r.db,
		&cascadeDeleted,
		meta.EntityTypeBlock,
		`WITH RECURSIVE dependent_blocks(id) AS (
			SELECT $1::bigint
			UNION
			SELECT dr.src_block_id
			FROM dynamic_relations dr
			INNER JOIN dependent_blocks db ON dr.dst_block_id = db.id
			WHERE dr.type = $2
			  AND dr.src_block_id IS NOT NULL
		)
		SELECT b.id, b.name
		FROM blocks b
		INNER JOIN dependent_blocks db ON db.id = b.id
		WHERE b.id <> $1
		ORDER BY b.name, b.id`,
		id,
		dynamicRelationBlockBlock,
	); err != nil {
		return meta.DeletePreviewImpact{}, err
	}
	return meta.NewDeletePreviewImpact(nil, cascadeDeleted), nil
}

func (r *BlockRepository) Delete(ctx context.Context, id int64) error {
	rowsAffected, err := deleteBlockAndDynamicDependents(ctx, r.db, id)
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func scanBlockListItem(row scannable) (meta.WithMeta[domblock.Block], error) {
	var (
		b          domblock.Block
		valuesJSON []byte
		status     string
		createdAt  time.Time
		updatedAt  time.Time
	)
	if err := row.Scan(
		&b.ID,
		&b.Name,
		&valuesJSON,
		&status,
		&b.RequiresValidation,
		&createdAt,
		&updatedAt,
		&b.Tenant.ID,
		&b.Tenant.Name,
		&b.Template.ID,
		&b.Template.Name,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return meta.WithMeta[domblock.Block]{}, repository.ErrNotFound
		}
		return meta.WithMeta[domblock.Block]{}, err
	}
	values, err := decodeBlockValues(valuesJSON)
	if err != nil {
		return meta.WithMeta[domblock.Block]{}, err
	}
	b.Values = values
	b.Status = domblock.BlockStatus(status)
	return meta.NewMeta(b, createdAt, updatedAt), nil
}

func scanBlockDetail(row scannable) (meta.WithMeta[domblock.Block], error) {
	var (
		b          domblock.Block
		valuesJSON []byte
		status     string
		createdAt  time.Time
		updatedAt  time.Time
		tmpl       scannedBlockTemplate
	)
	if err := row.Scan(
		&b.ID,
		&b.Name,
		&valuesJSON,
		&status,
		&b.RequiresValidation,
		&createdAt,
		&updatedAt,
		&b.Tenant.ID,
		&b.Tenant.Name,
		&b.Tenant.Deduplicator,
		&b.Tenant.DedupIsSuffix,
		&tmpl.template.ID,
		&tmpl.infraID,
		&tmpl.infraName,
		&tmpl.template.Name,
		&tmpl.formFieldsJSON,
		&tmpl.validatorType,
		&tmpl.validatorDataSourceID,
		&tmpl.validatorDataSourceName,
		&tmpl.validatorPath,
		&tmpl.validatorFileID,
		&tmpl.validatorFileData,
		&tmpl.validationContextJSON,
		&tmpl.dataSourceID,
		&tmpl.dataSourceName,
		&tmpl.template.Module.Path,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return meta.WithMeta[domblock.Block]{}, repository.ErrNotFound
		}
		return meta.WithMeta[domblock.Block]{}, err
	}
	values, err := decodeBlockValues(valuesJSON)
	if err != nil {
		return meta.WithMeta[domblock.Block]{}, err
	}
	templateMeta, err := tmpl.toMeta()
	if err != nil {
		return meta.WithMeta[domblock.Block]{}, err
	}
	b.Values = values
	b.Status = domblock.BlockStatus(status)
	b.Template = templateMeta.Obj
	return meta.NewMeta(b, createdAt, updatedAt), nil
}

func blockValuesBytes(values map[string]any) ([]byte, error) {
	if values == nil {
		return []byte("{}"), nil
	}
	data, err := json.Marshal(values)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return []byte("{}"), nil
	}
	return data, nil
}

func decodeBlockValues(data []byte) (map[string]any, error) {
	if len(data) == 0 {
		return map[string]any{}, nil
	}
	var values map[string]any
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&values); err != nil {
		return nil, err
	}
	if values == nil {
		return map[string]any{}, nil
	}
	return values, nil
}

func replaceBlockDynamicRelations(ctx context.Context, db *connProxy, b domblock.Block) error {
	relations := []dynamicRelationRow{}
	for field := range b.GetBoundRelationFields() {
		if !field.ValueFilled {
			continue
		}
		id, err := relationValueID(field.Value)
		if err != nil {
			return fmt.Errorf("invalid relation value for %s: %w", field.Field.GetName(), err)
		}
		switch field.Field.GetType() {
		case domblock.FieldTypeProvider:
			relations = append(relations, dynamicRelationRow{
				relationType: dynamicRelationBlockProvider,
				target:       dynamicProvider(id),
			})
		case domblock.FieldTypeBlock:
			relations = append(relations, dynamicRelationRow{
				relationType: dynamicRelationBlockBlock,
				target:       dynamicBlock(id),
			})
		}
	}
	return replaceDynamicRelations(ctx, db, dynamicBlock(b.ID), relations)
}

func bulkBlockUpdateRows(blocks []domblock.Block, fields []repository.BlockField) ([]map[string]any, error) {
	rows := make([]map[string]any, 0, len(blocks))
	for i := range blocks {
		if blocks[i].ID == 0 {
			return nil, errors.New("bulk update blocks: missing id")
		}
		row := map[string]any{"id": blocks[i].ID}
		for _, field := range fields {
			value, err := bulkBlockUpdateValue(&blocks[i], field)
			if err != nil {
				return nil, err
			}
			row[string(field)] = value
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func bulkBlockUpdateValue(b *domblock.Block, field repository.BlockField) (any, error) {
	switch field {
	case repository.BlockFieldName:
		return b.Name, nil
	case repository.BlockFieldValues:
		if b.Values == nil {
			return map[string]any{}, nil
		}
		return b.Values, nil
	case repository.BlockFieldStatus:
		return string(b.Status), nil
	case repository.BlockFieldRequiresValidation:
		return b.RequiresValidation, nil
	default:
		return nil, fmt.Errorf("cannot bulk update block field %s", field)
	}
}

func bulkBlockUpdateColumn(field repository.BlockField) (string, string, error) {
	switch field {
	case repository.BlockFieldName:
		return string(field), "text", nil
	case repository.BlockFieldValues:
		return string(field), "jsonb", nil
	case repository.BlockFieldStatus:
		return string(field), "text", nil
	case repository.BlockFieldRequiresValidation:
		return string(field), "boolean", nil
	default:
		return "", "", fmt.Errorf("cannot bulk update block field %s", field)
	}
}

func blockFieldsContain(fields []repository.BlockField, target repository.BlockField) bool {
	for _, field := range fields {
		if field == target {
			return true
		}
	}
	return false
}

func quoteIdent(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}

func relationValueID(value any) (int64, error) {
	switch v := value.(type) {
	case int64:
		if v > 0 {
			return v, nil
		}
	case int:
		if v > 0 {
			return int64(v), nil
		}
	case json.Number:
		id, err := v.Int64()
		if err == nil && id > 0 {
			return id, nil
		}
	case float64:
		id := int64(v)
		if v == float64(id) && id > 0 {
			return id, nil
		}
	}
	return 0, fmt.Errorf("value must be a positive integer")
}

func mapBlockDuplicate(err error, b domblock.Block, tenantID int64) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		return nil
	}
	if pgErr.ConstraintName == "blocks_tenant_name_uniq" {
		return meta.NewDuplicateFieldError("Block", map[string]string{
			"TenantID": strconv.FormatInt(tenantID, 10),
			"Name":     b.Name,
		})
	}
	return nil
}
