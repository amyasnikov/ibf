package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
)

type fakeApiTokenRepo struct {
	repository.ApiTokenRepository
	createFunc func(context.Context, user.ApiToken) error
}

func (f fakeApiTokenRepo) Create(ctx context.Context, token user.ApiToken) error {
	return f.createFunc(ctx, token)
}

func TestTokenService_Create(t *testing.T) {
	writeErr := errors.New("write failed")
	for _, tc := range []struct {
		name       string
		collisions int
		writeErr   error
		wantErr    error
		wantCalls  int
	}{
		{name: "success", wantCalls: 1},
		{name: "three retries succeed", collisions: 3, wantCalls: 4},
		{name: "retries exhausted", collisions: 4, wantCalls: 4, wantErr: repository.ErrApiTokenIDCollision},
		{name: "other error is not retried", writeErr: writeErr, wantErr: writeErr, wantCalls: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			ids := map[int64]bool{}
			var saved user.ApiToken
			repo := fakeApiTokenRepo{createFunc: func(_ context.Context, token user.ApiToken) error {
				calls++
				require.Positive(t, token.ID)
				require.False(t, ids[token.ID], "each retry needs a fresh ID")
				ids[token.ID] = true
				if calls <= tc.collisions {
					return repository.ErrApiTokenIDCollision
				}
				saved = token
				return tc.writeErr
			}}
			uow := fakeAuthUoW{apiTokenRepo: repo}
			withUoW := func(ctx context.Context, fn func(TokenUoW) error) error { return fn(uow) }
			svc := NewTokenService(withUoW, withUoW)
			caller := user.User{ID: 1, Username: "alice", AuthMethod: user.AuthMethodSession}
			got, err := svc.Create(context.Background(), caller, "integration", nil)
			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.wantCalls, calls)
			if tc.wantErr != nil {
				assert.Empty(t, got.Token)
				return
			}
			parsed, err := user.ParseToken(got.Token)
			require.NoError(t, err)
			assert.Equal(t, saved.ID, parsed.ID)
			assert.Equal(t, saved.ID, got.ID)
			assert.Equal(t, caller.AsLink(), saved.User)
			assert.True(t, saved.SecretMatches(parsed))
			assert.False(t, got.CreatedAt.IsZero())
			assert.Nil(t, got.ExpiresAt)
		})
	}
}

func TestTokenService_CreateRequiresSessionAndValidName(t *testing.T) {
	withUoW := func(context.Context, func(TokenUoW) error) error {
		t.Fatal("invalid requests must not reach persistence")
		return nil
	}
	svc := NewTokenService(withUoW, withUoW)
	_, err := svc.Create(context.Background(), user.User{AuthMethod: user.AuthMethodToken}, "token", nil)
	var authErr meta.SimpleError
	require.ErrorAs(t, err, &authErr)
	assert.Equal(t, meta.ErrorKindAuthorization, authErr.Kind)
	_, err = svc.Create(context.Background(), user.User{AuthMethod: user.AuthMethodSession}, "", nil)
	var validationErr meta.EntityValidationError
	require.ErrorAs(t, err, &validationErr)
}
