package repository

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

type PermissionRepository interface {
	GetOwnerTeamID(ctx context.Context, entityType meta.EntityType, entityID int64) (int64, error)
	GetGranteeTeamID(ctx context.Context, entityType meta.EntityType, entityID int64) (int64, error)
	IsUserInTeam(ctx context.Context, userID, teamID int64) (bool, error)
}
