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
	applyFilters(q, spec.Filters, "bt")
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
			"bt.form_fields",
			"bt.validator_type",
			"bt.validator_file_id",
			"vf.path",
			"bt.validation_context",
			"bt.iac_data_source_id",
			"ds.name",
			"bt.iac_path",
			"bt.created_at",
			"bt.updated_at",
		),
		sm.From("block_templates AS bt"),
		sm.InnerJoin("infras AS i").On(psql.Quote("bt", "infra_id").EQ(psql.Quote("i", "id"))),
		sm.InnerJoin("data_sources AS ds").On(psql.Quote("bt", "iac_data_source_id").EQ(psql.Quote("ds", "id"))),
		sm.LeftJoin("data_files AS vf").On(psql.Quote("bt", "validator_file_id").EQ(psql.Quote("vf", "id"))),
	)
	applyFilters(q, spec.Filters, "bt")
	applyOrder(q, spec.OrderBy, "-created_at", "bt")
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
		        bt.validator_type, bt.validator_file_id, vf.path, vf.data, bt.validation_context,
		        bt.iac_data_source_id, ds.name, bt.iac_path, bt.created_at, bt.updated_at
		 FROM block_templates bt
		 INNER JOIN infras i ON bt.infra_id = i.id
		 INNER JOIN data_sources ds ON bt.iac_data_source_id = ds.id
		 LEFT JOIN data_files vf ON bt.validator_file_id = vf.id
		 WHERE bt.id = $1`,
		id,
	)
	return scanBlockTemplateDetail(row)
}

func (r *BlockTemplateRepository) Exist(
	ctx context.Context,
	ids mapset.Set[int64],
) (mapset.Set[int64], error) {
	return existingIDs(ctx, r.db, "SELECT id FROM block_templates WHERE id = ANY($1::bigint[])", ids)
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
	validatorType, validatorFileID, validationContext, err := blockTemplateValidatorValues(t.Validator)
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
			validator_file_id,
			validation_context,
			iac_data_source_id,
			iac_path
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at`,
		infraID,
		t.Name,
		formFields,
		validatorType,
		validatorFileID,
		validationContext,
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
	result.SetLink("DataSource", meta.Link{ID: t.Module.Source.ID, Name: t.Module.Source.Name})
	if t.Validator != nil {
		result.SetLink("ValidatorFile", meta.Link{ID: t.Validator.File.ID, Name: t.Validator.File.Path})
	}
	return result, nil
}

func (r *BlockTemplateRepository) Update(
	ctx context.Context,
	infraID int64,
	t domblock.BlockTemplate,
) error {
	formFields, err := blockTemplateFieldsBytes(t.FormFields)
	if err != nil {
		return err
	}
	validatorType, validatorFileID, validationContext, err := blockTemplateValidatorValues(t.Validator)
	if err != nil {
		return err
	}
	cmdTag, err := r.db.getExec().Exec(
		ctx,
		`UPDATE block_templates
		 SET name = $2,
		     form_fields = $3,
		     validator_type = $4,
		     validator_file_id = $5,
		     validation_context = $6,
		     iac_data_source_id = $7,
		     iac_path = $8,
		     updated_at = DEFAULT
		 WHERE id = $1`,
		t.ID,
		t.Name,
		formFields,
		validatorType,
		validatorFileID,
		validationContext,
		t.Module.Source.ID,
		t.Module.Path,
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
	return replaceBlockTemplateDynamicRelations(ctx, r.db, t)
}

func (r *BlockTemplateRepository) Delete(ctx context.Context, id int64) error {
	cmdTag, err := r.db.getExec().Exec(ctx, "DELETE FROM block_templates WHERE id = $1", id)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

type scannedBlockTemplate struct {
	template              domblock.BlockTemplate
	infraID               int64
	infraName             string
	formFieldsJSON        []byte
	validatorType         string
	validatorFileID       *int64
	validatorFilePath     *string
	validatorFileData     []byte
	validationContextJSON []byte
	dataSourceID          int64
	dataSourceName        string
	createdAt             time.Time
	updatedAt             time.Time
}

func scanBlockTemplateListItem(row scannable) (meta.WithMeta[domblock.BlockTemplate], error) {
	var rec scannedBlockTemplate
	if err := row.Scan(
		&rec.template.ID,
		&rec.infraID,
		&rec.infraName,
		&rec.template.Name,
		&rec.formFieldsJSON,
		&rec.validatorType,
		&rec.validatorFileID,
		&rec.validatorFilePath,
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

func scanBlockTemplateDetail(row scannable) (meta.WithMeta[domblock.BlockTemplate], error) {
	var rec scannedBlockTemplate
	if err := row.Scan(
		&rec.template.ID,
		&rec.infraID,
		&rec.infraName,
		&rec.template.Name,
		&rec.formFieldsJSON,
		&rec.validatorType,
		&rec.validatorFileID,
		&rec.validatorFilePath,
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
	validationContext, err := parseValidationContext(r.validationContextJSON)
	if err != nil {
		return meta.WithMeta[domblock.BlockTemplate]{}, err
	}
	r.template.FormFields = fields
	r.template.Module.Source = datasource.GenericDataSource{
		ID:   r.dataSourceID,
		Name: r.dataSourceName,
	}
	if r.validatorType != "" {
		if r.validatorFileID == nil {
			return meta.WithMeta[domblock.BlockTemplate]{}, fmt.Errorf("block template validator file is missing")
		}
		validator, err := domblock.NewValidator(
			domblock.ValidatorType(r.validatorType),
			datasource.DataFile{
				ID:   *r.validatorFileID,
				Path: stringPtrValue(r.validatorFilePath),
				Data: r.validatorFileData,
			},
			domblock.ValidationContext{UserContext: validationContext},
		)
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
		meta.RelatedField{FieldName: "DataSource", ID: r.dataSourceID, DisplayName: r.dataSourceName},
	)
	if r.validatorFileID != nil {
		result.SetLink("ValidatorFile", meta.Link{ID: *r.validatorFileID, Name: stringPtrValue(r.validatorFilePath)})
	}
	return result, nil
}

func blockTemplateFieldsBytes(fields []domblock.Field) ([]byte, error) {
	if fields == nil {
		fields = []domblock.Field{}
	}
	return json.Marshal(fields)
}

func blockTemplateValidatorValues(validator *domblock.Validator) (
	validatorType string,
	validatorFileID *int64,
	validationContext []byte,
	err error,
) {
	userContext := map[string]any{}
	if validator != nil {
		validatorType = string(validator.Type)
		validatorFileID = &validator.File.ID
		userContext = validator.Context.UserContext
	}
	if userContext == nil {
		userContext = map[string]any{}
	}
	validationContext, err = json.Marshal(userContext)
	return validatorType, validatorFileID, validationContext, err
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
		[]string{
			dynamicRelationBlockTemplateBlockTemplate,
			dynamicRelationBlockTemplateProviderType,
		},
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
