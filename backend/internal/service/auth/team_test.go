package auth

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/amyasnikov/infrabuf/internal/api/rest/queryparams"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/team"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/internal/service/authz"
)

var teamSuperuserCaller = user.User{ID: 1, IsSuperuser: true}

func TestTeamService_Create(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()

	teamRepo := fakeTeamRepo{
		createFunc: func(ctx context.Context, tm team.Team) (meta.WithMeta[team.Team], error) {
			assert.Equal(t, user.IdentitySourceLocal, tm.IdentitySource)
			assert.True(t, tm.AllowCreateInfra)
			tm.ID = 10
			return meta.NewMeta(tm, now, now), nil
		},
	}
	uow := fakeTeamUoW{teamRepo: teamRepo}
	svc := NewTeamService(fakeWithTeamUoW(uow, nil), fakeWithTeamUoW(uow, nil), authz.NewAuthorizer(false))

	resp, err := svc.Create(ctx, teamSuperuserCaller, TeamCreateRequest{
		ShortName:        "PLAT",
		FullName:         "Platform Engineering",
		AllowCreateInfra: true,
	})
	assert.NoError(t, err)
	assert.Equal(t, int64(10), resp.ID)
	assert.Equal(t, "PLAT", resp.ShortName)
}

func TestMapTeamDTOExternalIdentity(t *testing.T) {
	dto := mapTeamDTO(meta.WithMeta[team.Team]{Obj: team.Team{
		IdentitySource:   user.IdentitySourceLDAP,
		ExternalID:       "cn=platform,ou=groups",
		AllowCreateInfra: true,
	}})
	assert.True(t, dto.AllowCreateInfra)
	assert.Equal(t, "ldap", dto.IdentitySource)
	assert.Equal(t, "cn=platform,ou=groups", dto.ExternalID)
}

func TestTeamService_CreateValidationError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	uow := fakeTeamUoW{teamRepo: fakeTeamRepo{}}
	svc := NewTeamService(fakeWithTeamUoW(uow, nil), fakeWithTeamUoW(uow, nil), authz.NewAuthorizer(false))

	_, err := svc.Create(ctx, teamSuperuserCaller, TeamCreateRequest{
		ShortName: "1invalid",
		FullName:  "Some team",
	})
	meta.AssertValidationErrorContains(t, err, "must start with a letter")
}

func TestTeamService_List(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	teams := []meta.WithMeta[team.Team]{
		meta.NewMeta(team.Team{ID: 1, ShortName: "ALPHA", FullName: "Alpha Team"}, now, now),
		meta.NewMeta(team.Team{ID: 2, ShortName: "BETA", FullName: "Beta Team"}, now, now),
	}

	teamRepo := fakeTeamRepo{
		countFunc: func(ctx context.Context, opts ...repository.QueryOption) (int, error) {
			return len(teams), nil
		},
		getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[team.Team], error) {
			return teams, nil
		},
	}
	uow := fakeTeamUoW{teamRepo: teamRepo}
	svc := NewTeamService(fakeWithTeamUoW(uow, nil), fakeWithTeamUoW(uow, nil), authz.NewAuthorizer(false))

	qset := &queryparams.TeamQSet{}
	qset.Update(map[string]any{"page": 1, "size": 10})
	res, err := svc.List(ctx, qset)
	assert.NoError(t, err)
	assert.Equal(t, 2, res.Total)
	assert.Len(t, res.Items, 2)
	assert.Equal(t, "ALPHA", res.Items[0].ShortName)
	assert.Equal(t, "BETA", res.Items[1].ShortName)
}

func TestTeamService_ListPropagatesError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	teamRepo := fakeTeamRepo{
		countFunc: func(ctx context.Context, opts ...repository.QueryOption) (int, error) {
			return 0, errors.New("count failed")
		},
	}
	uow := fakeTeamUoW{teamRepo: teamRepo}
	svc := NewTeamService(fakeWithTeamUoW(uow, nil), fakeWithTeamUoW(uow, nil), authz.NewAuthorizer(false))

	qset := &queryparams.TeamQSet{}
	qset.Update(map[string]any{"page": 1, "size": 10})
	_, err := svc.List(ctx, qset)
	assert.ErrorContains(t, err, "count failed")
}

