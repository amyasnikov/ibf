package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/amyasnikov/infrabuf/internal/api/rest/queryparams"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/internal/service/authz"
)

func TestUserService_Create(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var createdUser user.User

	userRepo := fakeUserRepo{
		createFunc: func(ctx context.Context, u user.User) (meta.WithMeta[user.User], error) {
			u.ID = 42
			createdUser = u
			return meta.NewMeta(u, now, now), nil
		},
	}
	uow := fakeUserUoW{userRepo: userRepo}
	svc := NewUserService(fakeWithUserUoW(uow, nil), fakeWithUserUoW(uow, nil), authz.NewAuthorizer(false))

	caller := user.User{ID: 1, IsSuperuser: true}
	resp, err := svc.Create(ctx, caller, UserCreateRequest{
		Username: "bob",
		Email:    "bob@example.com",
		Password: "securepassword",
	})
	assert.NoError(t, err)
	assert.Equal(t, int64(42), resp.ID)
	assert.Equal(t, "bob", resp.Username)
	assert.NotEmpty(t, createdUser.PasswordHash)
}

func TestMapUserDTOIdentitySource(t *testing.T) {
	dto := mapUserDTO(meta.WithMeta[user.User]{Obj: user.User{IdentitySource: user.IdentitySourceLDAP}})
	assert.Equal(t, "ldap", dto.IdentitySource)
}

func TestUserService_CreateNonSuperuserRejected(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	uow := fakeUserUoW{userRepo: fakeUserRepo{}}
	svc := NewUserService(fakeWithUserUoW(uow, nil), fakeWithUserUoW(uow, nil), authz.NewAuthorizer(false))

	caller := user.User{ID: 1, IsSuperuser: false}
	_, err := svc.Create(ctx, caller, UserCreateRequest{
		Username: "bob",
		Email:    "bob@example.com",
		Password: "securepassword",
	})
	assert.ErrorContains(t, err, "only superusers")
}

func TestUserService_CreateValidationError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	uow := fakeUserUoW{userRepo: fakeUserRepo{}}
	svc := NewUserService(fakeWithUserUoW(uow, nil), fakeWithUserUoW(uow, nil), authz.NewAuthorizer(false))

	caller := user.User{ID: 1, IsSuperuser: true}
	_, err := svc.Create(ctx, caller, UserCreateRequest{
		Username: "bob",
		Email:    "not-an-email",
		Password: "securepassword",
	})
	meta.AssertValidationErrorContains(t, err, "invalid email format")
}

func TestUserService_CreateShortPassword(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	uow := fakeUserUoW{userRepo: fakeUserRepo{}}
	svc := NewUserService(fakeWithUserUoW(uow, nil), fakeWithUserUoW(uow, nil), authz.NewAuthorizer(false))

	caller := user.User{ID: 1, IsSuperuser: true}
	_, err := svc.Create(ctx, caller, UserCreateRequest{
		Username: "bob",
		Email:    "bob@example.com",
		Password: "short",
	})
	meta.AssertValidationErrorContains(t, err, "must be at least 8 characters")
}

func TestUserService_List(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	users := []meta.WithMeta[user.User]{
		meta.NewMeta(user.User{ID: 1, Username: "alice"}, now, now),
		meta.NewMeta(user.User{ID: 2, Username: "bob"}, now, now),
	}

	userRepo := fakeUserRepo{
		countFunc: func(ctx context.Context, opts ...repository.QueryOption) (int, error) {
			return len(users), nil
		},
		getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[user.User], error) {
			return users, nil
		},
	}
	teamRepoCalls := 0
	teamRepo := fakeTeamRepo{
		getTeamLinksByUserIDsFunc: func(
			ctx context.Context,
			userIDs []int64,
		) (map[int64][]meta.Link, error) {
			teamRepoCalls++
			assert.Equal(t, []int64{1, 2}, userIDs)
			return map[int64][]meta.Link{
				1: {{ID: 10, Name: "PLAT"}},
				2: {{ID: 20, Name: "APP"}, {ID: 30, Name: "OPS"}},
			}, nil
		},
	}
	uow := fakeUserUoW{userRepo: userRepo, teamRepo: teamRepo}
	svc := NewUserService(fakeWithUserUoW(uow, nil), fakeWithUserUoW(uow, nil), authz.NewAuthorizer(false))

	qset := &queryparams.UserQSet{}
	qset.Update(map[string]any{"page": 1, "size": 10})
	res, err := svc.List(ctx, qset)
	assert.NoError(t, err)
	assert.Equal(t, 2, res.Total)
	assert.Len(t, res.Items, 2)
	assert.Equal(t, "alice", res.Items[0].Username)
	assert.Equal(t, []meta.Link{{ID: 10, Name: "PLAT"}}, res.Items[0].Teams)
	assert.Equal(t, "bob", res.Items[1].Username)
	assert.Equal(t, []meta.Link{{ID: 20, Name: "APP"}, {ID: 30, Name: "OPS"}}, res.Items[1].Teams)
	assert.Equal(t, 1, teamRepoCalls)
}

