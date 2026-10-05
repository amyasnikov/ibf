package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/team"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	portsauth "github.com/amyasnikov/infrabuf/internal/ports/auth"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
)

func newTestUser() user.User {
	u := user.User{
		ID:             1,
		Username:       "alice",
		Email:          "alice@example.com",
		IsSuperuser:    false,
		IdentitySource: user.IdentitySourceLocal,
	}
	_ = u.SetPassword("password123")
	return u
}

func TestAuthService_Login(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	u := newTestUser()
	now := time.Now().UTC()

	var createdSession user.Session
	userRepo := fakeUserRepo{
		getByUsernameFunc: func(ctx context.Context, username string) (meta.WithMeta[user.User], error) {
			return meta.NewMeta(u, now, now), nil
		},
	}
	sessionRepo := fakeSessionRepo{
		createFunc: func(ctx context.Context, session user.Session) error {
			createdSession = session
			return nil
		},
	}
	uow := fakeAuthUoW{userRepo: userRepo, sessionRepo: sessionRepo}
	svc := NewAuthService(fakeWithAuthUoW(uow, nil), fakeWithAuthUoW(uow, nil), nil)

	sessionID, resp, err := svc.Login(ctx, LoginRequest{
		Username: "alice",
		Password: "password123",
	})
	assert.NoError(t, err)
	assert.NotEmpty(t, sessionID)
	assert.Equal(t, int64(1), resp.ID)
	assert.Equal(t, "alice", resp.Username)
	assert.Equal(t, sessionID, createdSession.ID)
	assert.Equal(t, int64(1), createdSession.UserID)
}

func TestAuthService_LoginWrongPassword(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	u := newTestUser()
	now := time.Now().UTC()

	userRepo := fakeUserRepo{
		getByUsernameFunc: func(ctx context.Context, username string) (meta.WithMeta[user.User], error) {
			return meta.NewMeta(u, now, now), nil
		},
	}
	uow := fakeAuthUoW{userRepo: userRepo, sessionRepo: fakeSessionRepo{}}
	svc := NewAuthService(fakeWithAuthUoW(uow, nil), fakeWithAuthUoW(uow, nil), nil)

	_, _, err := svc.Login(ctx, LoginRequest{
		Username: "alice",
		Password: "wrongpassword",
	})
	assert.ErrorContains(t, err, "invalid credentials")
}

func TestAuthService_LoginIDPError(t *testing.T) {
	t.Parallel()

	providerError := errors.New("LDAP unavailable")
	for _, tc := range []struct {
		name        string
		existing    bool
		providerErr error
		wantErr     error
	}{
		{"new user not found", false, portsauth.ErrUserNotFound, ErrInvalidCredentials},
		{"new user rejected", false, portsauth.ErrAuthRejected, ErrInvalidCredentials},
		{"existing user rejected", true, portsauth.ErrAuthRejected, ErrInvalidCredentials},
		{"new user without teams", false, nil, ErrUserNoTeams},
		{"provider failure", true, providerError, ErrInvalidCredentials},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			uow := fakeAuthUoW{userRepo: fakeUserRepo{
				getByUsernameFunc: func(ctx context.Context, username string) (meta.WithMeta[user.User], error) {
					if !tc.existing {
						return meta.WithMeta[user.User]{}, repository.ErrNotFound
					}
					return meta.WithMeta[user.User]{Obj: user.User{
						Username: username, IdentitySource: user.IdentitySourceLDAP,
					}}, nil
				},
			}}
			called := false
			provider := fakeIdentityProvider(
				func(ctx context.Context, username, password string) (portsauth.Identity, error) {
					called = true
					assert.Equal(t, "alice", username)
					assert.Equal(t, "password123", password)
					return portsauth.Identity{}, tc.providerErr
				},
			)
			svc := NewAuthService(fakeWithAuthUoW(uow, nil), func(context.Context, func(AuthUoW) error) error {
				t.Fatal("rejected authentication must not open a write transaction")
				return nil
			}, func(ctx context.Context, fn func(portsauth.IdentityProvider) error) error {
				return fn(provider)
			})

			sessionID, resp, err := svc.Login(
				context.Background(),
				LoginRequest{Username: "alice", Password: "password123"},
			)
			require.ErrorIs(t, err, tc.wantErr)
			assert.True(t, called)
			assert.Empty(t, sessionID)
			assert.Empty(t, resp)
		})
	}
}

