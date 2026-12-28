package entrypoints

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"

	"github.com/amyasnikov/ibf/internal/domain/datasource"
	"github.com/amyasnikov/ibf/internal/infra/db"
	tf "github.com/amyasnikov/ibf/internal/infra/iac/terraform"
	"github.com/amyasnikov/ibf/internal/infra/worker"
	portsiac "github.com/amyasnikov/ibf/internal/ports/iac"
	"github.com/amyasnikov/ibf/internal/service/data"
	svcinfra "github.com/amyasnikov/ibf/internal/service/infra"
	svcprovider "github.com/amyasnikov/ibf/internal/service/provider"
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
	defer pool.Close()
	return c.run(ctx, pool)
}

func (c WorkerConfig) run(ctx context.Context, pool *pgxpool.Pool) error {
	workers := c.buildWorkers(pool)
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
		// Startup aborted by shutdown is a clean stop, not a failure
		if errors.Is(err, context.Canceled) {
			return nil
		}
		return fmt.Errorf("failed to start river client: %w", err)
	}
	<-ctx.Done()
	<-client.Stopped()
	return nil
}

func (c WorkerConfig) buildWorkers(pool *pgxpool.Pool) *river.Workers {
	workers := river.NewWorkers()
	river.AddWorker(workers, worker.NewSampleWorker())
	river.AddWorker(workers, c.buildSyncWorker(pool))
	adapterFactory := tf.NewIaCAdapterFactory(c.fileMaterializer(pool))
	applyService := c.buildApplyService(pool, adapterFactory.WithAdapter)
	river.AddWorker(workers, worker.NewCalcDiffWorker(applyService))
	river.AddWorker(workers, worker.NewApplyWorker(applyService))
	river.AddWorker(workers, worker.NewCalcImportWorker(applyService))
	river.AddWorker(workers, worker.NewDoImportWorker(applyService))
	river.AddWorker(workers, c.buildProviderTypeSchemaSyncWorker(pool, adapterFactory.WithAdapter))
	withProviderSyncUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) svcprovider.SyncRunUoW {
		return db.NewPgUoW(conn)
	})
	river.AddWorker(workers, worker.NewProviderSyncWorker(svcprovider.NewSyncRunService(withProviderSyncUoW)))
	return workers
}

func (c WorkerConfig) buildSyncWorker(pool *pgxpool.Pool) *worker.SyncWorker {
	withUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) data.DataFileUoW {
		return db.NewPgUoW(conn)
	})
	svc := data.NewDataSourceSyncService(withUoW, c.SyncConfig.TmpDir, c.SyncConfig.FileBatchSize)
	return worker.NewSyncWorker(svc)
}

func (c WorkerConfig) buildApplyService(
	pool *pgxpool.Pool,
	withAdapter portsiac.WithIaCAdapter,
) *svcinfra.ApplyService {
	withUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) svcinfra.InfraScopeUoW {
		return db.NewPgUoW(conn)
	})
	withUoWTX := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) svcinfra.InfraScopeUoW {
		return db.NewPgUoW(conn)
	})
	return svcinfra.NewApplyService(withUoW, withUoWTX, withAdapter)
}

func (c WorkerConfig) fileMaterializer(pool *pgxpool.Pool) tf.FileMaterializer {
	withUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) data.DataFileUoW {
		return db.NewPgUoW(conn)
	})
	return func(ctx context.Context, source datasource.GenericDataSource, dsPath string) (dir string, err error) {
		fileDir, err := filepath.Abs(filepath.Join(c.SyncConfig.TmpDir, "ibf", "datasources"))
		if err != nil {
			return "", err
		}
		err = withUoW(ctx, func(uow data.DataFileUoW) error {
			writedown := data.WritedownService{
				DataFileRepository: uow.DataFileRepo(),
				FileDir:            fileDir,
			}
			dir, err = writedown.WriteDownPartial(ctx, source, dsPath)
			return err
		})
		return dir, err
	}
}

func (c WorkerConfig) buildProviderTypeSchemaSyncWorker(
	pool *pgxpool.Pool,
	withAdapter portsiac.WithIaCAdapter,
) *worker.ProviderTypeSchemaSyncWorker {
	withUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) svcprovider.ProviderTypeUoW {
		return db.NewPgUoW(conn)
	})
	svc := svcprovider.NewProviderTypeSchemaSyncService(withUoW, withAdapter)
	return worker.NewProviderTypeSchemaSyncWorker(svc)
}
