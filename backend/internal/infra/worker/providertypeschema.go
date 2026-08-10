package worker

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/amyasnikov/iacinator/internal/domain/job"
	svcprovider "github.com/amyasnikov/iacinator/internal/service/provider"
)

type ProviderTypeSchemaSyncWorker struct {
	river.WorkerDefaults[svcprovider.ProviderTypeSchemaSyncArgs]
	syncService providerTypeSchemaSyncService
}

func NewProviderTypeSchemaSyncWorker(
	syncService providerTypeSchemaSyncService,
) *ProviderTypeSchemaSyncWorker {
	return &ProviderTypeSchemaSyncWorker{
		syncService: syncService,
	}
}

func (w *ProviderTypeSchemaSyncWorker) Work(
	ctx context.Context,
	jb *river.Job[svcprovider.ProviderTypeSchemaSyncArgs],
) error {
	keeper := ctx.Value(keeperContextKey).(*job.JobKeeper)
	return w.syncService.SyncProviderTypeSchema(ctx, keeper, jb.Args.ProviderTypeID)
}
