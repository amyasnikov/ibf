package infra

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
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
}

func TestTenantLockEntityLockedError(t *testing.T) {
	t.Parallel()

	lock := NewTenantLock(10, 20, new(int64(30)), TenantLockReasonApply)

	err := lock.EntityLockedError()

	assert.Equal(t, meta.ErrorKindEntityLocked, err.ErrorKind())
	assert.Equal(t, meta.EntityTypeInfraTenant, err.Entity)
	assert.Equal(t, int64(10), err.EntityID)
	assert.Equal(t, int64(20), err.LockedByUserID)
	require.NotNil(t, err.JobID)
	assert.Equal(t, int64(30), *err.JobID)
	assert.Equal(t, string(TenantLockReasonApply), err.Reason)
	assert.Equal(t, lock.CreatedAt, err.CreatedAt)
	assert.Equal(t, lock.ExpiresAt, err.ExpiresAt)
}

func TestTenantLockEntityLockedErrorWithoutJob(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	lock := TenantLock{
		TenantID:       10,
		LockedByUserID: 20,
		Reason:         TenantLockReasonApply,
		CreatedAt:      now,
		ExpiresAt:      now.Add(DefaultTenantLockTTL),
	}

	err := lock.EntityLockedError()

	assert.Equal(t, meta.ErrorKindEntityLocked, err.ErrorKind())
	assert.Nil(t, err.JobID)
}
