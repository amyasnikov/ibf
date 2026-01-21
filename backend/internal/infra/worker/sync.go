package worker

import (
	"context"

	jobs "github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/service/dataservice"
	"github.com/riverqueue/river"
)

type SyncArgs struct {
	JobID int64 `json:"job_id,omitempty"`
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
	dbFactory func (ctx context.Context) (dataservice.UoW, error)
	syncService SyncService
}



func (w *SyncWorker) Work(ctx context.Context, job *river.Job[SyncArgs]) error {
    logger := ctx.Value("logger").(*jobs.JobLogger)
	db, err := w.dbFactory(ctx)
	if err != nil {
		return err
	}
	defer db.Release()
	svc := w.syncService.WithUoW(db).WithLogger(logger)
	dsWithMeta, err := db.DataSourceRepo().GetByID(ctx, job.Args.DataSourceID)
	if err != nil {
		return err
	}
	return svc.Sync(ctx, dsWithMeta.Obj)
}
