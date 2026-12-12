package worker

import (
	"context"

	"github.com/riverqueue/river"

	svcprovider "github.com/amyasnikov/ibf/internal/service/provider"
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
	return w.syncService.SyncProviderTypeSchema(ctx, jb.Args.ProviderTypeID)
}
