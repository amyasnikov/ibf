package worker

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/amyasnikov/iacinator/internal/domain/job"
)

type SyncArgs struct {
	JobID        int64 `json:"job_id,omitempty"`
	DataSourceID int64 `json:"data_source_id"`
}

func (a SyncArgs) Kind() string {
	return string(job.WorkflowDSSync)
}

func (a *SyncArgs) SetJobID(id int64) {
	a.JobID = id
}

type SyncWorker struct {
	river.WorkerDefaults[SyncArgs]
	syncService syncService
}

func NewSyncWorker(syncService syncService) *SyncWorker {
	return &SyncWorker{
		syncService: syncService,
	}
}

func (w *SyncWorker) Work(ctx context.Context, jb *river.Job[SyncArgs]) error {
	logger := ctx.Value(loggerContextKey).(*job.JobLogger)
	return w.syncService.Sync(ctx, logger, jb.Args.DataSourceID)
}
