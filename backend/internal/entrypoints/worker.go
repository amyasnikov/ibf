package entrypoints

import (
	"context"
	"fmt"

	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"

	"github.com/amyasnikov/iacinator/internal/infra/db"
	"github.com/amyasnikov/iacinator/internal/infra/worker"
	"github.com/amyasnikov/iacinator/internal/service/dataservice"
)

type SyncConfig struct {
	FileBatchSize int
	TmpDir        string
}

type WorkerConfig struct {
	DBString    string
	MaxParallel int
	SyncConfig  SyncConfig
}

func (c WorkerConfig) Run(ctx context.Context) error {
	pool, err := pgxpool.New(ctx, c.DBString)
	if err != nil {
		return err
	}
	workers := c.buildWorkers(pool)
	defer pool.Close()
	withUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) worker.JobUoW {
		return db.NewPgUoW(conn)
	})
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Queues: map[string]river.QueueConfig{
			river.QueueDefault: {MaxWorkers: c.MaxParallel},
		},
		Workers: workers,
		Middleware: []rivertype.Middleware{
			worker.NewJobLogMiddleware(withUoW),
		},
	})
	if err != nil {
		return err
	}
	host := fmt.Sprintf("%s:%d", pool.Config().ConnConfig.Host, pool.Config().ConnConfig.Port)
	slog.Info("Worker started", "connected_to", host)
	if err := client.Start(ctx); err != nil {
		return fmt.Errorf("failed to start river client: %w", err)
	}
	<-ctx.Done()
	return nil
}

func (c WorkerConfig) buildWorkers(pool *pgxpool.Pool) *river.Workers {
	workers := river.NewWorkers()
	river.AddWorker(workers, worker.NewSampleWorker())
	river.AddWorker(workers, c.buildSyncWorker(pool))
	return workers
}

func (c WorkerConfig) buildSyncWorker(pool *pgxpool.Pool) *worker.SyncWorker {
	withUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) dataservice.UoW {
		return db.NewPgUoW(conn)
	})
	svc := dataservice.NewGitSyncService(withUoW, c.SyncConfig.TmpDir, c.SyncConfig.FileBatchSize)
	return worker.NewSyncWorker(svc)
}