func TestUserService_ListPropagatesError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	userRepo := fakeUserRepo{
		countFunc: func(ctx context.Context, opts ...repository.QueryOption) (int, error) {
			return 0, errors.New("count failed")
		},
	}
	uow := fakeUserUoW{userRepo: userRepo}
	svc := NewUserService(fakeWithUserUoW(uow, nil), fakeWithUserUoW(uow, nil), authz.NewAuthorizer(false))

	qset := &queryparams.UserQSet{}
	qset.Update(map[string]any{"page": 1, "size": 10})
	_, err := svc.List(ctx, qset)
	assert.ErrorContains(t, err, "count failed")
}

func TestUserService_GetByID(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	u := user.User{ID: 5, Username: "alice", Email: "alice@example.com"}

	userRepo := fakeUserRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[user.User], error) {
			return meta.NewMeta(u, now, now), nil
		},
	}
	teamRepo := fakeTeamRepo{
		getTeamLinksByUserIDsFunc: func(
			ctx context.Context,
			userIDs []int64,
		) (map[int64][]meta.Link, error) {
			assert.Equal(t, []int64{5}, userIDs)
			return map[int64][]meta.Link{
				5: {{ID: 1, Name: "A"}, {ID: 3, Name: "B"}},
			}, nil
		},
	}
	uow := fakeUserUoW{userRepo: userRepo, teamRepo: teamRepo}
	svc := NewUserService(fakeWithUserUoW(uow, nil), fakeWithUserUoW(uow, nil), authz.NewAuthorizer(false))

	res, err := svc.GetByID(ctx, 5)
	assert.NoError(t, err)
	assert.Equal(t, int64(5), res.ID)
	assert.Equal(t, "alice", res.Username)
	assert.Equal(t, []meta.Link{{ID: 1, Name: "A"}, {ID: 3, Name: "B"}}, res.Teams)
}

func TestUserService_Update(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	u := newTestUser()

	var updatedUser user.User
	var updatedFields []repository.UserField
	userRepo := fakeUserRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[user.User], error) {
			return meta.NewMeta(u, now, now), nil
		},
		updateFunc: func(ctx context.Context, u user.User, fields ...repository.UserField) error {
			updatedUser = u
			updatedFields = fields
			return nil
		},
	}
	uow := fakeUserUoW{userRepo: userRepo}
	svc := NewUserService(fakeWithUserUoW(uow, nil), fakeWithUserUoW(uow, nil), authz.NewAuthorizer(false))

	caller := user.User{ID: 1, IsSuperuser: true}
	newEmail := "newalice@example.com"
	err := svc.Update(ctx, caller, 1, UserUpdateRequest{
		Email: &newEmail,
	})
	assert.NoError(t, err)
	assert.Equal(t, "newalice@example.com", updatedUser.Email)
	assert.Equal(t, []repository.UserField{repository.UserFieldEmail}, updatedFields)
}