func TestTeamService_GetByID(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	tm := team.Team{ID: 5, ShortName: "PLAT", FullName: "Platform Team"}

	teamRepo := fakeTeamRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[team.Team], error) {
			return meta.NewMeta(tm, now, now), nil
		},
	}
	uow := fakeTeamUoW{teamRepo: teamRepo}
	svc := NewTeamService(fakeWithTeamUoW(uow, nil), fakeWithTeamUoW(uow, nil), authz.NewAuthorizer(false))

	res, err := svc.GetByID(ctx, 5)
	assert.NoError(t, err)
	assert.Equal(t, int64(5), res.ID)
	assert.Equal(t, "PLAT", res.ShortName)
	assert.Equal(t, "Platform Team", res.FullName)
}

func TestTeamService_Update(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	tm := team.Team{ID: 1, ShortName: "OLD", FullName: "Old Team"}

	var updatedTeam team.Team
	var updatedFields []repository.TeamField
	teamRepo := fakeTeamRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[team.Team], error) {
			return meta.NewMeta(tm, now, now), nil
		},
		updateFunc: func(ctx context.Context, t team.Team, fields ...repository.TeamField) error {
			updatedTeam = t
			updatedFields = fields
			return nil
		},
	}
	uow := fakeTeamUoW{teamRepo: teamRepo}
	svc := NewTeamService(fakeWithTeamUoW(uow, nil), fakeWithTeamUoW(uow, nil), authz.NewAuthorizer(false))

	newName := "NEW"
	err := svc.Update(ctx, teamSuperuserCaller, 1, TeamUpdateRequest{
		ShortName: &newName,
	})
	assert.NoError(t, err)
	assert.Equal(t, "NEW", updatedTeam.ShortName)
	assert.Equal(t, "Old Team", updatedTeam.FullName)
	assert.Equal(t, []repository.TeamField{repository.TeamFieldShortName}, updatedFields)
}

func TestTeamService_UpdateFullName(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	tm := team.Team{ID: 1, ShortName: "PLAT", FullName: "Old Name"}

	var updatedTeam team.Team
	var updatedFields []repository.TeamField
	teamRepo := fakeTeamRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[team.Team], error) {
			return meta.NewMeta(tm, now, now), nil
		},
		updateFunc: func(ctx context.Context, t team.Team, fields ...repository.TeamField) error {
			updatedTeam = t
			updatedFields = fields
			return nil
		},
	}
	uow := fakeTeamUoW{teamRepo: teamRepo}
	svc := NewTeamService(fakeWithTeamUoW(uow, nil), fakeWithTeamUoW(uow, nil), authz.NewAuthorizer(false))

	newFullName := "New Full Name"
	err := svc.Update(ctx, teamSuperuserCaller, 1, TeamUpdateRequest{
		FullName: &newFullName,
	})
	assert.NoError(t, err)
	assert.Equal(t, "PLAT", updatedTeam.ShortName)
	assert.Equal(t, "New Full Name", updatedTeam.FullName)
	assert.Equal(t, []repository.TeamField{repository.TeamFieldFullName}, updatedFields)
}

func TestTeamService_UpdateNoChanges(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	tm := team.Team{ID: 1, ShortName: "PLAT", FullName: "Platform"}

	teamRepo := fakeTeamRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[team.Team], error) {
			return meta.NewMeta(tm, now, now), nil
		},
	}
	uow := fakeTeamUoW{teamRepo: teamRepo}
	svc := NewTeamService(fakeWithTeamUoW(uow, nil), fakeWithTeamUoW(uow, nil), authz.NewAuthorizer(false))

	err := svc.Update(ctx, teamSuperuserCaller, 1, TeamUpdateRequest{})
	meta.AssertValidationErrorContains(t, err, "no changes")
}

