package worker

import (
	"context"

	"github.com/riverqueue/river"

	domainjob "github.com/amyasnikov/iacinator/internal/domain/job"
)

type CalcDiffArgs struct {
	JobID    int64   `json:"job_id,omitempty"`
	TenantID int64   `json:"tenant_id"`
	BlockIDs []int64 `json:"block_ids"`
}

func (a CalcDiffArgs) Kind() string {
	return string(domainjob.WorkflowCalcDiff)
}

func (a *CalcDiffArgs) SetJobID(id int64) {
	a.JobID = id
}

type CalcDiffWorker struct {
	river.WorkerDefaults[CalcDiffArgs]
	applyService tenantApplyService
}

func NewCalcDiffWorker(applyService tenantApplyService) *CalcDiffWorker {
	return &CalcDiffWorker{applyService: applyService}
}

func (w *CalcDiffWorker) Work(ctx context.Context, jb *river.Job[CalcDiffArgs]) error {
	keeper := ctx.Value(keeperContextKey).(*domainjob.JobKeeper)
	diff, err := w.applyService.CalcDiff(ctx, jb.Args.TenantID, jb.Args.BlockIDs)
	if err != nil {
		return err
	}
	keeper.SetOutput(diff)
	return nil
}

type ApplyArgs struct {
	JobID     int64   `json:"job_id,omitempty"`
	TenantID  int64   `json:"tenant_id"`
	BlockIDs  []int64 `json:"block_ids"`
	PlanJobID int64   `json:"plan_job_id"`
	Digest    []byte  `json:"digest"`
}

func (a ApplyArgs) Kind() string {
	return string(domainjob.WorkflowApply)
}

func (a *ApplyArgs) SetJobID(id int64) {
	a.JobID = id
}

type ApplyWorker struct {
	river.WorkerDefaults[ApplyArgs]
	applyService tenantApplyService
}

func NewApplyWorker(applyService tenantApplyService) *ApplyWorker {
	return &ApplyWorker{applyService: applyService}
}

func (w *ApplyWorker) Work(ctx context.Context, jb *river.Job[ApplyArgs]) error {
	return w.applyService.ApplyPlanned(ctx, jb.Args.TenantID, jb.Args.BlockIDs, jb.Args.Digest)
}
