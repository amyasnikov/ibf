package authz

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/domain/user"
)

func superuser() user.User {
	return user.User{ID: 1, IsSuperuser: true}
}

func regularUser(id int64) user.User {
	return user.User{ID: id, IsSuperuser: false}
}

func entity(id int64, t meta.EntityType) fakeEntity {
	return fakeEntity{id: id, entityType: t}
}

func enabledAuthorizer() *Authorizer {
	return NewAuthorizer(false)
}

func disabledAuthorizer() *Authorizer {
	return NewAuthorizer(true)
}

// --- RequireSuperuser ---

func TestBypass(t *testing.T) {
	t.Parallel()
	assert.True(t, disabledAuthorizer().Bypass(regularUser(1)))
	assert.True(t, enabledAuthorizer().Bypass(superuser()))
	assert.False(t, enabledAuthorizer().Bypass(regularUser(1)))
}

func TestRequireSuperuser_Allowed(t *testing.T) {
	t.Parallel()
	err := enabledAuthorizer().RequireSuperuser(context.Background(), superuser())
	assert.NoError(t, err)
}

func TestRequireSuperuser_Rejected(t *testing.T) {
	t.Parallel()
	err := enabledAuthorizer().RequireSuperuser(context.Background(), regularUser(1))
	assert.ErrorContains(t, err, "only superusers")
}

func TestRequireSuperuser_DisabledBypasses(t *testing.T) {
	t.Parallel()
	err := disabledAuthorizer().RequireSuperuser(context.Background(), regularUser(1))
	assert.NoError(t, err)
}

func TestRequireAnyTeam(t *testing.T) {
	t.Parallel()

	repo := fakePermissionRepo{isUserInTeamsFunc: func(
		_ context.Context, userID int64, teamIDs ...int64,
	) (bool, error) {
		assert.Equal(t, []int64{10, 20}, teamIDs)
		return userID == 5, nil
	}}
	assert.NoError(t, enabledAuthorizer().RequireAnyTeam(
		context.Background(), repo, regularUser(5), 10, 20,
	))
	assert.ErrorContains(t, enabledAuthorizer().RequireAnyTeam(
		context.Background(), repo, regularUser(6), 10, 20,
	), "owns the job")
	assert.NoError(t, enabledAuthorizer().RequireAnyTeam(
		context.Background(), fakePermissionRepo{}, superuser(), 10,
	))
	assert.NoError(t, disabledAuthorizer().RequireAnyTeam(
		context.Background(), fakePermissionRepo{}, regularUser(6), 10,
	))
}

// --- RequireOwner ---

func TestRequireOwner_SuperuserBypasses(t *testing.T) {
	t.Parallel()
	repo := fakePermissionRepo{}
	err := enabledAuthorizer().RequireOwner(context.Background(), repo, superuser(), entity(10, meta.EntityTypeDataSource))
	assert.NoError(t, err)
}

func TestRequireOwner_DisabledBypasses(t *testing.T) {
	t.Parallel()
	repo := fakePermissionRepo{}
	err := disabledAuthorizer().RequireOwner(context.Background(), repo, regularUser(5), entity(10, meta.EntityTypeDataSource))
	assert.NoError(t, err)
}

func TestRequireOwner_UserInOwnerTeam(t *testing.T) {
	t.Parallel()
	repo := fakePermissionRepo{
		getOwnerTeamIDFunc: func(_ context.Context, _ meta.EntityType, _ int64) (int64, error) {
			return 100, nil
		},
		isUserInTeamsFunc: func(_ context.Context, userID int64, teamIDs ...int64) (bool, error) {
			return userID == 5 && teamIDs[0] == 100, nil
		},
	}
	err := enabledAuthorizer().RequireOwner(context.Background(), repo, regularUser(5), entity(10, meta.EntityTypeDataSource))
	assert.NoError(t, err)
}

