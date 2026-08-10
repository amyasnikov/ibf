package worker

import (
	"context"

	"github.com/riverqueue/river"

	domainjob "github.com/amyasnikov/iacinator/internal/domain/job"
	svcinfra "github.com/amyasnikov/iacinator/internal/service/infra"
)

type CalcDiffWorker struct {
	river.WorkerDefaults[svcinfra.CalcDiffArgs]
	applyService tenantApplyService
}

func NewCalcDiffWorker(applyService tenantApplyService) *CalcDiffWorker {
	return &CalcDiffWorker{applyService: applyService}
}

func (w *CalcDiffWorker) Work(ctx context.Context, jb *river.Job[svcinfra.CalcDiffArgs]) error {
	keeper := ctx.Value(keeperContextKey).(*domainjob.JobKeeper)
	diff, err := w.applyService.CalcDiff(ctx, jb.Args.TenantID, jb.Args.BlockIDs)
	if err != nil {
		return err
	}
	keeper.SetOutput(diff)
	return nil
}

type ApplyWorker struct {
	river.WorkerDefaults[svcinfra.ApplyArgs]
	applyService tenantApplyService
}

func NewApplyWorker(applyService tenantApplyService) *ApplyWorker {
	return &ApplyWorker{applyService: applyService}
}

func (w *ApplyWorker) Work(ctx context.Context, jb *river.Job[svcinfra.ApplyArgs]) error {
	return w.applyService.ApplyPlanned(ctx, jb.Args.TenantID, jb.Args.BlockIDs, jb.Args.Digest)
}
