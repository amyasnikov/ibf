package worker

import (
	"context"

	"github.com/riverqueue/river"

	domainjob "github.com/amyasnikov/ibf/internal/domain/job"
	svcprovider "github.com/amyasnikov/ibf/internal/service/provider"
)

type ProviderSyncWorker struct {
	river.WorkerDefaults[svcprovider.SyncArgs]
	service providerSyncService
}

func NewProviderSyncWorker(service providerSyncService) *ProviderSyncWorker {
	return &ProviderSyncWorker{service: service}
}

func (w *ProviderSyncWorker) Work(ctx context.Context, jb *river.Job[svcprovider.SyncArgs]) error {
	keeper := ctx.Value(keeperContextKey).(*domainjob.JobKeeper)
	return w.service.SyncProviders(ctx, keeper, jb.Args)
}
