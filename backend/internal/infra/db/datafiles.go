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

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type DataFileRepository struct {
	db *connProxy
}

func (r *DataFileRepository) Count(
	ctx context.Context,
	opts ...repository.QueryOption,
) (int, error) {
	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(
		sm.Columns(psql.F("count", psql.Raw("*"))),
		sm.From("data_files AS f"),
	)
	applyFiltersAndSearch(q, spec, "f")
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

func (r *DataFileRepository) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[datasource.DataFile]], error) {
	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(
		sm.Columns(
			"f.id",
			"f.path",
			"f.checksum",
			"f.data_source_id",
			"ds.name",
			"f.created_at",
			"f.updated_at",
		),
		sm.From("data_files AS f"),
		sm.InnerJoin("data_sources AS ds").On(psql.Quote("f", "data_source_id").EQ(psql.Quote("ds", "id"))),
	)
	applyFiltersAndSearch(q, spec, "f")
	applyOrder(q, spec.OrderBy, "path", "f")
	applyPagination(q, spec.Page, spec.PageSize)
	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return repository.PaginatedList[meta.WithMeta[datasource.DataFile]]{}, err
	}
	items, err := r.scanDataFiles(ctx, query, args...)
	if err != nil {
		return repository.PaginatedList[meta.WithMeta[datasource.DataFile]]{}, err
	}
	return repository.PaginatedList[meta.WithMeta[datasource.DataFile]]{
		Page:     spec.Page,
		PageSize: spec.PageSize,
		Items:    items,
	}, nil
}

func (r *DataFileRepository) scanDataFiles(
	ctx context.Context,
	sql string,
	args ...any,
) ([]meta.WithMeta[datasource.DataFile], error) {
	rows, err := r.db.getExec().Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	files := []meta.WithMeta[datasource.DataFile]{}
	for rows.Next() {
		var metafile meta.WithMeta[datasource.DataFile]
		var dataSourceID int64
		var dataSourceName string
		err := rows.Scan(
			&metafile.Obj.ID,
			&metafile.Obj.Path,
			&metafile.Obj.Checksum,
			&dataSourceID,
			&dataSourceName,
			&metafile.CreatedAt,
			&metafile.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		metafile.SetLink("DataSource", meta.Link{ID: dataSourceID, Name: dataSourceName})
		files = append(files, metafile)
	}
	return files, nil
}

func (r *DataFileRepository) FillContents(ctx context.Context, df *datasource.DataFile) error {
	row := r.db.getExec().QueryRow(ctx, "SELECT data FROM data_files WHERE id = $1", df.ID)
	if err := row.Scan(&df.Data); err != nil {
		return err
	}
	return nil
}

func (r *DataFileRepository) BulkCreate(
	ctx context.Context,
	datasourceId int64,
	datafiles []datasource.DataFile,
) error {
	rows := make([][]any, 0, len(datafiles))
	for _, df := range datafiles {
		rows = append(rows, []any{datasourceId, df.Path, df.Data, df.Checksum})
	}
	_, err := r.db.getExec().CopyFrom(
		ctx,
		pgx.Identifier{"data_files"},
		[]string{"data_source_id", "path", "data", "checksum"},
		pgx.CopyFromRows(rows),
	)
	return err
}

func (r *DataFileRepository) BulkUpdate(
	ctx context.Context,
	datafiles []datasource.DataFile,
) error {
	if len(datafiles) == 0 {
		return nil
	}
	for _, df := range datafiles {
		if df.ID == 0 {
			return errors.New("bulk update data_files: missing id")
		}
		if _, err := r.db.getExec().Exec(
			ctx,
			"UPDATE data_files SET path = $2, data = $3, checksum = $4, updated_at = DEFAULT WHERE id = $1",
			df.ID,
			df.Path,
			df.Data,
			df.Checksum,
		); err != nil {
			return err
		}
	}
	return nil
}

func (r *DataFileRepository) BulkDelete(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := r.db.getExec().Exec(ctx, "DELETE FROM data_files WHERE id = ANY($1::bigint[])", ids)
	return err
}

func (r *DataFileRepository) GetByID(
	ctx context.Context,
	id int64,
) (meta.WithMeta[datasource.DataFile], error) {
	row := r.db.getExec().QueryRow(
		ctx,
		`SELECT f.id, f.path, f.checksum, f.data_source_id, ds.name, f.created_at, f.updated_at
		 FROM data_files f
		 INNER JOIN data_sources ds ON f.data_source_id = ds.id
		 WHERE f.id = $1`,
		id,
	)
	var metafile meta.WithMeta[datasource.DataFile]
	var dataSourceID int64
	var dataSourceName string
	err := row.Scan(
		&metafile.Obj.ID,
		&metafile.Obj.Path,
		&metafile.Obj.Checksum,
		&dataSourceID,
		&dataSourceName,
		&metafile.CreatedAt,
		&metafile.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return meta.WithMeta[datasource.DataFile]{}, repository.ErrNotFound
		}
		return meta.WithMeta[datasource.DataFile]{}, err
	}
	metafile.SetLink("DataSource", meta.Link{ID: dataSourceID, Name: dataSourceName})
	return metafile, nil
}

