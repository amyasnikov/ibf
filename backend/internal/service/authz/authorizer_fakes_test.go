package authz

import (
	"context"

	mapset "github.com/deckarep/golang-set/v2"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
)

// --- Fake PermissionRepository ---

type fakePermissionRepo struct {
	getOwnerTeamIDFunc        func(ctx context.Context, entityType meta.EntityType, entityID int64) (int64, error)
	getConsumerTeamIDFunc     func(ctx context.Context, entityType meta.EntityType, entityID int64) (int64, error)
	getAllConsumerTeamIDsFunc func(ctx context.Context, entityType meta.EntityType, entityID int64) ([]int64, error)
	isUserInTeamsFunc         func(ctx context.Context, userID int64, teamIDs ...int64) (bool, error)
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

func (f fakePermissionRepo) GetConsumerTeamID(
	ctx context.Context,
	entityType meta.EntityType,
	entityID int64,
) (int64, error) {
	if f.getConsumerTeamIDFunc != nil {
		return f.getConsumerTeamIDFunc(ctx, entityType, entityID)
	}
	panic("GetConsumerTeamID not implemented")
}

func (f fakePermissionRepo) GetAllConsumerTeamIDs(
	ctx context.Context,
	entityType meta.EntityType,
	entityID int64,
) ([]int64, error) {
	if f.getAllConsumerTeamIDsFunc != nil {
		return f.getAllConsumerTeamIDsFunc(ctx, entityType, entityID)
	}
	panic("GetAllConsumerTeamIDs not implemented")
}

func (f fakePermissionRepo) GetUserTeamIDs(_ context.Context, _ int64) (mapset.Set[int64], error) {
	panic("GetUserTeamIDs not implemented")
}

func (f fakePermissionRepo) IsUserInTeams(ctx context.Context, userID int64, teamIDs ...int64) (bool, error) {
	if f.isUserInTeamsFunc != nil {
		return f.isUserInTeamsFunc(ctx, userID, teamIDs...)
	}
	panic("IsUserInTeams not implemented")
}

// --- Fake Entity ---

type fakeEntity struct {
	id         int64
	entityType meta.EntityType
}

func (e fakeEntity) GetID() int64             { return e.id }
func (e fakeEntity) GetType() meta.EntityType { return e.entityType }
