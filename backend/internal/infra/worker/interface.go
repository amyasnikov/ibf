package worker

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	"github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/service/dataservice"
)

type SyncService interface {
	Sync(ctx context.Context, ds datasource.GenericDataSource) error
	WithLogger(logger dataservice.Logger) SyncService
	WithUoW(uow dataservice.UoW) SyncService
}



type JobRepository interface {
	GetByID(ctx context.Context, id int64) (job.Job, error)
	Update(ctx context.Context, jb job.Job) error
	StartNew(ctx context.Context, wf job.Workflow, arguments []byte) (job.Job, error)
	ScheduleNew(ctx context.Context, wf job.Workflow, arguments []byte) (job.Job, error)
}

type BaseUoW interface {
	Begin(ctx context.Context) error
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

type JobUoW interface {
	BaseUoW
	JobRepo() JobRepository
	Release()
}

type JobArgs interface {
	Kind() string
	SetJobID(id int64)
}
