package db

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/sm"

	"github.com/amyasnikov/ibf/internal/domain/datasource"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/ports/repository"
)

type DataSourceRepository struct {
	db *connProxy
}

func applyDataSourceAccess(q pgSelectQuery, spec repository.QuerySpec) {
	if spec.ComplexFilters.TeamAccess != nil {
		q.Apply(sm.Where(psql.Raw(
			`ds.team_id IN (SELECT team_id FROM team_users WHERE user_id = ?)`,
			spec.ComplexFilters.TeamAccess.UserID,
		)))
	}
	if spec.ComplexFilters.DataSourceReadAccess != nil {
		q.Apply(sm.Where(psql.Raw(
			`(ds.team_id IN (SELECT team_id FROM team_users WHERE user_id = ?)
				OR EXISTS (
					SELECT 1 FROM infra_data_sources ids
					JOIN infra_scopes it ON it.infra_id = ids.infra_id
					WHERE ids.data_source_id = ds.id
						AND it.granted_to IN (SELECT team_id FROM team_users WHERE user_id = ?)
				))`,
			spec.ComplexFilters.DataSourceReadAccess.UserID,
			spec.ComplexFilters.DataSourceReadAccess.UserID,
		)))
	}
}

func (r *DataSourceRepository) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(
		sm.Columns(psql.F("count", psql.Raw("*"))),
		sm.From(psql.Raw("data_sources AS ds")),
	)
	applyFiltersAndSearch(q, spec, "ds")
	applyDataSourceAccess(q, spec)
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

func (r *DataSourceRepository) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[datasource.GenericDataSource]], error) {
	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(
		sm.Columns(
			psql.Raw("ds.id"),
			psql.Raw("ds.team_id"),
			psql.Raw("t.short_name"),
			psql.Raw("ds.name"),
			psql.Raw("ds.type"),
			psql.Raw("ds.created_at"),
			psql.Raw("ds.updated_at"),
			psql.Raw("ds.locked_by_job_id"),
			psql.Raw("lj.workflow AS locked_by_workflow"),
			psql.Raw("COUNT(df.id) AS datafile_count"),
		),
		sm.From(psql.Raw("data_sources ds")),
		sm.InnerJoin(psql.Raw("teams t")).On(
			psql.Raw("ds.team_id = t.id"),
		),
		sm.LeftJoin(psql.Raw("data_files df")).On(
			psql.Raw("df.data_source_id = ds.id"),
		),
		sm.LeftJoin(psql.Raw("jobs lj")).On(
			psql.Raw("ds.locked_by_job_id = lj.id"),
		),
		sm.GroupBy(
			psql.Raw(
				"ds.id, ds.team_id, t.short_name, ds.name, ds.type, ds.created_at, ds.updated_at, ds.locked_by_job_id, lj.workflow",
			),
		),
	)
	applyFiltersAndSearch(q, spec, "ds")
	applyDataSourceAccess(q, spec)
	applyOrder(q, spec.OrderBy, "-created_at", "ds")
	applyPagination(q, spec.Page, spec.PageSize)
	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return repository.PaginatedList[meta.WithMeta[datasource.GenericDataSource]]{}, err
	}
	items, err := r.scanDataSourceList(ctx, query, args...)
	if err != nil {
		return repository.PaginatedList[meta.WithMeta[datasource.GenericDataSource]]{}, err
	}
	return repository.PaginatedList[meta.WithMeta[datasource.GenericDataSource]]{
		Page:     spec.Page,
		PageSize: spec.PageSize,
		Items:    items,
	}, nil
}

func (r *DataSourceRepository) scanDataSourceList(
	ctx context.Context,
	sql string,
	args ...any,
) ([]meta.WithMeta[datasource.GenericDataSource], error) {
	rows, err := r.db.getExec().Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	datasources := []meta.WithMeta[datasource.GenericDataSource]{}

	for rows.Next() {
		var ds datasource.GenericDataSource
		var teamID int64
		var teamShortName string
		var typeStr string
		var createdAt time.Time
		var updatedAt time.Time
		var lockedByJobID *int64
		var lockedByWorkflow *string
		dfCount := meta.Counter{Name: "DataFile", Count: 0}
		err := rows.Scan(
			&ds.ID,
			&teamID,
			&teamShortName,
			&ds.Name,
			&typeStr,
			&createdAt,
			&updatedAt,
			&lockedByJobID,
			&lockedByWorkflow,
			&dfCount.Count,
		)
		if err != nil {
			return nil, err
		}
		t, err := datasource.ParseDataSourceType(typeStr)
		if err != nil {
			return nil, err
		}
		ds.Type = t
		ds.LockedByJob = lockedByLink(lockedByJobID, lockedByWorkflow)
		metaDS := meta.NewMeta(
			ds,
			createdAt,
			updatedAt,
			dfCount,
			meta.RelatedField{FieldName: "Team", ID: teamID, DisplayName: teamShortName},
		)
		datasources = append(datasources, metaDS)
	}
	return datasources, nil
}