func TestRequireOwner_UserNotInOwnerTeam(t *testing.T) {
	t.Parallel()
	repo := fakePermissionRepo{
		getOwnerTeamIDFunc: func(_ context.Context, _ meta.EntityType, _ int64) (int64, error) {
			return 100, nil
		},
		isUserInTeamsFunc: func(_ context.Context, _ int64, _ ...int64) (bool, error) {
			return false, nil
		},
	}
	err := enabledAuthorizer().RequireOwner(context.Background(), repo, regularUser(5), entity(10, meta.EntityTypeDataSource))
	assert.Error(t, err)
	assert.ErrorContains(t, err, "not in the team that owns")
}

func TestRequireOwner_GetOwnerTeamIDError(t *testing.T) {
	t.Parallel()
	dbErr := errors.New("db connection failed")
	repo := fakePermissionRepo{
		getOwnerTeamIDFunc: func(_ context.Context, _ meta.EntityType, _ int64) (int64, error) {
			return 0, dbErr
		},
	}
	err := enabledAuthorizer().RequireOwner(context.Background(), repo, regularUser(5), entity(10, meta.EntityTypeDataSource))
	assert.ErrorIs(t, err, dbErr)
}

func TestRequireOwner_IsUserInTeamError(t *testing.T) {
	t.Parallel()
	dbErr := errors.New("db connection failed")
	repo := fakePermissionRepo{
		getOwnerTeamIDFunc: func(_ context.Context, _ meta.EntityType, _ int64) (int64, error) {
			return 100, nil
		},
		isUserInTeamsFunc: func(_ context.Context, _ int64, _ ...int64) (bool, error) {
			return false, dbErr
		},
	}
	err := enabledAuthorizer().RequireOwner(context.Background(), repo, regularUser(5), entity(10, meta.EntityTypeDataSource))
	assert.ErrorIs(t, err, dbErr)
}

func TestRequireOwner_PassesEntityTypeAndID(t *testing.T) {
	t.Parallel()
	var capturedType meta.EntityType
	var capturedID int64
	repo := fakePermissionRepo{
		getOwnerTeamIDFunc: func(_ context.Context, et meta.EntityType, eid int64) (int64, error) {
			capturedType = et
			capturedID = eid
			return 100, nil
		},
		isUserInTeamsFunc: func(_ context.Context, _ int64, _ ...int64) (bool, error) {
			return true, nil
		},
	}
	err := enabledAuthorizer().RequireOwner(context.Background(), repo, regularUser(5), entity(42, meta.EntityTypeDataFile))
	assert.NoError(t, err)
	assert.Equal(t, meta.EntityTypeDataFile, capturedType)
	assert.Equal(t, int64(42), capturedID)
}

func TestRequireOwner_WithOwningTeamIDSkipsRepoLookup(t *testing.T) {
	t.Parallel()
	repoCalled := false
	repo := fakePermissionRepo{
		getOwnerTeamIDFunc: func(_ context.Context, _ meta.EntityType, _ int64) (int64, error) {
			repoCalled = true
			return 0, errors.New("should not be called")
		},
		isUserInTeamsFunc: func(_ context.Context, userID int64, teamIDs ...int64) (bool, error) {
			return userID == 5 && teamIDs[0] == 300, nil
		},
	}
	err := enabledAuthorizer().RequireOwner(
		context.Background(), repo, regularUser(5), entity(10, meta.EntityTypeDataSource),
		WithOwningTeamID(300),
	)
	assert.NoError(t, err)
	assert.False(t, repoCalled)
}

func TestRequireOwner_WithOwningTeamIDStillChecksTeamMembership(t *testing.T) {
	t.Parallel()
	repo := fakePermissionRepo{
		isUserInTeamsFunc: func(_ context.Context, _ int64, _ ...int64) (bool, error) {
			return false, nil
		},
	}
	err := enabledAuthorizer().RequireOwner(
		context.Background(), repo, regularUser(5), entity(10, meta.EntityTypeDataSource),
		WithOwningTeamID(300),
	)
	assert.Error(t, err)
	assert.ErrorContains(t, err, "not in the team that owns")
}

