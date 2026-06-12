package infra

import "time"

const DefaultTenantLockTTL = time.Hour

type TenantLockReason string

const (
	TenantLockReasonApply TenantLockReason = "apply"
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
		JobID:          copyInt64Ptr(jobID),
		Reason:         reason,
		CreatedAt:      now,
		ExpiresAt:      now.Add(DefaultTenantLockTTL),
	}
}

func copyInt64Ptr(v *int64) *int64 {
	if v == nil {
		return nil
	}
	copied := *v
	return &copied
}
