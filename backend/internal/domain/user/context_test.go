package user

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestContextWithUserAndUserFromContext(t *testing.T) {
	t.Parallel()

	u := User{
		ID:          1,
		Username:    "admin",
		Email:       "admin@example.com",
		IsSuperuser: true,
	}

	ctx := ContextWithUser(context.Background(), u)
	got, ok := UserFromContext(ctx)
	assert.True(t, ok)
	assert.Equal(t, u, got)
}

func TestUserFromContextMissing(t *testing.T) {
	t.Parallel()

	_, ok := UserFromContext(context.Background())
	assert.False(t, ok)
}
