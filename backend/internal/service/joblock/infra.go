package joblock

import (
	"context"

	"github.com/amyasnikov/ibf/internal/domain/infra"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/ports/repository"
)

func LockAvailableInfra(ctx context.Context, repo repository.InfraRepository, id int64) (infra.Infra, error) {
	if err := repo.LockForUpdate(ctx, id); err != nil {
		return infra.Infra{}, err
	}
	item, err := repo.GetByID(ctx, id)
	if err != nil {
		return infra.Infra{}, err
	}
	return item.Obj, RejectInfraLocked(item.Obj)
}

func RejectInfraLocked(i infra.Infra) error {
	if !i.LockedByJob.IsEmpty() {
		return meta.LockedError(meta.EntityTypeInfra, i.ID, i.LockedByJob)
	}
	return nil
}

func RejectLockedScopes(ctx context.Context, repo repository.InfraRepository, id int64) error {
	scopeID, job, err := repo.FindLockedScope(ctx, id)
	if err != nil {
		return err
	}
	if !job.IsEmpty() {
		return meta.LockedError(meta.EntityTypeInfraScope, scopeID, job)
	}
	return nil
}