func (r *DataSourceRepository) GetByDataFileID(
	ctx context.Context,
	id int64,
) (meta.WithMeta[datasource.GenericDataSource], error) {
	sql := `SELECT
			ds.id,
			ds.team_id,
			t.short_name,
			ds.name,
			ds.type,
			ds.type_values,
			ds.created_at,
			ds.updated_at,
			ds.locked_by_job_id,
			lj.workflow,
			COUNT(df.id) AS datafile_count
		FROM data_sources ds
		INNER JOIN teams t ON ds.team_id = t.id
		JOIN data_files df_target ON df_target.data_source_id = ds.id AND df_target.id = $1
		LEFT JOIN data_files df ON df.data_source_id = ds.id
		LEFT JOIN jobs lj ON ds.locked_by_job_id = lj.id
		GROUP BY
			ds.id, ds.team_id, t.short_name, ds.name, ds.type, ds.type_values, ds.created_at, ds.updated_at, ds.locked_by_job_id, lj.workflow`
	return r.getOne(ctx, sql, id)
}

func (r *DataSourceRepository) GetByID(
	ctx context.Context,
	id int64,
) (meta.WithMeta[datasource.GenericDataSource], error) {
	sql := `SELECT
			ds.id,
			ds.team_id,
			t.short_name,
			ds.name,
			ds.type,
			ds.type_values,
			ds.created_at,
			ds.updated_at,
			ds.locked_by_job_id,
			lj.workflow,
			COUNT(df.id) AS datafile_count
		FROM data_sources ds
		INNER JOIN teams t ON ds.team_id = t.id
		LEFT JOIN data_files df ON df.data_source_id = ds.id
		LEFT JOIN jobs lj ON ds.locked_by_job_id = lj.id
		WHERE ds.id = $1
		GROUP BY
			ds.id, ds.team_id, t.short_name, ds.name, ds.type, ds.type_values, ds.created_at, ds.updated_at, ds.locked_by_job_id, lj.workflow`
	return r.getOne(ctx, sql, id)
}

func (r *DataSourceRepository) getOne(
	ctx context.Context,
	sql string,
	args ...any,
) (meta.WithMeta[datasource.GenericDataSource], error) {
	row := r.db.getExec().QueryRow(ctx, sql, args...)
	var (
		ds             datasource.GenericDataSource
		teamID         int64
		teamShortName  string
		typeStr        string
		typeValuesJSON []byte
		createdAt      time.Time
		updatedAt      time.Time
		lockedByJobID  *int64
		lockedWorkflow *string
		datafileCount  int64
	)

	if err := row.Scan(
		&ds.ID,
		&teamID,
		&teamShortName,
		&ds.Name,
		&typeStr,
		&typeValuesJSON,
		&createdAt,
		&updatedAt,
		&lockedByJobID,
		&lockedWorkflow,
		&datafileCount,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return meta.WithMeta[datasource.GenericDataSource]{}, repository.ErrNotFound
		}
		return meta.WithMeta[datasource.GenericDataSource]{}, err
	}

	t, err := datasource.ParseDataSourceType(typeStr)
	if err != nil {
		return meta.WithMeta[datasource.GenericDataSource]{}, err
	}
	ds.Type = t
	ds.LockedByJob = lockedByLink(lockedByJobID, lockedWorkflow)

	ds.TypeValues, err = parseTypeValues(typeValuesJSON)
	if err != nil {
		return meta.WithMeta[datasource.GenericDataSource]{}, err
	}

	res := meta.NewMeta(
		ds,
		createdAt,
		updatedAt,
		meta.Counter{Name: "DataFile", Count: int(datafileCount)},
		meta.RelatedField{FieldName: "Team", ID: teamID, DisplayName: teamShortName},
	)
	return res, nil
}

func (r *DataSourceRepository) LockForSchedule(ctx context.Context, id int64) (*int64, error) {
	return lockedByJobIDForUpdate(ctx, r.db, "data_sources", id)
}

func (r *DataSourceRepository) SetLockedByJobID(ctx context.Context, id, jobID int64) error {
	return setEntityLockedByJobID(ctx, r.db, "data_sources", id, jobID)
}

func (r *DataSourceRepository) ClearLockedByJobID(ctx context.Context, id, jobID int64) (bool, error) {
	return clearEntityLockedByJobID(ctx, r.db, "data_sources", id, jobID)
}

