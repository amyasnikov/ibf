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

	domblock "github.com/amyasnikov/iacinator/internal/domain/block"
	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	svcblock "github.com/amyasnikov/iacinator/internal/service/block"
)

type BlockTemplateRepository struct {
	db *connProxy
}

func (r *BlockTemplateRepository) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(
		sm.Columns(psql.F("count", psql.Raw("*"))),
		sm.From("block_templates AS bt"),
	)
	applyFiltersAndSearch(q, spec, "bt")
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

func (r *BlockTemplateRepository) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[domblock.BlockTemplate]], error) {
	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(
		sm.Columns(
			"bt.id",
			"bt.infra_id",
			"i.name",
			"bt.name",
			"bt.validator_type",
			"bt.validator_data_source",
			"vds.name",
			"bt.validator_path",
			"vf.id",
			"bt.iac_data_source_id",
			"ds.name",
			"bt.iac_path",
			"bt.created_at",
			"bt.updated_at",
		),
		sm.From("block_templates AS bt"),
		sm.InnerJoin("infras AS i").On(psql.Quote("bt", "infra_id").EQ(psql.Quote("i", "id"))),
		sm.InnerJoin("data_sources AS ds").On(psql.Quote("bt", "iac_data_source_id").EQ(psql.Quote("ds", "id"))),
		sm.LeftJoin("data_sources AS vds").On(psql.Quote("bt", "validator_data_source").EQ(psql.Quote("vds", "id"))),
		sm.LeftJoin("data_files AS vf").On(
			psql.And(
				psql.Quote("bt", "validator_data_source").EQ(psql.Quote("vf", "data_source_id")),
				psql.Quote("bt", "validator_path").EQ(psql.Quote("vf", "path")),
			),
		),
	)
	applyFiltersAndSearch(q, spec, "bt")
	applyOrder(q, spec.OrderBy, "name", "bt")
	applyPagination(q, spec.Page, spec.PageSize)
	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return repository.PaginatedList[meta.WithMeta[domblock.BlockTemplate]]{}, err
	}
	rows, err := r.db.getExec().Query(ctx, query, args...)
	if err != nil {
		return repository.PaginatedList[meta.WithMeta[domblock.BlockTemplate]]{}, err
	}
	defer rows.Close()

	items := []meta.WithMeta[domblock.BlockTemplate]{}
	for rows.Next() {
		item, err := scanBlockTemplateListItem(rows)
		if err != nil {
			return repository.PaginatedList[meta.WithMeta[domblock.BlockTemplate]]{}, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return repository.PaginatedList[meta.WithMeta[domblock.BlockTemplate]]{}, err
	}
	return repository.PaginatedList[meta.WithMeta[domblock.BlockTemplate]]{
		Page:     spec.Page,
		PageSize: spec.PageSize,
		Items:    items,
	}, nil
}

func (r *BlockTemplateRepository) GetByID(
	ctx context.Context,
	id int64,
) (meta.WithMeta[domblock.BlockTemplate], error) {
	row := r.db.getExec().QueryRow(
		ctx,
		`SELECT bt.id, bt.infra_id, i.name, bt.name, bt.form_fields,
		        bt.validator_type, bt.validator_data_source, vds.name, bt.validator_path, vf.id, vf.data, bt.validator_context,
		        bt.iac_data_source_id, ds.name, bt.iac_path, bt.created_at, bt.updated_at
		 FROM block_templates bt
		 INNER JOIN infras i ON bt.infra_id = i.id
		 INNER JOIN data_sources ds ON bt.iac_data_source_id = ds.id
		 LEFT JOIN data_sources vds ON bt.validator_data_source = vds.id
		 LEFT JOIN data_files vf ON bt.validator_data_source = vf.data_source_id AND bt.validator_path = vf.path
		 WHERE bt.id = $1`,
		id,
	)
	return scanBlockTemplateDetail(row)
}

func (r *BlockTemplateRepository) Exist(
	ctx context.Context,
	ids mapset.Set[int64],
	opts ...repository.QueryOption,
) (mapset.Set[int64], error) {
	return existingIDs(ctx, r.db, "block_templates", "bt", ids, opts...)
}

