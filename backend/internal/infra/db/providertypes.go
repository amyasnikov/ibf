package db

import (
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

	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/domain/provider"
	"github.com/amyasnikov/ibf/internal/ports/repository"
)

type ProviderTypeRepository struct {
	db *connProxy
}

func (r *ProviderTypeRepository) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(
		sm.Columns(psql.F("count", psql.Raw("*"))),
		sm.From("provider_types AS pt"),
	)
	applyFiltersAndSearch(q, spec, "pt")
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

func (r *ProviderTypeRepository) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[provider.ProviderType]], error) {
	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(
		sm.Columns(
			"pt.id",
			"pt.infra_id",
			"i.name",
			"pt.name",
			"pt.link",
			"pt.version",
			"pt.sync_rule",
			"pt.created_at",
			"pt.updated_at",
			"pt.locked_by_job_id",
			"lj.workflow",
			psql.Raw("COUNT(p.id) AS provider_count"),
		),
		sm.From("provider_types AS pt"),
		sm.InnerJoin("infras AS i").On(psql.Quote("pt", "infra_id").EQ(psql.Quote("i", "id"))),
		sm.LeftJoin("jobs AS lj").On(psql.Quote("pt", "locked_by_job_id").EQ(psql.Quote("lj", "id"))),
		sm.LeftJoin("providers AS p").On(psql.Quote("p", "provider_type_id").EQ(psql.Quote("pt", "id"))),
		sm.GroupBy(psql.Raw(
			"pt.id, pt.infra_id, i.name, pt.name, pt.link, pt.version, pt.created_at, pt.updated_at, pt.locked_by_job_id, lj.workflow",
		)),
	)
	applyFiltersAndSearch(q, spec, "pt")
	applyOrder(q, spec.OrderBy, "-created_at", "pt")
	applyPagination(q, spec.Page, spec.PageSize)
	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return repository.PaginatedList[meta.WithMeta[provider.ProviderType]]{}, err
	}
	rows, err := r.db.getExec().Query(ctx, query, args...)
	if err != nil {
		return repository.PaginatedList[meta.WithMeta[provider.ProviderType]]{}, err
	}
	defer rows.Close()

	items := []meta.WithMeta[provider.ProviderType]{}
	for rows.Next() {
		item, err := scanProviderType(rows, false)
		if err != nil {
			return repository.PaginatedList[meta.WithMeta[provider.ProviderType]]{}, err
		}
		items = append(items, item)
	}
	return repository.PaginatedList[meta.WithMeta[provider.ProviderType]]{
		Page:     spec.Page,
		PageSize: spec.PageSize,
		Items:    items,
	}, nil
}

func scanProviderType(row scannable, includeSchema bool) (meta.WithMeta[provider.ProviderType], error) {
	var (
		pt             provider.ProviderType
		infraID        int64
		infraName      string
		schemaJSON     []byte
		defaultsJSON   []byte
		createdAt      time.Time
		updatedAt      time.Time
		lockedByJobID  *int64
		lockedWorkflow *string
	)
	providerCount := meta.Counter{Name: "Provider"}
	fields := []any{
		&pt.ID,
		&infraID,
		&infraName,
		&pt.Name,
		&pt.Link,
		&pt.Version,
		&pt.SyncRule,
	}
	if includeSchema {
		fields = append(fields, &schemaJSON, &defaultsJSON, &pt.SecretOverrides)
	}
	fields = append(fields,
		&createdAt,
		&updatedAt,
		&lockedByJobID,
		&lockedWorkflow,
		&providerCount.Count,
	)
	if err := row.Scan(fields...); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return meta.WithMeta[provider.ProviderType]{}, repository.ErrNotFound
		}
		return meta.WithMeta[provider.ProviderType]{}, err
	}
	if includeSchema {
		var err error
		pt.DefaultValues, err = decodeValueObject(defaultsJSON, "provider type default values")
		if err != nil {
			return meta.WithMeta[provider.ProviderType]{}, err
		}
		if len(schemaJSON) == 0 {
			pt.Schema = provider.EmptyProviderSchema
		} else if err := json.Unmarshal(schemaJSON, &pt.Schema); err != nil {
			return meta.WithMeta[provider.ProviderType]{}, err
		}
	}
	pt.LockedByJob = lockedByLink(lockedByJobID, lockedWorkflow)
	return meta.NewMeta(
		pt,
		createdAt,
		updatedAt,
		providerCount,
		meta.RelatedField{FieldName: "Infra", ID: infraID, DisplayName: infraName},
	), nil
}