func TestAuthService_LoginLDAP(t *testing.T) {
	t.Parallel()

	writeErr := errors.New("write failed")
	for _, existing := range []bool{false, true} {
		for _, failure := range []string{"", "user", "membership", "session"} {
			name := "new"
			if existing {
				name = "existing"
			}
			t.Run(name+"/"+failure, func(t *testing.T) {
				t.Parallel()
				identity := portsauth.Identity{
					Source: user.IdentitySourceLDAP, Username: "canonical-alice", Email: "new@example.com",
					Groups: []portsauth.ExternalGroup{{ID: "cn=developers,dc=example", Name: "Developers"}},
				}
				wantUsername := identity.Username
				if existing {
					wantUsername = "alice"
				}
				var savedUser user.User
				var added, removed []repository.TeamMembership
				var session user.Session
				userRepo := fakeUserRepo{
					getByUsernameFunc: func(ctx context.Context, username string) (meta.WithMeta[user.User], error) {
						if !existing {
							return meta.WithMeta[user.User]{}, repository.ErrNotFound
						}
						return meta.WithMeta[user.User]{Obj: user.User{
							ID: 1, Username: "alice", Email: "old@example.com", IdentitySource: user.IdentitySourceLDAP,
						}}, nil
					},
					createFunc: func(ctx context.Context, u user.User) (meta.WithMeta[user.User], error) {
						require.False(t, existing, "existing users must not be recreated")
						u.ID = 1
						savedUser = u
						if failure == "user" {
							return meta.WithMeta[user.User]{}, writeErr
						}
						return meta.WithMeta[user.User]{Obj: u}, nil
					},
					updateFunc: func(ctx context.Context, u user.User, fields ...repository.UserField) error {
						require.True(t, existing, "new users must be created")
						assert.Equal(t, []repository.UserField{repository.UserFieldEmail}, fields)
						savedUser = u
						if failure == "user" {
							return writeErr
						}
						return nil
					},
				}
				teamRepo := fakeTeamRepo{
					getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[team.Team], error) {
						return []meta.WithMeta[team.Team]{{Obj: team.Team{
							ID: 20, ExternalID: identity.Groups[0].ID, IdentitySource: user.IdentitySourceLDAP,
						}}}, nil
					},
					getTeamLinksByUserIDsFunc: func(ctx context.Context, ids []int64) (map[int64][]meta.Link, error) {
						assert.Equal(t, []int64{1}, ids)
						if existing {
							return map[int64][]meta.Link{1: {{ID: 10}}}, nil
						}
						return nil, nil
					},
					addMembersFunc: func(ctx context.Context, memberships []repository.TeamMembership) error {
						added = memberships
						if failure == "membership" {
							return writeErr
						}
						return nil
					},
					removeMembersFunc: func(ctx context.Context, memberships []repository.TeamMembership) error {
						removed = memberships
						return nil
					},
				}
				uow := fakeAuthUoW{userRepo: userRepo, teamRepo: teamRepo, sessionRepo: fakeSessionRepo{
					createFunc: func(ctx context.Context, s user.Session) error {
						session = s
						if failure == "session" {
							return writeErr
						}
						return nil
					},
				}}
				provider := fakeIdentityProvider(
					func(ctx context.Context, username, password string) (portsauth.Identity, error) {
						assert.Equal(t, "alice", username)
						assert.Equal(t, "password123", password)
						return identity, nil
					},
				)
				svc := NewAuthService(fakeWithAuthUoW(uow, nil), fakeWithAuthUoW(uow, nil),
					func(ctx context.Context, fn func(portsauth.IdentityProvider) error) error { return fn(provider) })
				sessionID, resp, err := svc.Login(
					context.Background(),
					LoginRequest{Username: "alice", Password: "password123"},
				)
				if failure != "" {
					require.ErrorIs(t, err, writeErr)
					assert.Empty(t, sessionID)
					assert.Empty(t, resp)
					if failure == "session" {
						assert.NotEmpty(t, session.ID)
					} else {
						assert.Empty(t, session, "failed synchronization must prevent session creation")
					}
					return
				}
				require.NoError(t, err)
				assert.Equal(t, wantUsername, savedUser.Username)
				assert.Equal(t, identity.Email, savedUser.Email)
				assert.Equal(t, user.IdentitySourceLDAP, savedUser.IdentitySource)
				assert.Equal(t, []repository.TeamMembership{{UserID: 1, TeamID: 20}}, added)
				if existing {
					assert.Equal(t, []repository.TeamMembership{{UserID: 1, TeamID: 10}}, removed)
				} else {
					assert.Empty(t, removed)
				}
				assert.NotEmpty(t, sessionID)
				assert.Equal(t, session.ID, sessionID)
				assert.Equal(t, savedUser.ID, session.UserID)
				assert.Equal(t, savedUser.ID, resp.ID)
				assert.Equal(t, wantUsername, resp.Username)
				assert.Equal(t, identity.Email, resp.Email)
			})
		}
	}
}