func (r *DataSourceRepository) Create(
	ctx context.Context,
	teamID int64,
	ds datasource.GenericDataSource,
) (meta.WithMeta[datasource.GenericDataSource], error) {
	row := r.db.getExec().QueryRow(
		ctx,
		`INSERT INTO data_sources (team_id, name, type, type_values) VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at, (SELECT short_name FROM teams WHERE id = $1)`,
		teamID,
		ds.Name,
		ds.Type,
		normalizeTypeValues(ds.TypeValues),
	)
	var metaDS meta.WithMeta[datasource.GenericDataSource]
	var teamShortName string
	err := row.Scan(&ds.ID, &metaDS.CreatedAt, &metaDS.UpdatedAt, &teamShortName)
	if err != nil {
		if dupErr := mapDataSourceNameDuplicate(err, ds.Name); dupErr != nil {
			return metaDS, dupErr
		}
		return metaDS, err
	}
	metaDS.SetLink("Team", meta.Link{ID: teamID, Name: teamShortName})
	return metaDS.WithObj(ds), nil
}

func (r *DataSourceRepository) Update(
	ctx context.Context,
	ds datasource.GenericDataSource,
	fields ...repository.DataSourceField,
) error {
	if len(fields) == 0 {
		fields = repository.AllDataSourceUpdateFields
	}
	setSQL, values, err := dataSourceFieldResolver.getSQL(ds, fields)
	if err != nil {
		return err
	}
	values = append([]any{ds.ID}, values...)
	cmdTag, err := r.db.getExec().Exec(
		ctx,
		fmt.Sprintf("UPDATE data_sources SET %s, updated_at = DEFAULT WHERE id = $1", setSQL),
		values...,
	)
	if err != nil {
		if dupErr := mapDataSourceNameDuplicate(err, ds.Name); dupErr != nil {
			return dupErr
		}
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *DataSourceRepository) UpdateFields(ctx context.Context, id int64, fields ...repository.Field) error {
	if len(fields) == 0 {
		return nil
	}
	setClauses := make([]string, 0, len(fields))
	args := make([]any, 0, len(fields)+1)
	args = append(args, id)
	for i, f := range fields {
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", f.Name, i+2))
		args = append(args, f.Value)
	}
	query := fmt.Sprintf(
		"UPDATE data_sources SET %s WHERE id = $1",
		strings.Join(setClauses, ", "),
	)
	cmdTag, err := r.db.getExec().Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *DataSourceRepository) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	preventingDeletion := []meta.DeletePreviewEntity{}
	if err := appendDeletePreviewEntity(
		ctx,
		r.db,
		&preventingDeletion,
		meta.EntityTypeBlockTemplate,
		`SELECT DISTINCT id, name
		 FROM block_templates
		 WHERE iac_data_source_id = $1
		    OR validator_data_source = $1
		 ORDER BY name, id`,
		id,
	); err != nil {
		return meta.DeletePreviewImpact{}, err
	}

	if err := appendDeletePreviewEntity(
		ctx, r.db, &preventingDeletion, meta.EntityTypeInfra,
		`SELECT id, name FROM infras WHERE provider_sync_data_source_id = $1 ORDER BY name, id`, id,
	); err != nil {
		return meta.DeletePreviewImpact{}, err
	}

	cascadeDeleted := []meta.DeletePreviewEntity{}
	if err := appendDeletePreviewEntity(
		ctx,
		r.db,
		&cascadeDeleted,
		meta.EntityTypeDataFile,
		`SELECT id, path
		 FROM data_files
		 WHERE data_source_id = $1
		 ORDER BY path, id`,
		id,
	); err != nil {
		return meta.DeletePreviewImpact{}, err
	}
	return meta.NewDeletePreviewImpact(preventingDeletion, cascadeDeleted), nil
}

func (r *DataSourceRepository) Delete(ctx context.Context, id int64) error {
	cmdTag, err := r.db.getExec().Exec(ctx, "DELETE FROM data_sources WHERE id = $1", id)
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

func parseTypeValues(typeValuesJSON []byte) (map[string]any, error) {
	if len(typeValuesJSON) == 0 {
		return map[string]any{}, nil
	}
	var m map[string]any
	decoder := json.NewDecoder(bytes.NewReader(typeValuesJSON))
	decoder.UseNumber()
	if err := decoder.Decode(&m); err != nil {
		return nil, err
	}
	if m == nil {
		m = map[string]any{}
	}
	return m, nil
}

func normalizeTypeValues(values map[string]any) map[string]any {
	if values == nil {
		return map[string]any{}
	}
	return values
}

func mapDataSourceNameDuplicate(err error, name string) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" &&
		pgErr.ConstraintName == "data_sources_team_name_uniq" {
		return meta.NewDuplicateFieldError("Data Source", map[string]string{"Name": name})
	}
	return nil
}