func (r *BlockTemplateRepository) FindCircularDependencies(
	ctx context.Context,
	infraID int64,
	sourceID int64,
	targetIDs mapset.Set[int64],
) (mapset.Set[int64], error) {
	return findCircularDynamicRelations(
		ctx,
		r.db,
		dynamicRelationGraphBlockTemplate,
		infraID,
		sourceID,
		targetIDs,
		dynamicRelationBlockTemplateBlockTemplate,
		"src_block_template_id",
		"dst_block_template_id",
	)
}

func (r *BlockTemplateRepository) Create(
	ctx context.Context,
	infraID int64,
	t domblock.BlockTemplate,
) (meta.WithMeta[domblock.BlockTemplate], error) {
	formFields, err := blockTemplateFieldsBytes(t.FormFields)
	if err != nil {
		return meta.WithMeta[domblock.BlockTemplate]{}, err
	}
	validatorType, validatorDataSourceID, validatorPath, validatorContext, err := blockTemplateValidatorValues(
		t.Validator,
	)
	if err != nil {
		return meta.WithMeta[domblock.BlockTemplate]{}, err
	}
	row := r.db.getExec().QueryRow(
		ctx,
		`INSERT INTO block_templates (
			infra_id,
			name,
			form_fields,
			validator_type,
			validator_data_source,
			validator_path,
			validator_context,
			iac_data_source_id,
			iac_path
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, created_at, updated_at`,
		infraID,
		t.Name,
		formFields,
		validatorType,
		validatorDataSourceID,
		validatorPath,
		validatorContext,
		t.Module.Source.ID,
		t.Module.Path,
	)
	var result meta.WithMeta[domblock.BlockTemplate]
	if err := row.Scan(&t.ID, &result.CreatedAt, &result.UpdatedAt); err != nil {
		if dupErr := mapBlockTemplateDuplicate(err, t, infraID); dupErr != nil {
			return result, dupErr
		}
		return result, err
	}
	if err := replaceBlockTemplateDynamicRelations(ctx, r.db, t); err != nil {
		return meta.WithMeta[domblock.BlockTemplate]{}, err
	}
	result = result.WithObj(t)
	result.SetLink("Infra", meta.Link{ID: infraID})
	return result, nil
}

func (r *BlockTemplateRepository) Update(
	ctx context.Context,
	infraID int64,
	t domblock.BlockTemplate,
	fields ...repository.BlockTemplateField,
) error {
	if len(fields) == 0 {
		fields = repository.AllBlockTemplateUpdateFields
	}
	formFields, err := blockTemplateFieldsBytes(t.FormFields)
	if err != nil {
		return err
	}
	validatorType, validatorDataSourceID, validatorPath, validatorContext, err := blockTemplateValidatorValues(
		t.Validator,
	)
	if err != nil {
		return err
	}
	update := blockTemplateUpdate{
		BlockTemplate:         t,
		FormFields:            formFields,
		ValidatorType:         validatorType,
		ValidatorDataSourceID: validatorDataSourceID,
		ValidatorPath:         validatorPath,
		ValidatorContext:      validatorContext,
	}
	setSQL, values := blockTemplateFieldResolver.getSQL(update, fields)
	values = append([]any{t.ID}, values...)
	cmdTag, err := r.db.getExec().Exec(
		ctx,
		fmt.Sprintf("UPDATE block_templates SET %s, updated_at = DEFAULT WHERE id = $1", setSQL),
		values...,
	)
	if err != nil {
		if dupErr := mapBlockTemplateDuplicate(err, t, infraID); dupErr != nil {
			return dupErr
		}
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	if fieldsContain(fields, repository.BlockTemplateFieldFormFields) {
		return replaceBlockTemplateDynamicRelations(ctx, r.db, t)
	}
	return nil
}

func (r *BlockTemplateRepository) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	cascadeDeleted := []meta.DeletePreviewEntity{}
	if err := appendDeletePreviewEntity(
		ctx,
		r.db,
		&cascadeDeleted,
		meta.EntityTypeBlockTemplate,
		`WITH RECURSIVE dependent_block_templates(id) AS (
			SELECT $1::bigint
			UNION
			SELECT dr.src_block_template_id
			FROM dynamic_relations dr
			INNER JOIN dependent_block_templates dbt ON dr.dst_block_template_id = dbt.id
			WHERE dr.type = $2
			  AND dr.src_block_template_id IS NOT NULL
		)
		SELECT bt.id, bt.name
		FROM block_templates bt
		INNER JOIN dependent_block_templates dbt ON dbt.id = bt.id
		WHERE bt.id <> $1
		ORDER BY bt.name, bt.id`,
		id,
		dynamicRelationBlockTemplateBlockTemplate,
	); err != nil {
		return meta.DeletePreviewImpact{}, err
	}
	if err := appendDeletePreviewEntity(
		ctx,
		r.db,
		&cascadeDeleted,
		meta.EntityTypeBlock,
		`WITH RECURSIVE dependent_block_templates(id) AS (
			SELECT $1::bigint
			UNION
			SELECT dr.src_block_template_id
			FROM dynamic_relations dr
			INNER JOIN dependent_block_templates dbt ON dr.dst_block_template_id = dbt.id
			WHERE dr.type = $2
			  AND dr.src_block_template_id IS NOT NULL
		)
		SELECT b.id, b.name
		FROM blocks b
		INNER JOIN dependent_block_templates dbt ON dbt.id = b.block_template_id
		ORDER BY b.name, b.id`,
		id,
		dynamicRelationBlockTemplateBlockTemplate,
	); err != nil {
		return meta.DeletePreviewImpact{}, err
	}
	return meta.NewDeletePreviewImpact(nil, cascadeDeleted), nil
}

