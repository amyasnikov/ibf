package user

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewSession(t *testing.T) {
	t.Parallel()

	session, err := NewSession(42, DefaultSessionTTL)
	assert.NoError(t, err)
	assert.Len(t, session.ID, 64)
	assert.Equal(t, int64(42), session.UserID)
	assert.False(t, session.ExpiresAt.IsZero())
	assert.False(t, session.CreatedAt.IsZero())
	assert.True(t, session.ExpiresAt.After(session.CreatedAt))
}

func TestNewSessionUniqueIDs(t *testing.T) {
	t.Parallel()

	s1, err := NewSession(1, DefaultSessionTTL)
	assert.NoError(t, err)
	s2, err := NewSession(1, DefaultSessionTTL)
	assert.NoError(t, err)
	assert.NotEqual(t, s1.ID, s2.ID)
}

func TestSessionIsExpired(t *testing.T) {
	t.Parallel()

	t.Run("not expired", func(t *testing.T) {
		t.Parallel()

		session := Session{
			ID:        "abc",
			UserID:    1,
			ExpiresAt: time.Now().UTC().Add(1 * time.Hour),
		}
		assert.False(t, session.IsExpired())
	})

	t.Run("expired", func(t *testing.T) {
		t.Parallel()

		session := Session{
			ID:        "abc",
			UserID:    1,
			ExpiresAt: time.Now().UTC().Add(-1 * time.Hour),
		}
		assert.True(t, session.IsExpired())
	})
}

func TestGenerateSessionID(t *testing.T) {
	t.Parallel()

	id, err := GenerateSessionID()
	assert.NoError(t, err)
	assert.Len(t, id, 64)

	id2, err := GenerateSessionID()
	assert.NoError(t, err)
	assert.NotEqual(t, id, id2)
}