// --- RequireScopeConsumer ---

func TestRequireScopeConsumer_SuperuserBypasses(t *testing.T) {
	t.Parallel()
	repo := fakePermissionRepo{}
	err := enabledAuthorizer().RequireScopeConsumer(context.Background(), repo, superuser(), entity(10, meta.EntityTypeBlock))
	assert.NoError(t, err)
}

func TestRequireScopeConsumer_DisabledBypasses(t *testing.T) {
	t.Parallel()
	repo := fakePermissionRepo{}
	err := disabledAuthorizer().RequireScopeConsumer(context.Background(), repo, regularUser(5), entity(10, meta.EntityTypeBlock))
	assert.NoError(t, err)
}

func TestRequireScopeConsumer_UserIsInfraOwner(t *testing.T) {
	t.Parallel()
	repo := fakePermissionRepo{
		getOwnerTeamIDFunc: func(_ context.Context, _ meta.EntityType, _ int64) (int64, error) {
			return 100, nil
		},
		isUserInTeamsFunc: func(_ context.Context, userID int64, teamIDs ...int64) (bool, error) {
			return userID == 5 && teamIDs[0] == 100, nil
		},
	}
	err := enabledAuthorizer().RequireScopeConsumer(context.Background(), repo, regularUser(5), entity(10, meta.EntityTypeBlock))
	assert.NoError(t, err)
}

func TestRequireScopeConsumer_UserIsConsumer(t *testing.T) {
	t.Parallel()
	repo := fakePermissionRepo{
		getOwnerTeamIDFunc: func(_ context.Context, _ meta.EntityType, _ int64) (int64, error) {
			return 100, nil
		},
		isUserInTeamsFunc: func(_ context.Context, userID int64, teamIDs ...int64) (bool, error) {
			return teamIDs[0] == 200 && userID == 5, nil
		},
		getConsumerTeamIDFunc: func(_ context.Context, _ meta.EntityType, _ int64) (int64, error) {
			return 200, nil
		},
	}
	err := enabledAuthorizer().RequireScopeConsumer(context.Background(), repo, regularUser(5), entity(10, meta.EntityTypeBlock))
	assert.NoError(t, err)
}

func TestRequireScopeConsumer_UserIsNeitherOwnerNorConsumer(t *testing.T) {
	t.Parallel()
	repo := fakePermissionRepo{
		getOwnerTeamIDFunc: func(_ context.Context, _ meta.EntityType, _ int64) (int64, error) {
			return 100, nil
		},
		isUserInTeamsFunc: func(_ context.Context, _ int64, _ ...int64) (bool, error) {
			return false, nil
		},
		getConsumerTeamIDFunc: func(_ context.Context, _ meta.EntityType, _ int64) (int64, error) {
			return 200, nil
		},
	}
	err := enabledAuthorizer().RequireScopeConsumer(context.Background(), repo, regularUser(5), entity(10, meta.EntityTypeBlock))
	assert.Error(t, err)
	assert.ErrorContains(t, err, "not in the team that is granted access")
}

func TestRequireScopeConsumer_GetOwnerTeamIDNonAuthzError(t *testing.T) {
	t.Parallel()
	dbErr := errors.New("db connection failed")
	repo := fakePermissionRepo{
		getOwnerTeamIDFunc: func(_ context.Context, _ meta.EntityType, _ int64) (int64, error) {
			return 0, dbErr
		},
	}
	err := enabledAuthorizer().RequireScopeConsumer(context.Background(), repo, regularUser(5), entity(10, meta.EntityTypeBlock))
	assert.ErrorIs(t, err, dbErr)
}

