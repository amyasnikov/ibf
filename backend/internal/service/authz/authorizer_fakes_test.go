package authz

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

// --- Fake PermissionRepository ---

type fakePermissionRepo struct {
	getOwnerTeamIDFunc   func(ctx context.Context, entityType meta.EntityType, entityID int64) (int64, error)
	getGranteeTeamIDFunc func(ctx context.Context, entityType meta.EntityType, entityID int64) (int64, error)
	isUserInTeamFunc     func(ctx context.Context, userID, teamID int64) (bool, error)
}

func (f fakePermissionRepo) GetOwnerTeamID(
	ctx context.Context,
	entityType meta.EntityType,
	entityID int64,
) (int64, error) {
	if f.getOwnerTeamIDFunc != nil {
		return f.getOwnerTeamIDFunc(ctx, entityType, entityID)
	}
	panic("GetOwnerTeamID not implemented")
}

func (f fakePermissionRepo) GetGranteeTeamID(
	ctx context.Context,
	entityType meta.EntityType,
	entityID int64,
) (int64, error) {
	if f.getGranteeTeamIDFunc != nil {
		return f.getGranteeTeamIDFunc(ctx, entityType, entityID)
	}
	panic("GetGranteeTeamID not implemented")
}

func (f fakePermissionRepo) IsUserInTeam(ctx context.Context, userID, teamID int64) (bool, error) {
	if f.isUserInTeamFunc != nil {
		return f.isUserInTeamFunc(ctx, userID, teamID)
	}
	panic("IsUserInTeam not implemented")
}

// --- Fake Entity ---

type fakeEntity struct {
	id         int64
	entityType meta.EntityType
}

func (e fakeEntity) GetID() int64             { return e.id }
func (e fakeEntity) GetType() meta.EntityType { return e.entityType }