func (r *ProviderTypeRepository) GetByID(
	ctx context.Context,
	id int64,
) (meta.WithMeta[provider.ProviderType], error) {
	row := r.db.getExec().QueryRow(
		ctx,
		`SELECT pt.id, pt.infra_id, i.name, pt.name, pt.link, pt.version, pt.sync_rule, pt.schema, pt.default_values, pt.secret_overrides,
		        pt.created_at, pt.updated_at, pt.locked_by_job_id, lj.workflow, COUNT(p.id) AS provider_count
		 FROM provider_types pt
		 INNER JOIN infras i ON pt.infra_id = i.id
		 LEFT JOIN jobs lj ON pt.locked_by_job_id = lj.id
		 LEFT JOIN providers p ON p.provider_type_id = pt.id
		 WHERE pt.id = $1
		 GROUP BY pt.id, pt.infra_id, i.name, pt.name, pt.link, pt.version, pt.schema, pt.default_values, pt.secret_overrides,
		          pt.created_at, pt.updated_at, pt.locked_by_job_id, lj.workflow`,
		id,
	)
	return scanProviderType(row, true)
}

func (r *ProviderTypeRepository) Create(
	ctx context.Context,
	infraID int64,
	pt provider.ProviderType,
) (meta.WithMeta[provider.ProviderType], error) {
	if pt.SecretOverrides == nil {
		pt.SecretOverrides = []string{}
	}
	if pt.DefaultValues == nil {
		pt.DefaultValues = map[string]any{}
	}
	encodedDefaults, err := providerValuesBytes(pt.DefaultValues)
	if err != nil {
		return meta.WithMeta[provider.ProviderType]{}, err
	}
	row := r.db.getExec().QueryRow(
		ctx,
		`INSERT INTO provider_types (infra_id, name, link, version, schema, default_values, secret_overrides, sync_rule)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		 RETURNING id, created_at, updated_at`,
		infraID,
		pt.Name,
		pt.Link,
		pt.Version,
		schemaBytes(pt.Schema),
		encodedDefaults,
		pt.SecretOverrides,
		pt.SyncRule,
	)
	var metaProviderType meta.WithMeta[provider.ProviderType]
	if err := row.Scan(&pt.ID, &metaProviderType.CreatedAt, &metaProviderType.UpdatedAt); err != nil {
		if dupErr := mapProviderTypeDuplicate(err, pt, infraID); dupErr != nil {
			return metaProviderType, dupErr
		}
		return metaProviderType, err
	}
	metaProviderType.SetLink("Infra", meta.Link{ID: infraID})
	return metaProviderType.WithObj(pt), nil
}

