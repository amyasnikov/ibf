package joblock

import (
	"context"

	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/ports/repository"
)

type repo interface {
	LockForSchedule(ctx context.Context, entityID int64) (*int64, error)
	SetLockedByJobID(ctx context.Context, entityID, jobID int64) error
	ClearLockedByJobID(ctx context.Context, entityID, jobID int64) (bool, error)
}

type locker struct {
	repo       repo
	entityType meta.EntityType
}

func (l locker) LockForSchedule(ctx context.Context, entityID int64) (*int64, error) {
	return l.repo.LockForSchedule(ctx, entityID)
}

func (l locker) SetLockedByJobID(ctx context.Context, entityID, jobID int64) error {
	return l.repo.SetLockedByJobID(ctx, entityID, jobID)
}

func (l locker) ClearLockedByJobID(ctx context.Context, entityID, jobID int64) (bool, error) {
	return l.repo.ClearLockedByJobID(ctx, entityID, jobID)
}

func (l locker) EntityType() meta.EntityType {
	return l.entityType
}

func DataSourceLocker(repo repository.DataSourceRepository) Locker {
	return locker{repo: repo, entityType: meta.EntityTypeDataSource}
}

func ProviderTypeLocker(repo repository.ProviderTypeRepository) Locker {
	return locker{repo: repo, entityType: meta.EntityTypeProviderType}
}

func InfraLocker(repo repository.InfraRepository) Locker {
	return locker{repo: repo, entityType: meta.EntityTypeInfra}
}

func InfraScopeLocker(repo repository.InfraScopeRepository) Locker {
	return locker{repo: repo, entityType: meta.EntityTypeInfraScope}
}
