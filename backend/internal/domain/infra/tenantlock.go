package infra

import (
	"time"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

const DefaultTenantLockTTL = time.Hour

type TenantLockReason string

const (
	TenantLockReasonApply    TenantLockReason = "apply"
	TenantLockReasonCalcDiff TenantLockReason = "calc_diff"
)

type TenantLock struct {
	TenantID       int64
	LockedByUserID int64
	JobID          *int64
	Reason         TenantLockReason
	CreatedAt      time.Time
	ExpiresAt      time.Time
}

func NewTenantLock(
	tenantID int64,
	lockedByUserID int64,
	jobID *int64,
	reason TenantLockReason,
) TenantLock {
	now := time.Now().UTC()
	return TenantLock{
		TenantID:       tenantID,
		LockedByUserID: lockedByUserID,
		JobID:          jobID,
		Reason:         reason,
		CreatedAt:      now,
		ExpiresAt:      now.Add(DefaultTenantLockTTL),
	}
}

func (l TenantLock) EntityLockedError() meta.EntityLockedError {
	return meta.EntityLockedError{
		Entity:         meta.EntityTypeInfraTenant,
		EntityID:       l.TenantID,
		LockedByUserID: l.LockedByUserID,
		JobID:          l.JobID,
		Reason:         string(l.Reason),
		CreatedAt:      l.CreatedAt,
		ExpiresAt:      l.ExpiresAt,
	}
}
