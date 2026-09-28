package worker

import (
	"context"
	"errors"

	"github.com/riverqueue/river"

	domainjob "github.com/amyasnikov/iacinator/internal/domain/job"
	svcinfra "github.com/amyasnikov/iacinator/internal/service/infra"
)

type CalcDiffWorker struct {
	river.WorkerDefaults[svcinfra.CalcDiffArgs]
	applyService scopeApplyService
}

func NewCalcDiffWorker(applyService scopeApplyService) *CalcDiffWorker {
	return &CalcDiffWorker{applyService: applyService}
}

func (w *CalcDiffWorker) Work(ctx context.Context, jb *river.Job[svcinfra.CalcDiffArgs]) error {
	keeper := ctx.Value(keeperContextKey).(*domainjob.JobKeeper)
	diff, err := w.applyService.CalcDiff(ctx, jb.Args.ScopeID, jb.Args.BlockIDs)
	if err != nil {
		return err
	}
	keeper.SetOutput(diff)
	return nil
}

type ApplyWorker struct {
	river.WorkerDefaults[svcinfra.ApplyArgs]
	applyService scopeApplyService
}

func NewApplyWorker(applyService scopeApplyService) *ApplyWorker {
	return &ApplyWorker{applyService: applyService}
}

func (w *ApplyWorker) Work(ctx context.Context, jb *river.Job[svcinfra.ApplyArgs]) error {
	return w.applyService.ApplyPlanned(ctx, jb.Args.ScopeID, jb.Args.BlockIDs, jb.Args.Digest)
}

type CalcImportWorker struct {
	river.WorkerDefaults[svcinfra.CalcImportArgs]
	applyService scopeApplyService
}

func NewCalcImportWorker(applyService scopeApplyService) *CalcImportWorker {
	return &CalcImportWorker{applyService: applyService}
}

func (w *CalcImportWorker) Work(ctx context.Context, jb *river.Job[svcinfra.CalcImportArgs]) error {
	keeper := ctx.Value(keeperContextKey).(*domainjob.JobKeeper)
	output, err := w.applyService.CalcImport(ctx, jb.Args.ScopeID, jb.Args.BlockIDs)
	keeper.SetOutput(output)
	return err
}

type DoImportWorker struct {
	river.WorkerDefaults[svcinfra.DoImportArgs]
	applyService scopeApplyService
}

func NewDoImportWorker(applyService scopeApplyService) *DoImportWorker {
	return &DoImportWorker{applyService: applyService}
}

func (w *DoImportWorker) Work(ctx context.Context, jb *river.Job[svcinfra.DoImportArgs]) error {
	keeper := ctx.Value(keeperContextKey).(*domainjob.JobKeeper)
	output, err := w.applyService.DoImport(ctx, jb.Args.ScopeID, jb.Args.ImportResources)
	keeper.SetOutput(output)
	if err != nil {
		return err
	}
	failed := 0
	for _, result := range output.Results {
		if result.Status == svcinfra.ImportResultStatusFailed {
			failed++
		}
	}
	if failed == len(output.Results) {
		return errors.New("all resource imports failed")
	}
	if failed > 0 {
		keeper.MarkPartiallyCompleted()
	}
	return nil
}
