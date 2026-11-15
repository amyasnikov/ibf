package repository

import (
	"context"

	mapset "github.com/deckarep/golang-set/v2"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
)

type PermissionRepository interface {
	GetOwnerTeamID(ctx context.Context, entityType meta.EntityType, entityID int64) (int64, error)
	GetConsumerTeamID(ctx context.Context, entityType meta.EntityType, entityID int64) (int64, error)
	GetAllConsumerTeamIDs(ctx context.Context, entityType meta.EntityType, entityID int64) ([]int64, error)
	GetUserTeamIDs(ctx context.Context, userID int64) (mapset.Set[int64], error)
	IsUserInTeams(ctx context.Context, userID int64, teamIDs ...int64) (bool, error)
}