func TestTeamService_Delete(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	var deletedID int64
	teamRepo := fakeTeamRepo{
		deleteFunc: func(ctx context.Context, id int64) error {
			deletedID = id
			return nil
		},
	}
	uow := fakeTeamUoW{teamRepo: teamRepo}
	svc := NewTeamService(fakeWithTeamUoW(uow, nil), fakeWithTeamUoW(uow, nil), authz.NewAuthorizer(false))

	err := svc.Delete(ctx, teamSuperuserCaller, 42)
	assert.NoError(t, err)
	assert.Equal(t, int64(42), deletedID)
}

func TestTeamService_DeletePropagatesError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	teamRepo := fakeTeamRepo{
		deleteFunc: func(ctx context.Context, id int64) error {
			return errors.New("delete failed")
		},
	}
	uow := fakeTeamUoW{teamRepo: teamRepo}
	svc := NewTeamService(fakeWithTeamUoW(uow, nil), fakeWithTeamUoW(uow, nil), authz.NewAuthorizer(false))

	err := svc.Delete(ctx, teamSuperuserCaller, 1)
	assert.ErrorContains(t, err, "delete failed")
}

func TestTeamService_ListMembers(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	tm := team.Team{ID: 1, ShortName: "PLAT", FullName: "Platform"}
	members := []meta.WithMeta[user.User]{
		meta.NewMeta(user.User{ID: 10, Username: "alice", Email: "alice@example.com"}, now, now),
		meta.NewMeta(user.User{ID: 20, Username: "bob", Email: "bob@example.com"}, now, now),
	}

	teamRepo := fakeTeamRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[team.Team], error) {
			return meta.NewMeta(tm, now, now), nil
		},
		getMembersFunc: func(ctx context.Context, teamID int64) ([]meta.WithMeta[user.User], error) {
			return members, nil
		},
	}
	uow := fakeTeamUoW{teamRepo: teamRepo}
	svc := NewTeamService(fakeWithTeamUoW(uow, nil), fakeWithTeamUoW(uow, nil), authz.NewAuthorizer(false))

	res, err := svc.ListMembers(ctx, 1)
	assert.NoError(t, err)
	assert.Len(t, res, 2)
	assert.Equal(t, "alice", res[0].Username)
	assert.Equal(t, "bob", res[1].Username)
}

func TestTeamService_ListMembersTeamNotFound(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	teamRepo := fakeTeamRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[team.Team], error) {
			return meta.WithMeta[team.Team]{}, errors.New("team not found")
		},
	}
	uow := fakeTeamUoW{teamRepo: teamRepo}
	svc := NewTeamService(fakeWithTeamUoW(uow, nil), fakeWithTeamUoW(uow, nil), authz.NewAuthorizer(false))

	_, err := svc.ListMembers(ctx, 999)
	assert.ErrorContains(t, err, "team not found")
}

func TestTeamService_AddMembers(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	tm := team.Team{ID: 1, ShortName: "PLAT", FullName: "Platform"}

	var added []repository.TeamMembership
	teamRepo := fakeTeamRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[team.Team], error) {
			return meta.NewMeta(tm, now, now), nil
		},
		addMembersFunc: func(ctx context.Context, memberships []repository.TeamMembership) error {
			added = memberships
			return nil
		},
	}
	uow := fakeTeamUoW{teamRepo: teamRepo}
	svc := NewTeamService(fakeWithTeamUoW(uow, nil), fakeWithTeamUoW(uow, nil), authz.NewAuthorizer(false))

	err := svc.AddMembers(ctx, teamSuperuserCaller, 1, TeamMembersRequest{UserIDs: []int64{10, 20}})
	assert.NoError(t, err)
	assert.Equal(t, []repository.TeamMembership{{UserID: 10, TeamID: 1}, {UserID: 20, TeamID: 1}}, added)
}

