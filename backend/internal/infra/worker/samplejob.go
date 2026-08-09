package worker

import (
	"context"
	"fmt"

	"github.com/riverqueue/river"

	"github.com/amyasnikov/iacinator/internal/domain/job"
)

type SampleArgs struct {
	JobID   int64  `json:"job_id,omitempty"`
	Message string `json:"message"`
	Fail    bool   `json:"fail"`
}

func (a SampleArgs) Kind() string {
	return "sample"
}

func (a *SampleArgs) SetJobID(id int64) {
	a.JobID = id
}

type SampleWorker struct {
	river.WorkerDefaults[SampleArgs]
}

func NewSampleWorker() *SampleWorker {
	return &SampleWorker{}
}

func (w *SampleWorker) Work(ctx context.Context, jb *river.Job[SampleArgs]) error {
	keeper := ctx.Value(keeperContextKey).(*job.JobKeeper)
	keeper.LogInfo("Sample job started", "message", jb.Args.Message)
	if jb.Args.Fail {
		return fmt.Errorf("sample job was supposed to fail")
	}
	return nil
}
