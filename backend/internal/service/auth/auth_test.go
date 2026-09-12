package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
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

func TestAuthService_LoginUserNotFound(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	userRepo := fakeUserRepo{
		getByUsernameFunc: func(ctx context.Context, username string) (meta.WithMeta[user.User], error) {
			return meta.WithMeta[user.User]{}, repository.ErrNotFound
		},
	}
	uow := fakeAuthUoW{userRepo: userRepo, sessionRepo: fakeSessionRepo{}}
	svc := NewAuthService(fakeWithAuthUoW(uow, nil), fakeWithAuthUoW(uow, nil), nil)

	_, _, err := svc.Login(ctx, LoginRequest{
		Username: "nonexistent",
		Password: "password123",
	})
	assert.ErrorContains(t, err, "invalid credentials")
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

	got, err := svc.Authenticate(ctx, "valid-session-id")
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

	_, err := svc.Authenticate(ctx, "nonexistent")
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

	_, err := svc.Authenticate(ctx, "expired-session")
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
