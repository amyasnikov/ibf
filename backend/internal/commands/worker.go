package commands

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/infra/db"
	"github.com/amyasnikov/iacinator/internal/infra/worker"
	"github.com/amyasnikov/iacinator/internal/service/dataservice"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
)

type WorkerConfig struct {
	DBString    string
	MaxParallel int
}

func (c WorkerConfig) Run(ctx context.Context) error {
	pool, err := pgxpool.New(ctx, c.DBString)
	if err != nil {
		return err
	}
	workers := c.buildWorkers(pool)
	defer pool.Close()
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Queues: map[string]river.QueueConfig{
			river.QueueDefault: {MaxWorkers: c.MaxParallel},
		},
		Workers: workers,
	})
	if err != nil {
		return err
	}
	return client.Start(ctx)
}

func (c WorkerConfig) buildWorkers(pool *pgxpool.Pool) *river.Workers {
	workers := river.NewWorkers()

	syncWorker := worker.SyncWorker{
		syncService: syncService,
	}
	river.AddWorker(workers, syncWorker)
	return workers
}

func (c WorkerConfig) buildSyncService(pool *pgxpool.Pool) *worker.SyncService {
	withUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) dataservice.UoW {
		return db.NewPgUoW(conn)
	})
}

var d dataservice.DataFileRWRepository = &db.DataFileRepository{}
