package joblock

import (
	"context"

	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/ports/repository"
)

// RejectLockedScopes rejects an infra while any of its scopes is locked by a job. Call it while holding the infra
// row lock: scope schedulers take that lock before they lock a scope.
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
