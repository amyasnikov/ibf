package joblock

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type dataSourceLocker struct {
	repo repository.DataSourceRepository
}

func DataSourceLocker(repo repository.DataSourceRepository) Locker {
	return dataSourceLocker{repo: repo}
}

func (l dataSourceLocker) LockForSchedule(ctx context.Context, entityID int64) (*int64, error) {
	return l.repo.LockForSchedule(ctx, entityID)
}

func (l dataSourceLocker) SetLockedByJobID(ctx context.Context, entityID, jobID int64) error {
	return l.repo.SetLockedByJobID(ctx, entityID, jobID)
}

func (l dataSourceLocker) ClearLockedByJobID(ctx context.Context, entityID, jobID int64) (bool, error) {
	return l.repo.ClearLockedByJobID(ctx, entityID, jobID)
}

func (l dataSourceLocker) EntityType() meta.EntityType {
	return meta.EntityTypeDataSource
}

type providerTypeLocker struct {
	repo repository.ProviderTypeRepository
}

func ProviderTypeLocker(repo repository.ProviderTypeRepository) Locker {
	return providerTypeLocker{repo: repo}
}

func (l providerTypeLocker) LockForSchedule(ctx context.Context, entityID int64) (*int64, error) {
	return l.repo.LockForSchedule(ctx, entityID)
}

func (l providerTypeLocker) SetLockedByJobID(ctx context.Context, entityID, jobID int64) error {
	return l.repo.SetLockedByJobID(ctx, entityID, jobID)
}

func (l providerTypeLocker) ClearLockedByJobID(ctx context.Context, entityID, jobID int64) (bool, error) {
	return l.repo.ClearLockedByJobID(ctx, entityID, jobID)
}

func (l providerTypeLocker) EntityType() meta.EntityType {
	return meta.EntityTypeProviderType
}

type infraTenantLocker struct {
	repo repository.InfraTenantRepository
}

func InfraTenantLocker(repo repository.InfraTenantRepository) Locker {
	return infraTenantLocker{repo: repo}
}

func (l infraTenantLocker) LockForSchedule(ctx context.Context, entityID int64) (*int64, error) {
	return l.repo.LockForSchedule(ctx, entityID)
}

func (l infraTenantLocker) SetLockedByJobID(ctx context.Context, entityID, jobID int64) error {
	return l.repo.SetLockedByJobID(ctx, entityID, jobID)
}

func (l infraTenantLocker) ClearLockedByJobID(ctx context.Context, entityID, jobID int64) (bool, error) {
	return l.repo.ClearLockedByJobID(ctx, entityID, jobID)
}

func (l infraTenantLocker) EntityType() meta.EntityType {
	return meta.EntityTypeInfraTenant
}
