package worker

import (
	"context"

	"github.com/riverqueue/river"

	domainjob "github.com/amyasnikov/iacinator/internal/domain/job"
)

type CalcDiffArgs struct {
	JobID    int64   `json:"job_id,omitempty"`
	TenantID int64   `json:"tenant_id"`
	UserID   int64   `json:"user_id"`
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
	applyService TenantApplyService
}

func NewCalcDiffWorker(applyService TenantApplyService) *CalcDiffWorker {
	return &CalcDiffWorker{applyService: applyService}
}

func (w *CalcDiffWorker) Work(ctx context.Context, jb *river.Job[CalcDiffArgs]) error {
	return w.applyService.CalcDiff(ctx, jb.Args.TenantID, jb.Args.UserID, jb.Args.BlockIDs)
}

type ApplyArgs struct {
	JobID    int64   `json:"job_id,omitempty"`
	TenantID int64   `json:"tenant_id"`
	UserID   int64   `json:"user_id"`
	BlockIDs []int64 `json:"block_ids"`
}

func (a ApplyArgs) Kind() string {
	return string(domainjob.WorkflowApply)
}

func (a *ApplyArgs) SetJobID(id int64) {
	a.JobID = id
}

type ApplyWorker struct {
	river.WorkerDefaults[ApplyArgs]
	applyService TenantApplyService
}

func NewApplyWorker(applyService TenantApplyService) *ApplyWorker {
	return &ApplyWorker{applyService: applyService}
}

func (w *ApplyWorker) Work(ctx context.Context, jb *river.Job[ApplyArgs]) error {
	return w.applyService.Apply(ctx, jb.Args.TenantID, jb.Args.UserID, jb.Args.BlockIDs)
}