func TestUserService_UpdatePassword(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	u := newTestUser()

	var updatedUser user.User
	var updatedFields []repository.UserField
	userRepo := fakeUserRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[user.User], error) {
			return meta.NewMeta(u, now, now), nil
		},
		updateFunc: func(ctx context.Context, u user.User, fields ...repository.UserField) error {
			updatedUser = u
			updatedFields = fields
			return nil
		},
	}
	uow := fakeUserUoW{userRepo: userRepo}
	svc := NewUserService(fakeWithUserUoW(uow, nil), fakeWithUserUoW(uow, nil), authz.NewAuthorizer(false))

	caller := user.User{ID: 1, IsSuperuser: false}
	newPassword := "newsecurepassword"
	err := svc.Update(ctx, caller, 1, UserUpdateRequest{
		Password: &newPassword,
	})
	assert.NoError(t, err)
	assert.NotEqual(t, u.PasswordHash, updatedUser.PasswordHash)
	assert.True(t, updatedUser.CheckPassword("newsecurepassword"))
	assert.Equal(t, []repository.UserField{repository.UserFieldPassword}, updatedFields)
}

func TestUserService_UpdateNonSuperuserCannotEditOthers(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	u := user.User{ID: 2, Username: "bob"}

	userRepo := fakeUserRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[user.User], error) {
			return meta.NewMeta(u, now, now), nil
		},
	}
	uow := fakeUserUoW{userRepo: userRepo}
	svc := NewUserService(fakeWithUserUoW(uow, nil), fakeWithUserUoW(uow, nil), authz.NewAuthorizer(false))

	caller := user.User{ID: 1, IsSuperuser: false}
	newEmail := "hacked@example.com"
	err := svc.Update(ctx, caller, 2, UserUpdateRequest{
		Email: &newEmail,
	})
	assert.ErrorContains(t, err, "only superusers")
}

func TestUserService_UpdateNoChanges(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	u := newTestUser()

	userRepo := fakeUserRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[user.User], error) {
			return meta.NewMeta(u, now, now), nil
		},
	}
	uow := fakeUserUoW{userRepo: userRepo}
	svc := NewUserService(fakeWithUserUoW(uow, nil), fakeWithUserUoW(uow, nil), authz.NewAuthorizer(false))

	caller := user.User{ID: 1, IsSuperuser: true}
	err := svc.Update(ctx, caller, 1, UserUpdateRequest{})
	meta.AssertValidationErrorContains(t, err, "no changes")
}

func TestUserService_UpdateIsSuperuser(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	u := newTestUser()

	var updatedUser user.User
	var updatedFields []repository.UserField
	userRepo := fakeUserRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[user.User], error) {
			return meta.NewMeta(u, now, now), nil
		},
		updateFunc: func(ctx context.Context, u user.User, fields ...repository.UserField) error {
			updatedUser = u
			updatedFields = fields
			return nil
		},
	}
	uow := fakeUserUoW{userRepo: userRepo}
	svc := NewUserService(fakeWithUserUoW(uow, nil), fakeWithUserUoW(uow, nil), authz.NewAuthorizer(false))

	caller := user.User{ID: 99, IsSuperuser: true}
	makeSuperuser := true
	err := svc.Update(ctx, caller, 1, UserUpdateRequest{
		IsSuperuser: &makeSuperuser,
	})
	assert.NoError(t, err)
	assert.True(t, updatedUser.IsSuperuser)
	assert.Equal(t, []repository.UserField{repository.UserFieldIsSuperuser}, updatedFields)
}

func TestUserService_UpdateIsSuperuserNonSuperuserRejected(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	u := newTestUser()

	userRepo := fakeUserRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[user.User], error) {
			return meta.NewMeta(u, now, now), nil
		},
	}
	uow := fakeUserUoW{userRepo: userRepo}
	svc := NewUserService(fakeWithUserUoW(uow, nil), fakeWithUserUoW(uow, nil), authz.NewAuthorizer(false))

	caller := user.User{ID: 1, IsSuperuser: false}
	makeSuperuser := true
	err := svc.Update(ctx, caller, 1, UserUpdateRequest{
		IsSuperuser: &makeSuperuser,
	})
	assert.ErrorContains(t, err, "only superusers")
}

