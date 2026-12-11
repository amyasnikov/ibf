package worker

import (
	"context"

	domainjob "github.com/amyasnikov/ibf/internal/domain/job"
	portslogger "github.com/amyasnikov/ibf/internal/ports/logger"
	"github.com/amyasnikov/ibf/internal/ports/repository"
	svcinfra "github.com/amyasnikov/ibf/internal/service/infra"
	"github.com/amyasnikov/ibf/internal/service/jobs"
	svcprovider "github.com/amyasnikov/ibf/internal/service/provider"
)

type syncService interface {
	Sync(ctx context.Context, logger portslogger.Logger, datasourceId int64) error
}

type providerTypeSchemaSyncService interface {
	SyncProviderTypeSchema(
		ctx context.Context,
		logger portslogger.Logger,
		providerTypeID int64,
	) error
}

type providerSyncService interface {
	Run(context.Context, *domainjob.JobKeeper, svcprovider.SyncArgs) error
}

type scopeApplyService interface {
	CalcDiff(ctx context.Context, scopeID int64, blockIDs []int64) (svcinfra.DiffResult, error)
	ApplyPlanned(ctx context.Context, scopeID int64, blockIDs []int64, digest []byte) error
	CalcImport(ctx context.Context, scopeID int64, blockIDs []int64) (svcinfra.CalcImportResult, error)
	DoImport(
		ctx context.Context,
		scopeID int64,
		resources []svcinfra.ImportResource,
	) (svcinfra.DoImportResult, error)
}

type baseUoW interface {
	Begin(ctx context.Context) error
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

type JobUoW interface {
	baseUoW
	jobs.InfraWorkLockUoW
	JobRepo() repository.JobRepository
}

type withJobUoW func(context.Context, func(JobUoW) error) error
