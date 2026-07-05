package worker

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/amyasnikov/iacinator/internal/domain/job"
)

type ProviderTypeSchemaSyncArgs struct {
	JobID          int64 `json:"job_id,omitempty"`
	ProviderTypeID int64 `json:"provider_type_id"`
}

func (a ProviderTypeSchemaSyncArgs) Kind() string {
	return string(job.WorkflowProviderTypeSchemaSync)
}

func (a *ProviderTypeSchemaSyncArgs) SetJobID(id int64) {
	a.JobID = id
}

type ProviderTypeSchemaSyncWorker struct {
	river.WorkerDefaults[ProviderTypeSchemaSyncArgs]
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
	jb *river.Job[ProviderTypeSchemaSyncArgs],
) error {
	logger := ctx.Value(loggerContextKey).(*job.JobLogger)
	return w.syncService.SyncProviderTypeSchema(ctx, logger, jb.Args.ProviderTypeID)
}