func TestRequireScopeConsumer_GetConsumerTeamIDError(t *testing.T) {
	t.Parallel()
	dbErr := errors.New("db connection failed")
	repo := fakePermissionRepo{
		getOwnerTeamIDFunc: func(_ context.Context, _ meta.EntityType, _ int64) (int64, error) {
			return 100, nil
		},
		isUserInTeamsFunc: func(_ context.Context, _ int64, _ ...int64) (bool, error) {
			return false, nil
		},
		getConsumerTeamIDFunc: func(_ context.Context, _ meta.EntityType, _ int64) (int64, error) {
			return 0, dbErr
		},
	}
	err := enabledAuthorizer().RequireScopeConsumer(context.Background(), repo, regularUser(5), entity(10, meta.EntityTypeBlock))
	assert.ErrorIs(t, err, dbErr)
}

func TestRequireScopeConsumer_IsUserInTeamErrorOnConsumerCheck(t *testing.T) {
	t.Parallel()
	dbErr := errors.New("db connection failed")
	callCount := 0
	repo := fakePermissionRepo{
		getOwnerTeamIDFunc: func(_ context.Context, _ meta.EntityType, _ int64) (int64, error) {
			return 100, nil
		},
		isUserInTeamsFunc: func(_ context.Context, _ int64, _ ...int64) (bool, error) {
			callCount++
			if callCount == 1 {
				return false, nil
			}
			return false, dbErr
		},
		getConsumerTeamIDFunc: func(_ context.Context, _ meta.EntityType, _ int64) (int64, error) {
			return 200, nil
		},
	}
	err := enabledAuthorizer().RequireScopeConsumer(context.Background(), repo, regularUser(5), entity(10, meta.EntityTypeBlock))
	assert.ErrorIs(t, err, dbErr)
}

func TestRequireScopeConsumer_WithOwningTeamIDPassedToInfraOwnerCheck(t *testing.T) {
	t.Parallel()
	ownerRepoCalled := false
	repo := fakePermissionRepo{
		getOwnerTeamIDFunc: func(_ context.Context, _ meta.EntityType, _ int64) (int64, error) {
			ownerRepoCalled = true
			return 0, errors.New("should not be called")
		},
		isUserInTeamsFunc: func(_ context.Context, userID int64, teamIDs ...int64) (bool, error) {
			return userID == 5 && teamIDs[0] == 300, nil
		},
	}
	err := enabledAuthorizer().RequireScopeConsumer(
		context.Background(), repo, regularUser(5), entity(10, meta.EntityTypeBlock),
		WithOwningTeamID(300),
	)
	assert.NoError(t, err)
	assert.False(t, ownerRepoCalled)
}

func TestRequireScopeConsumer_WithConsumerTeamIDSkipsRepoLookup(t *testing.T) {
	t.Parallel()
	consumerRepoCalled := false
	repo := fakePermissionRepo{
		getOwnerTeamIDFunc: func(_ context.Context, _ meta.EntityType, _ int64) (int64, error) {
			return 100, nil
		},
		isUserInTeamsFunc: func(_ context.Context, userID int64, teamIDs ...int64) (bool, error) {
			return teamIDs[0] == 400 && userID == 5, nil
		},
		getConsumerTeamIDFunc: func(_ context.Context, _ meta.EntityType, _ int64) (int64, error) {
			consumerRepoCalled = true
			return 0, errors.New("should not be called")
		},
	}
	err := enabledAuthorizer().RequireScopeConsumer(
		context.Background(), repo, regularUser(5), entity(10, meta.EntityTypeBlock),
		WithConsumerTeamID(400),
	)
	assert.NoError(t, err)
	assert.False(t, consumerRepoCalled)
}

func TestRequireScopeConsumer_WithConsumerTeamIDStillChecksTeamMembership(t *testing.T) {
	t.Parallel()
	repo := fakePermissionRepo{
		getOwnerTeamIDFunc: func(_ context.Context, _ meta.EntityType, _ int64) (int64, error) {
			return 100, nil
		},
		isUserInTeamsFunc: func(_ context.Context, _ int64, _ ...int64) (bool, error) {
			return false, nil
		},
	}
	err := enabledAuthorizer().RequireScopeConsumer(
		context.Background(), repo, regularUser(5), entity(10, meta.EntityTypeBlock),
		WithConsumerTeamID(400),
	)
	assert.Error(t, err)
	assert.ErrorContains(t, err, "not in the team that is granted access")
}