func (r *BlockTemplateRepository) Delete(ctx context.Context, id int64) error {
	rowsAffected, err := deleteBlockTemplateAndDynamicDependents(ctx, r.db, id)
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return repository.ErrNotFound
	}
	return nil
}

type scannedBlockTemplate struct {
	template                domblock.BlockTemplate
	infraID                 int64
	infraName               string
	formFieldsJSON          []byte
	validatorType           string
	validatorDataSourceID   *int64
	validatorDataSourceName *string
	validatorPath           string
	validatorFileID         *int64
	validatorFileData       []byte
	validationContextJSON   []byte
	dataSourceID            int64
	dataSourceName          string
	createdAt               time.Time
	updatedAt               time.Time
}

func scanBlockTemplateListItem(row scannable) (meta.WithMeta[domblock.BlockTemplate], error) {
	var rec scannedBlockTemplate
	if err := row.Scan(
		&rec.template.ID,
		&rec.infraID,
		&rec.infraName,
		&rec.template.Name,
		&rec.validatorType,
		&rec.validatorDataSourceID,
		&rec.validatorDataSourceName,
		&rec.validatorPath,
		&rec.validatorFileID,
		&rec.dataSourceID,
		&rec.dataSourceName,
		&rec.template.Module.Path,
		&rec.createdAt,
		&rec.updatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return meta.WithMeta[domblock.BlockTemplate]{}, repository.ErrNotFound
		}
		return meta.WithMeta[domblock.BlockTemplate]{}, err
	}
	return rec.toListMeta()
}

func scanBlockTemplateDetail(row scannable) (meta.WithMeta[domblock.BlockTemplate], error) {
	var rec scannedBlockTemplate
	if err := row.Scan(
		&rec.template.ID,
		&rec.infraID,
		&rec.infraName,
		&rec.template.Name,
		&rec.formFieldsJSON,
		&rec.validatorType,
		&rec.validatorDataSourceID,
		&rec.validatorDataSourceName,
		&rec.validatorPath,
		&rec.validatorFileID,
		&rec.validatorFileData,
		&rec.validationContextJSON,
		&rec.dataSourceID,
		&rec.dataSourceName,
		&rec.template.Module.Path,
		&rec.createdAt,
		&rec.updatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return meta.WithMeta[domblock.BlockTemplate]{}, repository.ErrNotFound
		}
		return meta.WithMeta[domblock.BlockTemplate]{}, err
	}
	return rec.toMeta()
}

func (r scannedBlockTemplate) toMeta() (meta.WithMeta[domblock.BlockTemplate], error) {
	fields, err := svcblock.UnmarshalFields(r.formFieldsJSON)
	if err != nil {
		return meta.WithMeta[domblock.BlockTemplate]{}, err
	}
	r.template.FormFields = fields
	return r.toMetaWithTemplate()
}

func (r scannedBlockTemplate) toListMeta() (meta.WithMeta[domblock.BlockTemplate], error) {
	return r.toMetaWithTemplate()
}