func TestAuthService_Authenticate(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	u := newTestUser()
	now := time.Now().UTC()

	sessionRepo := fakeSessionRepo{
		getByIDFunc: func(ctx context.Context, id string) (user.Session, error) {
			return user.Session{
				ID:        id,
				UserID:    1,
				ExpiresAt: now.Add(24 * time.Hour),
				CreatedAt: now,
			}, nil
		},
	}
	userRepo := fakeUserRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[user.User], error) {
			return meta.NewMeta(u, now, now), nil
		},
	}
	uow := fakeAuthUoW{userRepo: userRepo, sessionRepo: sessionRepo}
	svc := NewAuthService(fakeWithAuthUoW(uow, nil), fakeWithAuthUoW(uow, nil), nil)

	got, err := svc.AuthenticateSession(ctx, "valid-session-id")
	assert.NoError(t, err)
	assert.Equal(t, int64(1), got.ID)
	assert.Equal(t, "alice", got.Username)
}

func TestAuthService_AuthenticateSessionNotFound(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	sessionRepo := fakeSessionRepo{
		getByIDFunc: func(ctx context.Context, id string) (user.Session, error) {
			return user.Session{}, repository.ErrNotFound
		},
	}
	uow := fakeAuthUoW{userRepo: fakeUserRepo{}, sessionRepo: sessionRepo}
	svc := NewAuthService(fakeWithAuthUoW(uow, nil), fakeWithAuthUoW(uow, nil), nil)

	_, err := svc.AuthenticateSession(ctx, "nonexistent")
	assert.ErrorContains(t, err, "invalid session")
}

func TestAuthService_AuthenticateExpiredSession(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()

	sessionRepo := fakeSessionRepo{
		getByIDFunc: func(ctx context.Context, id string) (user.Session, error) {
			return user.Session{
				ID:        id,
				UserID:    1,
				ExpiresAt: now.Add(-1 * time.Hour), // expired
				CreatedAt: now.Add(-48 * time.Hour),
			}, nil
		},
	}
	uow := fakeAuthUoW{userRepo: fakeUserRepo{}, sessionRepo: sessionRepo}
	svc := NewAuthService(fakeWithAuthUoW(uow, nil), fakeWithAuthUoW(uow, nil), nil)

	_, err := svc.AuthenticateSession(ctx, "expired-session")
	assert.ErrorContains(t, err, "session expired")
}

func TestAuthService_Logout(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	var deletedID string
	sessionRepo := fakeSessionRepo{
		deleteFunc: func(ctx context.Context, id string) error {
			deletedID = id
			return nil
		},
	}
	uow := fakeAuthUoW{userRepo: fakeUserRepo{}, sessionRepo: sessionRepo}
	svc := NewAuthService(fakeWithAuthUoW(uow, nil), fakeWithAuthUoW(uow, nil), nil)

	err := svc.Logout(ctx, "session-to-delete")
	assert.NoError(t, err)
	assert.Equal(t, "session-to-delete", deletedID)
}

func TestAuthService_LogoutPropagatesError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	sessionRepo := fakeSessionRepo{
		deleteFunc: func(ctx context.Context, id string) error {
			return errors.New("delete failed")
		},
	}
	uow := fakeAuthUoW{userRepo: fakeUserRepo{}, sessionRepo: sessionRepo}
	svc := NewAuthService(fakeWithAuthUoW(uow, nil), fakeWithAuthUoW(uow, nil), nil)

	err := svc.Logout(ctx, "session-id")
	assert.ErrorContains(t, err, "delete failed")
}