func TestRequireScopeConsumer_WithBothOptions(t *testing.T) {
	t.Parallel()
	ownerRepoCalled := false
	consumerRepoCalled := false
	repo := fakePermissionRepo{
		getOwnerTeamIDFunc: func(_ context.Context, _ meta.EntityType, _ int64) (int64, error) {
			ownerRepoCalled = true
			return 0, errors.New("should not be called")
		},
		isUserInTeamsFunc: func(_ context.Context, userID int64, teamIDs ...int64) (bool, error) {
			return teamIDs[0] == 400 && userID == 5, nil
		},
		getConsumerTeamIDFunc: func(_ context.Context, _ meta.EntityType, _ int64) (int64, error) {
			consumerRepoCalled = true
			return 0, errors.New("should not be called")
		},
	}
	err := enabledAuthorizer().RequireScopeConsumer(
		context.Background(), repo, regularUser(5), entity(10, meta.EntityTypeBlock),
		WithOwningTeamID(300), WithConsumerTeamID(400),
	)
	assert.NoError(t, err)
	assert.False(t, ownerRepoCalled)
	assert.False(t, consumerRepoCalled)
}

// --- RequireAnyConsumer ---

func TestRequireAnyConsumer_SuperuserBypasses(t *testing.T) {
	t.Parallel()
	repo := fakePermissionRepo{}
	err := enabledAuthorizer().RequireAnyConsumer(context.Background(), repo, superuser(), entity(10, meta.EntityTypeInfra))
	assert.NoError(t, err)
}

func TestRequireAnyConsumer_DisabledBypasses(t *testing.T) {
	t.Parallel()
	repo := fakePermissionRepo{}
	err := disabledAuthorizer().RequireAnyConsumer(context.Background(), repo, regularUser(5), entity(10, meta.EntityTypeInfra))
	assert.NoError(t, err)
}

func TestRequireAnyConsumer_UserIsInfraOwner(t *testing.T) {
	t.Parallel()
	getAllCalled := false
	repo := fakePermissionRepo{
		getOwnerTeamIDFunc: func(_ context.Context, _ meta.EntityType, _ int64) (int64, error) {
			return 100, nil
		},
		isUserInTeamsFunc: func(_ context.Context, userID int64, teamIDs ...int64) (bool, error) {
			return userID == 5 && teamIDs[0] == 100, nil
		},
		getAllConsumerTeamIDsFunc: func(_ context.Context, _ meta.EntityType, _ int64) ([]int64, error) {
			getAllCalled = true
			return []int64{200, 300}, nil
		},
	}
	err := enabledAuthorizer().RequireAnyConsumer(context.Background(), repo, regularUser(5), entity(10, meta.EntityTypeInfra))
	assert.NoError(t, err)
	assert.False(t, getAllCalled)
}

func TestRequireAnyConsumer_UserIsAnyConsumer(t *testing.T) {
	t.Parallel()
	var capturedTeamIDs []int64
	repo := fakePermissionRepo{
		getOwnerTeamIDFunc: func(_ context.Context, _ meta.EntityType, _ int64) (int64, error) {
			return 100, nil
		},
		getAllConsumerTeamIDsFunc: func(_ context.Context, _ meta.EntityType, _ int64) ([]int64, error) {
			return []int64{200, 300}, nil
		},
		isUserInTeamsFunc: func(_ context.Context, userID int64, teamIDs ...int64) (bool, error) {
			capturedTeamIDs = append([]int64(nil), teamIDs...)
			return userID == 5 && len(teamIDs) == 2 && teamIDs[0] == 200 && teamIDs[1] == 300, nil
		},
	}
	err := enabledAuthorizer().RequireAnyConsumer(context.Background(), repo, regularUser(5), entity(10, meta.EntityTypeInfra))
	assert.NoError(t, err)
	assert.Equal(t, []int64{200, 300}, capturedTeamIDs)
}