func (r *ProviderTypeRepository) Update(
	ctx context.Context,
	pt provider.ProviderType,
	fields ...repository.ProviderTypeField,
) error {
	if len(fields) == 0 {
		fields = repository.AllProviderTypeUpdateFields
	}
	setSQL, values, err := providerTypeFieldResolver.getSQL(pt, fields)
	if err != nil {
		return err
	}
	values = append([]any{pt.ID}, values...)
	cmdTag, err := r.db.getExec().Exec(
		ctx,
		fmt.Sprintf("UPDATE provider_types SET %s, updated_at = DEFAULT WHERE id = $1", setSQL),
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

func (r *ProviderTypeRepository) UpdateFields(ctx context.Context, id int64, fields ...repository.Field) error {
	if len(fields) == 0 {
		return nil
	}
	setClauses := make([]string, 0, len(fields)+1)
	args := make([]any, 0, len(fields)+1)
	args = append(args, id)
	for i, f := range fields {
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", f.Name, i+2))
		args = append(args, f.Value)
	}
	setClauses = append(setClauses, "updated_at = DEFAULT")
	query := fmt.Sprintf("UPDATE provider_types SET %s WHERE id = $1", strings.Join(setClauses, ", "))
	cmdTag, err := r.db.getExec().Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *ProviderTypeRepository) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	preventingDeletion := []meta.DeletePreviewEntity{}
	if err := appendDeletePreviewEntity(
		ctx,
		r.db,
		&preventingDeletion,
		meta.EntityTypeProvider,
		`SELECT id, name
		 FROM providers
		 WHERE provider_type_id = $1
		 ORDER BY name, id`,
		id,
	); err != nil {
		return meta.DeletePreviewImpact{}, err
	}
	cascadeDeleted := []meta.DeletePreviewEntity{}
	if err := appendDeletePreviewEntity(
		ctx,
		r.db,
		&cascadeDeleted,
		meta.EntityTypeBlockTemplate,
		`WITH RECURSIVE dependent_block_templates(id) AS (
			SELECT dr.src_block_template_id
			FROM dynamic_relations dr
			WHERE dr.type = $1
			  AND dr.dst_provider_type_id = $2
			  AND dr.src_block_template_id IS NOT NULL
			UNION
			SELECT dr.src_block_template_id
			FROM dynamic_relations dr
			INNER JOIN dependent_block_templates dbt ON dr.dst_block_template_id = dbt.id
			WHERE dr.type = $3
			  AND dr.src_block_template_id IS NOT NULL
		)
		SELECT bt.id, bt.name
		FROM block_templates bt
		INNER JOIN dependent_block_templates dbt ON dbt.id = bt.id
		ORDER BY bt.name, bt.id`,
		dynamicRelationBlockTemplateProviderType,
		id,
		dynamicRelationBlockTemplateBlockTemplate,
	); err != nil {
		return meta.DeletePreviewImpact{}, err
	}
	if err := appendDeletePreviewEntity(
		ctx,
		r.db,
		&preventingDeletion,
		meta.EntityTypeBlock,
		`WITH RECURSIVE dependent_block_templates(id) AS (
			SELECT dr.src_block_template_id
			FROM dynamic_relations dr
			WHERE dr.type = $1
			  AND dr.dst_provider_type_id = $2
			  AND dr.src_block_template_id IS NOT NULL
			UNION
			SELECT dr.src_block_template_id
			FROM dynamic_relations dr
			INNER JOIN dependent_block_templates dbt ON dr.dst_block_template_id = dbt.id
			WHERE dr.type = $3
			  AND dr.src_block_template_id IS NOT NULL
		)
		SELECT b.id, b.name
		FROM blocks b
		INNER JOIN dependent_block_templates dbt ON dbt.id = b.block_template_id
		ORDER BY b.name, b.id`,
		dynamicRelationBlockTemplateProviderType,
		id,
		dynamicRelationBlockTemplateBlockTemplate,
	); err != nil {
		return meta.DeletePreviewImpact{}, err
	}
	return meta.NewDeletePreviewImpact(preventingDeletion, cascadeDeleted), nil
}

func (r *ProviderTypeRepository) Delete(ctx context.Context, id int64) error {
	// report usage by blocks and providers on the deletes themselves rather than at commit
	if _, err := r.db.getExec().Exec(
		ctx,
		"SET CONSTRAINTS blocks_block_template_fkey, providers_provider_type_id_fkey IMMEDIATE",
	); err != nil {
		return err
	}
	if err := deleteBlockTemplatesDependingOnProviderType(ctx, r.db, id); err != nil {
		if deletionBlockedErr := mapDeletionBlocked(err); deletionBlockedErr != nil {
			return deletionBlockedErr
		}
		return err
	}
	cmdTag, err := r.db.getExec().Exec(ctx, "DELETE FROM provider_types WHERE id = $1", id)
	if err != nil {
		if deletionBlockedErr := mapDeletionBlocked(err); deletionBlockedErr != nil {
			return deletionBlockedErr
		}
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *ProviderTypeRepository) Exist(
	ctx context.Context,
	ids mapset.Set[int64],
	opts ...repository.QueryOption,
) (mapset.Set[int64], error) {
	return existingIDs(ctx, r.db, "provider_types", "pt", ids, opts...)
}

func (r *ProviderTypeRepository) LockForSchedule(ctx context.Context, id int64) (*int64, error) {
	return lockedByJobIDForUpdate(ctx, r.db, "provider_types", id)
}

func (r *ProviderTypeRepository) SetLockedByJobID(ctx context.Context, id, jobID int64) error {
	return setEntityLockedByJobID(ctx, r.db, "provider_types", id, jobID)
}

func (r *ProviderTypeRepository) ClearLockedByJobID(ctx context.Context, id, jobID int64) (bool, error) {
	return clearEntityLockedByJobID(ctx, r.db, "provider_types", id, jobID)
}

func schemaBytes(s provider.ProviderSchema) []byte {
	b, err := json.Marshal(s)
	if err != nil || len(b) == 0 {
		return []byte("{}")
	}
	return b
}

func mapProviderTypeDuplicate(err error, pt provider.ProviderType, infraID int64) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		return nil
	}
	switch pgErr.ConstraintName {
	case "provider_types_infra_name_uniq":
		return meta.NewDuplicateFieldError("Provider Type", map[string]string{
			"InfraID": strconv.FormatInt(infraID, 10),
			"Name":    pt.Name,
		})
	case "provider_types_infra_link_version_uniq":
		return meta.NewDuplicateFieldError("Provider Type", map[string]string{
			"InfraID": strconv.FormatInt(infraID, 10),
			"Link":    pt.Link,
			"Version": pt.Version,
		})
	default:
		return nil
	}
}
