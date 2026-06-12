package infra

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTenantLock(t *testing.T) {
	t.Parallel()

	jobID := int64(42)
	before := time.Now().UTC()

	lock := NewTenantLock(10, 20, &jobID, TenantLockReasonApply)

	after := time.Now().UTC()
	require.NotNil(t, lock.JobID)
	assert.Equal(t, int64(10), lock.TenantID)
	assert.Equal(t, int64(20), lock.LockedByUserID)
	assert.Equal(t, int64(42), *lock.JobID)
	assert.Equal(t, TenantLockReasonApply, lock.Reason)
	assert.Equal(t, time.UTC, lock.CreatedAt.Location())
	assert.Equal(t, time.UTC, lock.ExpiresAt.Location())
	assert.False(t, lock.CreatedAt.IsZero())
	assert.False(t, lock.ExpiresAt.IsZero())
	assert.False(t, lock.CreatedAt.Before(before))
	assert.False(t, lock.CreatedAt.After(after))
	assert.Equal(t, DefaultTenantLockTTL, lock.ExpiresAt.Sub(lock.CreatedAt))

	jobID = 100
	assert.Equal(t, int64(42), *lock.JobID)
}

func TestNewTenantLockWithoutJob(t *testing.T) {
	t.Parallel()

	lock := NewTenantLock(10, 20, nil, TenantLockReasonApply)

	assert.Nil(t, lock.JobID)
	assert.False(t, lock.ExpiresAt.IsZero())
}
