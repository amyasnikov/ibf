package worker

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/riverqueue/river"
)

type SyncArgs struct {
	JobID        int64 `json:"job_id,omitempty"`
	DataSourceID int64 `json:"data_source_id"`
}

func (a SyncArgs) Kind() string {
	return "sync"
}

func (a *SyncArgs) SetJobID(id int64) {
	a.JobID = id
}

type SyncWorker struct {
	river.WorkerDefaults[SyncArgs]
	syncService SyncService
}

func NewSyncWorker(syncService SyncService) *SyncWorker {
	return &SyncWorker{
		syncService: syncService,
	}
}

func (w *SyncWorker) Work(ctx context.Context, jb *river.Job[SyncArgs]) error {
	logger := ctx.Value("logger").(*job.JobLogger)
	svc := w.syncService.WithLogger(logger)
	return svc.Sync(ctx, jb.Args.DataSourceID)
}
