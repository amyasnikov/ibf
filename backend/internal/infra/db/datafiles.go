package db

import (
	"context"
	"errors"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	"github.com/jackc/pgx/v5"
)

type DataFileRepository struct {
	db *connProxy
}

func (r *DataFileRepository) GetBriefByDataSourceID(ctx context.Context, id int64) ([]datasource.DataFile, error) {
	rows, err := r.db.getExec().Query(ctx, "SELECT id, path, checksum, is_used FROM data_files WHERE data_source_id = $1", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	files := []datasource.DataFile{}
	for rows.Next() {
		var file datasource.DataFile
		err := rows.Scan(&file.ID, &file.Path, &file.Checksum, &file.IsUsed)
		if err != nil {
			return nil, err
		}
		files = append(files, file)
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

func (r *DataFileRepository) BulkCreate(ctx context.Context, datafiles []datasource.DataFile) error {
	rows := make([][]any, 0, len(datafiles))
	for _, df := range datafiles {
		rows = append(rows, []any{df.Path, df.Data, df.Checksum, df.IsUsed})
	}
	_, err := r.db.getExec().CopyFrom(
		ctx,
		pgx.Identifier{"data_files"},
		[]string{"path", "data", "checksum", "is_used"},
		pgx.CopyFromRows(rows),
	)
	return err
}

func (r *DataFileRepository) BulkUpdate(ctx context.Context, datafiles []datasource.DataFile) error {
	if len(datafiles) == 0 {
		return nil
	}

	exec := r.db.getExec()
	for _, df := range datafiles {
		if df.ID == 0 {
			return errors.New("bulk update data_files: missing id")
		}
		if _, err := exec.Exec(
			ctx,
			"UPDATE data_files SET path = $2, data = $3, checksum = $4, is_used = $5 WHERE id = $1",
			df.ID,
			df.Path,
			df.Data,
			df.Checksum,
			df.IsUsed,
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