func TestUserService_Delete(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	var deletedID int64
	userRepo := fakeUserRepo{
		deleteFunc: func(ctx context.Context, id int64) error {
			deletedID = id
			return nil
		},
	}
	uow := fakeUserUoW{userRepo: userRepo}
	svc := NewUserService(fakeWithUserUoW(uow, nil), fakeWithUserUoW(uow, nil), authz.NewAuthorizer(false))

	caller := user.User{ID: 1, IsSuperuser: true}
	err := svc.Delete(ctx, caller, 42)
	assert.NoError(t, err)
	assert.Equal(t, int64(42), deletedID)
}

func TestUserService_DeleteNonSuperuserRejected(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	uow := fakeUserUoW{userRepo: fakeUserRepo{}}
	svc := NewUserService(fakeWithUserUoW(uow, nil), fakeWithUserUoW(uow, nil), authz.NewAuthorizer(false))

	caller := user.User{ID: 1, IsSuperuser: false}
	err := svc.Delete(ctx, caller, 42)
	assert.ErrorContains(t, err, "only superusers")
}

func TestUserService_DeletePropagatesError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	userRepo := fakeUserRepo{
		deleteFunc: func(ctx context.Context, id int64) error {
			return errors.New("delete failed")
		},
	}
	uow := fakeUserUoW{userRepo: userRepo}
	svc := NewUserService(fakeWithUserUoW(uow, nil), fakeWithUserUoW(uow, nil), authz.NewAuthorizer(false))

	caller := user.User{ID: 1, IsSuperuser: true}
	err := svc.Delete(ctx, caller, 1)
	assert.ErrorContains(t, err, "delete failed")
}

func TestUserService_CreateWithApiToken(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	for _, tc := range []struct {
		name    string
		grants  user.TokenGrants
		wantErr bool
	}{
		{name: "limited token", grants: user.TokenGrants{Write: true, Workflows: true}, wantErr: true},
		{name: "full token", grants: user.TokenGrants{Write: true, Workflows: true, Apply: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			created := false
			userRepo := fakeUserRepo{
				createFunc: func(ctx context.Context, u user.User) (meta.WithMeta[user.User], error) {
					created = true
					u.ID = 42
					return meta.NewMeta(u, now, now), nil
				},
			}
			uow := fakeUserUoW{userRepo: userRepo}
			svc := NewUserService(fakeWithUserUoW(uow, nil), fakeWithUserUoW(uow, nil), authz.NewAuthorizer(false))
			caller := user.User{ID: 1, IsSuperuser: true, AuthMethod: user.AuthMethodToken, TokenGrants: tc.grants}

			_, err := svc.Create(context.Background(), caller, UserCreateRequest{
				Username: "bob",
				Email:    "bob@example.com",
				Password: "securepassword",
			})
			if tc.wantErr {
				assert.ErrorContains(t, err, "requires an API token with all grants")
				assert.False(t, created)
				return
			}
			assert.NoError(t, err)
			assert.True(t, created)
		})
	}
}

func TestUserService_UpdateWithApiToken(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	u := newTestUser()
	var updatedFields []repository.UserField
	userRepo := fakeUserRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[user.User], error) {
			return meta.NewMeta(u, now, now), nil
		},
		updateFunc: func(ctx context.Context, u user.User, fields ...repository.UserField) error {
			updatedFields = fields
			return nil
		},
	}
	uow := fakeUserUoW{userRepo: userRepo}
	svc := NewUserService(fakeWithUserUoW(uow, nil), fakeWithUserUoW(uow, nil), authz.NewAuthorizer(false))
	caller := user.User{
		ID:          1,
		IsSuperuser: true,
		AuthMethod:  user.AuthMethodToken,
		TokenGrants: user.TokenGrants{Write: true, Workflows: true, Apply: true},
	}

	newPassword := "newsecurepassword"
	err := svc.Update(ctx, caller, 1, UserUpdateRequest{Password: &newPassword})
	assert.ErrorContains(t, err, "passwords cannot be changed with API token authentication")
	assert.Nil(t, updatedFields)

	newEmail := "newalice@example.com"
	err = svc.Update(ctx, caller, 1, UserUpdateRequest{Email: &newEmail})
	assert.NoError(t, err)
	assert.Equal(t, []repository.UserField{repository.UserFieldEmail}, updatedFields)
}