func TestRequireAnyConsumer_UserIsNeitherOwnerNorAnyConsumer(t *testing.T) {
	t.Parallel()
	repo := fakePermissionRepo{
		getOwnerTeamIDFunc: func(_ context.Context, _ meta.EntityType, _ int64) (int64, error) {
			return 100, nil
		},
		getAllConsumerTeamIDsFunc: func(_ context.Context, _ meta.EntityType, _ int64) ([]int64, error) {
			return []int64{200, 300}, nil
		},
		isUserInTeamsFunc: func(_ context.Context, _ int64, _ ...int64) (bool, error) {
			return false, nil
		},
	}
	err := enabledAuthorizer().RequireAnyConsumer(context.Background(), repo, regularUser(5), entity(10, meta.EntityTypeInfra))
	assert.Error(t, err)
	assert.ErrorContains(t, err, "not in any of the teams")
}

func TestRequireAnyConsumer_GetOwnerTeamIDNonAuthzError(t *testing.T) {
	t.Parallel()
	dbErr := errors.New("db connection failed")
	getAllCalled := false
	repo := fakePermissionRepo{
		getOwnerTeamIDFunc: func(_ context.Context, _ meta.EntityType, _ int64) (int64, error) {
			return 0, dbErr
		},
		getAllConsumerTeamIDsFunc: func(_ context.Context, _ meta.EntityType, _ int64) ([]int64, error) {
			getAllCalled = true
			return []int64{200}, nil
		},
	}
	err := enabledAuthorizer().RequireAnyConsumer(context.Background(), repo, regularUser(5), entity(10, meta.EntityTypeInfra))
	assert.ErrorIs(t, err, dbErr)
	assert.False(t, getAllCalled)
}

func TestRequireAnyConsumer_GetAllConsumerTeamIDsError(t *testing.T) {
	t.Parallel()
	dbErr := errors.New("db connection failed")
	repo := fakePermissionRepo{
		getOwnerTeamIDFunc: func(_ context.Context, _ meta.EntityType, _ int64) (int64, error) {
			return 100, nil
		},
		isUserInTeamsFunc: func(_ context.Context, _ int64, _ ...int64) (bool, error) {
			return false, nil
		},
		getAllConsumerTeamIDsFunc: func(_ context.Context, _ meta.EntityType, _ int64) ([]int64, error) {
			return nil, dbErr
		},
	}
	err := enabledAuthorizer().RequireAnyConsumer(context.Background(), repo, regularUser(5), entity(10, meta.EntityTypeInfra))
	assert.ErrorIs(t, err, dbErr)
}

func TestRequireAnyConsumer_IsUserInTeamsErrorOnAnyConsumerCheck(t *testing.T) {
	t.Parallel()
	dbErr := errors.New("db connection failed")
	callCount := 0
	repo := fakePermissionRepo{
		getOwnerTeamIDFunc: func(_ context.Context, _ meta.EntityType, _ int64) (int64, error) {
			return 100, nil
		},
		getAllConsumerTeamIDsFunc: func(_ context.Context, _ meta.EntityType, _ int64) ([]int64, error) {
			return []int64{200, 300}, nil
		},
		isUserInTeamsFunc: func(_ context.Context, _ int64, _ ...int64) (bool, error) {
			callCount++
			if callCount == 1 {
				return false, nil
			}
			return false, dbErr
		},
	}
	err := enabledAuthorizer().RequireAnyConsumer(context.Background(), repo, regularUser(5), entity(10, meta.EntityTypeInfra))
	assert.ErrorIs(t, err, dbErr)
}
