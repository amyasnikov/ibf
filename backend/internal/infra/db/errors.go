package db

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

const postgresForeignKeyViolationCode = "23503"

func mapBlockTemplateDataSourceDeleteConflict(err error) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != postgresForeignKeyViolationCode {
		return nil
	}
	switch pgErr.ConstraintName {
	case "block_templates_iac_data_source_id_fkey",
		"block_templates_validator_data_source_fkey":
		return meta.NewConflictError("data source is used by one or more block templates")
	default:
		return nil
	}
}
