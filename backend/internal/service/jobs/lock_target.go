package jobs

import (
	"context"
	"fmt"

	domainjob "github.com/amyasnikov/ibf/internal/domain/job"
	"github.com/amyasnikov/ibf/internal/service/joblock"
)

type lockReleaser func(context.Context, JobUoW) error

func ReleaseInfraWorkLock(ctx context.Context, uow InfraWorkLockUoW, jb domainjob.Job) error {
	var args struct {
		InfraID int64 `json:"infra_id"`
		ScopeID int64 `json:"scope_id"`
	}
	if err := jb.UnmarshalArgs(&args); err != nil {
		return fmt.Errorf("unmarshal job arguments: %w", err)
	}
	if jb.Workflow == domainjob.WorkflowProviderSync {
		_, err := uow.InfraRepo().ClearLockedByJobID(ctx, args.InfraID, jb.ID)
		return err
	}
	return joblock.Release(ctx, joblock.InfraScopeLocker(uow.InfraScopeRepo()), args.ScopeID, jb.ID)
}

func entityReleaser(job domainjob.Job) (lockReleaser, error) {
	if job.Workflow.HoldsInfraWorkLock() {
		return func(ctx context.Context, uow JobUoW) error {
			return ReleaseInfraWorkLock(ctx, uow, job)
		}, nil
	}
	var args struct {
		DataSourceID   int64 `json:"data_source_id"`
		ProviderTypeID int64 `json:"provider_type_id"`
	}
	if err := job.UnmarshalArgs(&args); err != nil {
		return nil, fmt.Errorf("unmarshal job arguments: %w", err)
	}
	switch job.Workflow {
	case domainjob.WorkflowDSSync:
		return func(ctx context.Context, uow JobUoW) error {
			return joblock.Release(ctx, joblock.DataSourceLocker(uow.DataSourceRepo()), args.DataSourceID, job.ID)
		}, nil
	case domainjob.WorkflowProviderTypeSchemaSync:
		return func(ctx context.Context, uow JobUoW) error {
			return joblock.Release(ctx, joblock.ProviderTypeLocker(uow.ProviderTypeRepo()), args.ProviderTypeID, job.ID)
		}, nil
	default:
		return nil, fmt.Errorf("cannot cancel unknown job workflow: %s", job.Workflow)
	}
}
