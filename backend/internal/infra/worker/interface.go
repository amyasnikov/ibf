package worker

import (
	"context"

	portslogger "github.com/amyasnikov/iacinator/internal/ports/logger"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type SyncService interface {
	Sync(ctx context.Context, logger portslogger.Logger, datasourceId int64) error
}

type ProviderTypeSchemaSyncService interface {
	SyncProviderTypeSchema(
		ctx context.Context,
		logger portslogger.Logger,
		providerTypeID int64,
	) error
}

type TenantApplyService interface {
	CalcDiff(ctx context.Context, tenantID, userID int64, blockIDs []int64) error
	Apply(ctx context.Context, tenantID, userID int64, blockIDs []int64) error
}

type BaseUoW interface {
	Begin(ctx context.Context) error
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

type JobUoW interface {
	BaseUoW
	JobRepo() repository.JobRepository
}

type WithJobUoW func(context.Context, func(JobUoW) error) error