func (r *DataFileRepository) GetByDataSourceAndPath(
	ctx context.Context,
	dataSourceID int64,
	path string,
) (meta.WithMeta[datasource.DataFile], error) {
	row := r.db.getExec().QueryRow(
		ctx,
		`SELECT f.id, f.path, f.checksum, f.data, ds.name, f.created_at, f.updated_at
		 FROM data_files f
		 INNER JOIN data_sources ds ON f.data_source_id = ds.id
		 WHERE f.data_source_id = $1 AND f.path = $2`,
		dataSourceID,
		path,
	)
	var metafile meta.WithMeta[datasource.DataFile]
	var dataSourceName string
	err := row.Scan(
		&metafile.Obj.ID,
		&metafile.Obj.Path,
		&metafile.Obj.Checksum,
		&metafile.Obj.Data,
		&dataSourceName,
		&metafile.CreatedAt,
		&metafile.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return meta.WithMeta[datasource.DataFile]{}, repository.ErrNotFound
		}
		return meta.WithMeta[datasource.DataFile]{}, err
	}
	metafile.SetLink("DataSource", meta.Link{ID: dataSourceID, Name: dataSourceName})
	return metafile, nil
}

func (r *DataFileRepository) Create(
	ctx context.Context,
	datasourceId int64,
	datafile datasource.DataFile,
) (meta.WithMeta[datasource.DataFile], error) {
	row := r.db.getExec().QueryRow(
		ctx,
		"INSERT INTO data_files (data_source_id, path, checksum, data) VALUES ($1, $2, $3, $4) RETURNING id, created_at, updated_at",
		datasourceId,
		datafile.Path,
		datafile.Checksum,
		datafile.Data,
	)
	metafile := meta.NewMeta(
		datafile,
		time.Time{},
		time.Time{},
		meta.RelatedField{FieldName: "DataSource", ID: datasourceId},
	)
	err := row.Scan(&metafile.Obj.ID, &metafile.CreatedAt, &metafile.UpdatedAt)
	if err != nil {
		if dupErr := r.mapDataFileDuplicate(err, datasourceId, datafile.Path); dupErr != nil {
			return meta.WithMeta[datasource.DataFile]{}, dupErr
		}
		return meta.WithMeta[datasource.DataFile]{}, err
	}
	return metafile, nil
}

func (r *DataFileRepository) Update(
	ctx context.Context,
	datafile datasource.DataFile,
	fields ...repository.DataFileField,
) error {
	if len(fields) == 0 {
		fields = repository.AllDataFileUpdateFields
	}
	setSQL, values, err := dataFileFieldResolver.getSQL(datafile, fields)
	if err != nil {
		return err
	}
	values = append([]any{datafile.ID}, values...)
	cmdTag, err := r.db.getExec().Exec(
		ctx,
		fmt.Sprintf("UPDATE data_files SET %s, updated_at = DEFAULT WHERE id = $1", setSQL),
		values...,
	)
	if err != nil {
		if dupErr := r.mapDataFileDuplicate(err, 0, datafile.Path); dupErr != nil {
			return dupErr
		}
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *DataFileRepository) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	return meta.NewDeletePreviewImpact(nil, nil), nil
}

func (r *DataFileRepository) Delete(ctx context.Context, id int64) error {
	cmdTag, err := r.db.getExec().Exec(ctx, "DELETE FROM data_files WHERE id = $1", id)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *DataFileRepository) mapDataFileDuplicate(
	err error,
	dataSourceID int64,
	path string,
) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" ||
		pgErr.ConstraintName != "data_files_data_source_id_path_uniq" {
		return nil
	}
	fields := map[string]string{"Path": path}
	if dataSourceID != 0 {
		fields["Data Source ID"] = strconv.FormatInt(dataSourceID, 10)
	}
	return meta.NewDuplicateFieldError("Data File", fields)
}
