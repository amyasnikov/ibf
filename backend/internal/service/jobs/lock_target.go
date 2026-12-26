package jobs

import (
	"context"
	"fmt"

	domainjob "github.com/amyasnikov/ibf/internal/domain/job"
	"github.com/amyasnikov/ibf/internal/service/joblock"
)

// ReleaseJobLock clears the entity lock that the job holds. It does nothing when the job no longer holds the lock or
// its workflow locks no entity.
func ReleaseJobLock(ctx context.Context, uow JobLockUoW, jb domainjob.Job) error {
	locker, entityID, err := jobLockTarget(uow, jb)
	if err != nil || locker == nil {
		return err
	}
	return joblock.Release(ctx, locker, entityID, jb.ID)
}

func jobLockTarget(uow JobLockUoW, jb domainjob.Job) (joblock.Locker, int64, error) {
	var args struct {
		DataSourceID   int64 `json:"data_source_id"`
		ProviderTypeID int64 `json:"provider_type_id"`
		InfraID        int64 `json:"infra_id"`
		ScopeID        int64 `json:"scope_id"`
	}
	if err := jb.UnmarshalArgs(&args); err != nil {
		return nil, 0, fmt.Errorf("unmarshal job arguments: %w", err)
	}
	switch jb.Workflow {
	case domainjob.WorkflowDSSync:
		return joblock.DataSourceLocker(uow.DataSourceRepo()), args.DataSourceID, nil
	case domainjob.WorkflowProviderTypeSchemaSync:
		return joblock.ProviderTypeLocker(uow.ProviderTypeRepo()), args.ProviderTypeID, nil
	case domainjob.WorkflowProviderSync:
		return joblock.InfraLocker(uow.InfraRepo()), args.InfraID, nil
	case domainjob.WorkflowCalcDiff, domainjob.WorkflowApplyPlanned,
		domainjob.WorkflowCalcImport, domainjob.WorkflowDoImport:
		return joblock.InfraScopeLocker(uow.InfraScopeRepo()), args.ScopeID, nil
	default:
		return nil, 0, nil
	}
}
