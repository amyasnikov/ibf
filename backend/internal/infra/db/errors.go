package db

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/amyasnikov/ibf/internal/domain/meta"
)

const postgresForeignKeyViolationCode = "23503"

func mapDeletionBlocked(err error) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != postgresForeignKeyViolationCode {
		return nil
	}
	switch pgErr.ConstraintName {
	case "block_templates_iac_data_source_id_fkey",
		"block_templates_validator_data_source_fkey":
		return meta.NewDeletionBlockedError("data source is used by one or more block templates")
	case "infras_provider_sync_data_source_id_fkey":
		return meta.NewDeletionBlockedError("data source is used by provider sync")
	case "infras_team_id_fkey":
		return meta.NewDeletionBlockedError("team owns one or more infrastructures")
	case "providers_provider_type_id_fkey":
		return meta.NewDeletionBlockedError("provider type is used by one or more providers")
	case "infra_scope_providers_provider_id_fkey":
		return meta.NewDeletionBlockedError("provider is used by the state of one or more infra scopes")
	case "dynamic_relations_dst_provider_id_fkey":
		return meta.NewDeletionBlockedError("provider is used by one or more blocks")
	case "blocks_block_template_fkey":
		return meta.NewDeletionBlockedError("block template is used by one or more blocks")
	default:
		return nil
	}
}
