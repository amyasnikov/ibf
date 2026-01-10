package db

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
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

