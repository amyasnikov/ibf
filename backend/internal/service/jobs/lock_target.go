package jobs

import (
	"context"
	"fmt"

	domainjob "github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/service/joblock"
)

type lockReleaser func(context.Context, JobUoW) error

func entityReleaser(job domainjob.Job) (lockReleaser, error) {
	var args struct {
		DataSourceID   int64 `json:"data_source_id"`
		ProviderTypeID int64 `json:"provider_type_id"`
		ScopeID        int64 `json:"scope_id"`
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
	case domainjob.WorkflowCalcDiff, domainjob.WorkflowApplyPlanned,
		domainjob.WorkflowCalcImport, domainjob.WorkflowDoImport:
		return func(ctx context.Context, uow JobUoW) error {
			return joblock.Release(ctx, joblock.InfraScopeLocker(uow.InfraScopeRepo()), args.ScopeID, job.ID)
		}, nil
	default:
		return nil, fmt.Errorf("cannot cancel unknown job workflow: %s", job.Workflow)
	}
}
