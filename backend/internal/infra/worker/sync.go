package worker

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/amyasnikov/iacinator/internal/domain/job"
	svcdata "github.com/amyasnikov/iacinator/internal/service/data"
)

type SyncWorker struct {
	river.WorkerDefaults[svcdata.SyncArgs]
	syncService syncService
}

func NewSyncWorker(syncService syncService) *SyncWorker {
	return &SyncWorker{
		syncService: syncService,
	}
}

func (w *SyncWorker) Work(ctx context.Context, jb *river.Job[svcdata.SyncArgs]) error {
	keeper := ctx.Value(keeperContextKey).(*job.JobKeeper)
	return w.syncService.Sync(ctx, keeper, jb.Args.DataSourceID)
}