func TestTeamService_AddMembersTeamNotFound(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	teamRepo := fakeTeamRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[team.Team], error) {
			return meta.WithMeta[team.Team]{}, errors.New("team not found")
		},
	}
	uow := fakeTeamUoW{teamRepo: teamRepo}
	svc := NewTeamService(fakeWithTeamUoW(uow, nil), fakeWithTeamUoW(uow, nil), authz.NewAuthorizer(false))

	err := svc.AddMembers(ctx, teamSuperuserCaller, 999, TeamMembersRequest{UserIDs: []int64{1}})
	assert.ErrorContains(t, err, "team not found")
}

func TestTeamService_AddMembersUserNotFound(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	tm := team.Team{ID: 1, ShortName: "PLAT", FullName: "Platform"}

	teamRepo := fakeTeamRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[team.Team], error) {
			return meta.NewMeta(tm, now, now), nil
		},
		addMembersFunc: func(ctx context.Context, memberships []repository.TeamMembership) error {
			return meta.NewEntityValErrorGeneral("TeamUsers", "one or more users not found")
		},
	}
	uow := fakeTeamUoW{teamRepo: teamRepo}
	svc := NewTeamService(fakeWithTeamUoW(uow, nil), fakeWithTeamUoW(uow, nil), authz.NewAuthorizer(false))

	err := svc.AddMembers(ctx, teamSuperuserCaller, 1, TeamMembersRequest{UserIDs: []int64{99}})
	meta.AssertValidationErrorContains(t, err, "users not found")
}

func TestTeamService_RemoveMembers(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	tm := team.Team{ID: 1, ShortName: "PLAT", FullName: "Platform"}

	var removed []repository.TeamMembership
	teamRepo := fakeTeamRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[team.Team], error) {
			return meta.NewMeta(tm, now, now), nil
		},
		removeMembersFunc: func(ctx context.Context, memberships []repository.TeamMembership) error {
			removed = memberships
			return nil
		},
	}
	uow := fakeTeamUoW{teamRepo: teamRepo}
	svc := NewTeamService(fakeWithTeamUoW(uow, nil), fakeWithTeamUoW(uow, nil), authz.NewAuthorizer(false))

	err := svc.RemoveMembers(ctx, teamSuperuserCaller, 1, TeamMembersRequest{UserIDs: []int64{10}})
	assert.NoError(t, err)
	assert.Equal(t, []repository.TeamMembership{{UserID: 10, TeamID: 1}}, removed)
}

func TestTeamService_RemoveMembersTeamNotFound(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	teamRepo := fakeTeamRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[team.Team], error) {
			return meta.WithMeta[team.Team]{}, errors.New("team not found")
		},
	}
	uow := fakeTeamUoW{teamRepo: teamRepo}
	svc := NewTeamService(fakeWithTeamUoW(uow, nil), fakeWithTeamUoW(uow, nil), authz.NewAuthorizer(false))

	err := svc.RemoveMembers(ctx, teamSuperuserCaller, 999, TeamMembersRequest{UserIDs: []int64{1}})
	assert.ErrorContains(t, err, "team not found")
}

func TestTeamService_UpdateAllowCreateInfra(t *testing.T) {
	t.Parallel()
	for _, allowed := range []bool{true, false} {
		t.Run(fmt.Sprint(allowed), func(t *testing.T) {
			tm := team.Team{ID: 1, ShortName: "PLAT", FullName: "Platform", AllowCreateInfra: !allowed}
			repo := fakeTeamRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[team.Team], error) {
					return meta.WithMeta[team.Team]{Obj: tm}, nil
				},
				updateFunc: func(ctx context.Context, updated team.Team, fields ...repository.TeamField) error {
					tm.AllowCreateInfra = allowed
					assert.Equal(t, tm, updated)
					assert.Equal(t, []repository.TeamField{repository.TeamFieldAllowCreateInfra}, fields)
					return nil
				},
			}
			uow := fakeTeamUoW{teamRepo: repo}
			svc := NewTeamService(fakeWithTeamUoW(uow, nil), fakeWithTeamUoW(uow, nil), authz.NewAuthorizer(false))
			assert.NoError(t, svc.Update(context.Background(), teamSuperuserCaller, tm.ID, TeamUpdateRequest{
				AllowCreateInfra: &allowed,
			}))
		})
	}
}