func (r scannedBlockTemplate) toMetaWithTemplate() (meta.WithMeta[domblock.BlockTemplate], error) {
	validationContext, err := parseValidationContext(r.validationContextJSON)
	if err != nil {
		return meta.WithMeta[domblock.BlockTemplate]{}, err
	}
	r.template.Module.Source = datasource.GenericDataSource{
		ID:   r.dataSourceID,
		Name: r.dataSourceName,
	}
	if r.validatorType != "" {
		validator, err := r.toValidator(validationContext)
		if err != nil {
			return meta.WithMeta[domblock.BlockTemplate]{}, err
		}
		r.template.Validator = validator
	}
	result := meta.NewMeta(
		r.template,
		r.createdAt,
		r.updatedAt,
		meta.RelatedField{FieldName: "Infra", ID: r.infraID, DisplayName: r.infraName},
	)
	return result, nil
}

func (r scannedBlockTemplate) toValidator(validationContext map[string]any) (domblock.Validator, error) {
	if r.validatorDataSourceID == nil || r.validatorPath == "" {
		return nil, nil
	}
	source := datasource.GenericDataSource{
		ID:   *r.validatorDataSourceID,
		Name: stringPtrValue(r.validatorDataSourceName),
	}
	validatorContext := domblock.ValidationContext{UserContext: validationContext}
	if r.validatorFileID == nil {
		return domblock.NewMissingFileValidator(
			domblock.ValidatorType(r.validatorType),
			source,
			r.validatorPath,
			validatorContext,
		)
	}
	return domblock.NewValidator(
		domblock.ValidatorType(r.validatorType),
		source,
		datasource.DataFile{
			ID:   *r.validatorFileID,
			Path: r.validatorPath,
			Data: r.validatorFileData,
		},
		validatorContext,
	)
}

func blockTemplateFieldsBytes(fields []domblock.Field) ([]byte, error) {
	if fields == nil {
		return nil, meta.NewEntityValErrorField("BlockTemplate", "form_fields", "must not be null")
	}
	return json.Marshal(fields)
}

func blockTemplateValidatorValues(validator domblock.Validator) (
	validatorType string,
	validatorDataSourceID *int64,
	validatorPath string,
	validatorContext []byte,
	err error,
) {
	userContext := map[string]any{}
	if validator != nil {
		validatorType = string(validator.GetType())
		dataSourceID := validator.GetDataSource().ID
		validatorDataSourceID = &dataSourceID
		validatorPath = validator.GetPath()
		userContext = validator.GetContext().UserContext
	}
	if userContext == nil {
		userContext = map[string]any{}
	}
	validatorContext, err = json.Marshal(userContext)
	return validatorType, validatorDataSourceID, validatorPath, validatorContext, err
}

func parseValidationContext(contextJSON []byte) (map[string]any, error) {
	if len(contextJSON) == 0 {
		return map[string]any{}, nil
	}
	var userContext map[string]any
	if err := json.Unmarshal(contextJSON, &userContext); err != nil {
		return nil, err
	}
	if userContext == nil {
		return map[string]any{}, nil
	}
	return userContext, nil
}

func replaceBlockTemplateDynamicRelations(
	ctx context.Context,
	db *connProxy,
	t domblock.BlockTemplate,
) error {
	relations := []dynamicRelationRow{}
	for field := range t.GetRelationFields() {
		switch field.GetType() {
		case domblock.FieldTypeProvider:
			relations = append(relations, dynamicRelationRow{
				relationType: dynamicRelationBlockTemplateProviderType,
				target:       dynamicProviderType(field.GetRelationID()),
			})
		case domblock.FieldTypeBlock:
			relations = append(relations, dynamicRelationRow{
				relationType: dynamicRelationBlockTemplateBlockTemplate,
				target:       dynamicBlockTemplate(field.GetRelationID()),
			})
		}
	}
	return replaceDynamicRelations(
		ctx,
		db,
		dynamicBlockTemplate(t.ID),
		relations,
	)
}

func mapBlockTemplateDuplicate(err error, t domblock.BlockTemplate, infraID int64) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		return nil
	}
	if pgErr.ConstraintName == "block_templates_infra_name_uniq" {
		return meta.NewDuplicateFieldError("Block Template", map[string]string{
			"InfraID": strconv.FormatInt(infraID, 10),
			"Name":    t.Name,
		})
	}
	return nil
}

func stringPtrValue(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}
