package db

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type PermissionRepository struct {
	db *connProxy
}

var ownerTeamQueries = map[meta.EntityType]string{
	meta.EntityTypeDataSource: `SELECT team_id FROM data_sources WHERE id = $1`,
	meta.EntityTypeDataFile: `SELECT ds.team_id FROM data_files df
		JOIN data_sources ds ON df.data_source_id = ds.id WHERE df.id = $1`,
	meta.EntityTypeInfra: `SELECT team_id FROM infras WHERE id = $1`,
	meta.EntityTypeProviderType: `SELECT i.team_id FROM provider_types pt
		JOIN infras i ON pt.infra_id = i.id WHERE pt.id = $1`,
	meta.EntityTypeProvider: `SELECT i.team_id FROM providers p
		JOIN infras i ON p.infra_id = i.id WHERE p.id = $1`,
	meta.EntityTypeBlockTemplate: `SELECT i.team_id FROM block_templates bt
		JOIN infras i ON bt.infra_id = i.id WHERE bt.id = $1`,
	meta.EntityTypeInfraTenant: `SELECT i.team_id FROM infra_tenants it
		JOIN infras i ON it.infra_id = i.id WHERE it.id = $1`,
	meta.EntityTypeBlock: `SELECT i.team_id FROM blocks b
		JOIN infra_tenants it ON b.tenant_id = it.id
		JOIN infras i ON it.infra_id = i.id WHERE b.id = $1`,
}

var granteeTeamQueries = map[meta.EntityType]string{
	meta.EntityTypeInfraTenant: `SELECT granted_to FROM infra_tenants WHERE id = $1`,
	meta.EntityTypeBlock: `SELECT it.granted_to FROM blocks b
		JOIN infra_tenants it ON b.tenant_id = it.id WHERE b.id = $1`,
}

var granteeMultiTeamQueries = map[meta.EntityType]string{
	meta.EntityTypeInfra: `SELECT granted_to FROM infra_tenants WHERE infra_id = $1`,
	meta.EntityTypeProviderType: `SELECT it.granted_to FROM provider_types pt
		JOIN infra_tenants it ON it.infra_id = pt.infra_id WHERE pt.id = $1`,
	meta.EntityTypeProvider: `SELECT it.granted_to FROM providers p
		JOIN infra_tenants it ON it.infra_id = p.infra_id WHERE p.id = $1`,
	meta.EntityTypeBlockTemplate: `SELECT it.granted_to FROM block_templates bt
		JOIN infra_tenants it ON it.infra_id = bt.infra_id WHERE bt.id = $1`,
	meta.EntityTypeDataSource: `SELECT it.granted_to FROM infra_data_sources ids
		JOIN infra_tenants it ON it.infra_id = ids.infra_id
		WHERE ids.data_source_id = $1 AND it.granted_to IS NOT NULL`,
	meta.EntityTypeDataFile: `SELECT it.granted_to FROM data_files df
		JOIN infra_data_sources ids ON ids.data_source_id = df.data_source_id
		JOIN infra_tenants it ON it.infra_id = ids.infra_id
		WHERE df.id = $1 AND it.granted_to IS NOT NULL`,
}

func (r *PermissionRepository) GetOwnerTeamID(
	ctx context.Context,
	entityType meta.EntityType,
	entityID int64,
) (int64, error) {
	if entityType == meta.EntityTypeTeam {
		return entityID, nil
	}
	query, ok := ownerTeamQueries[entityType]
	if !ok {
		return 0, fmt.Errorf("owner team lookup not supported for entity type %q", entityType)
	}
	var teamID int64
	err := r.db.getExec().QueryRow(ctx, query, entityID).Scan(&teamID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, repository.ErrNotFound
		}
		return 0, err
	}
	return teamID, nil
}

func (r *PermissionRepository) GetGranteeTeamID(
	ctx context.Context,
	entityType meta.EntityType,
	entityID int64,
) (int64, error) {
	query, ok := granteeTeamQueries[entityType]
	if !ok {
		return 0, fmt.Errorf("grantee team lookup not supported for entity type %q", entityType)
	}
	var teamID *int64
	err := r.db.getExec().QueryRow(ctx, query, entityID).Scan(&teamID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, repository.ErrNotFound
		}
		return 0, err
	}
	if teamID == nil {
		return 0, nil
	}
	return *teamID, nil
}

func (r *PermissionRepository) GetAllGranteeTeamIDs(
	ctx context.Context,
	entityType meta.EntityType,
	entityID int64,
) ([]int64, error) {
	query, ok := granteeMultiTeamQueries[entityType]
	if !ok {
		return nil, fmt.Errorf("all grantee team lookup not supported for entity type %q", entityType)
	}
	var teamIDs []int64
	rows, err := r.db.getExec().Query(ctx, query, entityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var teamID *int64
		err := rows.Scan(&teamID)
		if err != nil {
			return nil, err
		}
		if teamID != nil {
			teamIDs = append(teamIDs, *teamID)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return teamIDs, nil
}

func (r *PermissionRepository) IsUserInTeams(
	ctx context.Context,
	userID int64, teamIDs ...int64,
) (bool, error) {
	var exists bool
	err := r.db.getExec().QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM team_users WHERE user_id = $1 AND team_id = ANY($2))`,
		userID, teamIDs,
	).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}
