package repository

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

type PermissionRepository interface {
	GetOwnerTeamID(ctx context.Context, entityType meta.EntityType, entityID int64) (int64, error)
	GetGranteeTeamID(ctx context.Context, entityType meta.EntityType, entityID int64) (int64, error)
	GetAllGranteeTeamIDs(ctx context.Context, entityType meta.EntityType, entityID int64) ([]int64, error)
	IsUserInTeams(ctx context.Context, userID int64, teamIDs ...int64) (bool, error)
}
