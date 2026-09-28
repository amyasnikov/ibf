package worker

import (
	"context"

	portslogger "github.com/amyasnikov/iacinator/internal/ports/logger"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	svcinfra "github.com/amyasnikov/iacinator/internal/service/infra"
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

type scopeApplyService interface {
	CalcDiff(ctx context.Context, scopeID int64, blockIDs []int64) (svcinfra.DiffJobOutput, error)
	ApplyPlanned(ctx context.Context, scopeID int64, blockIDs []int64, digest []byte) error
	CalcImport(ctx context.Context, scopeID int64, blockIDs []int64) (svcinfra.CalcImportJobOutput, error)
	DoImport(
		ctx context.Context,
		scopeID int64,
		resources []svcinfra.ImportResource,
	) (svcinfra.DoImportJobOutput, error)
}

type baseUoW interface {
	Begin(ctx context.Context) error
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

type JobUoW interface {
	baseUoW
	JobRepo() repository.JobRepository
}

type withJobUoW func(context.Context, func(JobUoW) error) error
