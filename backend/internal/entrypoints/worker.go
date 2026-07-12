package entrypoints

import (
	"context"
	"fmt"
	"log/slog"
	"os/exec"
	"path/filepath"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	"github.com/amyasnikov/iacinator/internal/infra/db"
	"github.com/amyasnikov/iacinator/internal/infra/iac"
	"github.com/amyasnikov/iacinator/internal/infra/worker"
	portsiac "github.com/amyasnikov/iacinator/internal/ports/iac"
	"github.com/amyasnikov/iacinator/internal/service/data"
	svcinfra "github.com/amyasnikov/iacinator/internal/service/infra"
	svcprovider "github.com/amyasnikov/iacinator/internal/service/provider"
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
	workers, err := c.buildWorkers(pool)
	if err != nil {
		return err
	}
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
	<-client.Stopped()
	return nil
}

func (c WorkerConfig) buildWorkers(pool *pgxpool.Pool) (*river.Workers, error) {
	workers := river.NewWorkers()
	river.AddWorker(workers, worker.NewSampleWorker())
	river.AddWorker(workers, c.buildSyncWorker(pool))
	applyService := c.buildApplyService(pool)
	river.AddWorker(workers, worker.NewCalcDiffWorker(applyService))
	river.AddWorker(workers, worker.NewApplyWorker(applyService))
	schemaSyncWorker, err := c.buildProviderTypeSchemaSyncWorker(pool)
	if err != nil {
		return nil, err
	}
	river.AddWorker(workers, schemaSyncWorker)
	return workers, nil
}

func (c WorkerConfig) buildSyncWorker(pool *pgxpool.Pool) *worker.SyncWorker {
	withUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) data.DataFileUoW {
		return db.NewPgUoW(conn)
	})
	svc := data.NewGitSyncService(withUoW, c.SyncConfig.TmpDir, c.SyncConfig.FileBatchSize)
	return worker.NewSyncWorker(svc)
}

func (c WorkerConfig) buildApplyService(pool *pgxpool.Pool) *svcinfra.ApplyService {
	withUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) svcinfra.InfraTenantUoW {
		return db.NewPgUoW(conn)
	})
	materializeModule := c.moduleMaterializer(pool)
	return svcinfra.NewApplyService(
		withUoW,
		func(ctx context.Context, infra domaininfra.Infra, fn func(portsiac.IaCTenantApplier) error) error {
			if infra.Type != domaininfra.InfraTypeTerraform {
				return fmt.Errorf("unsupported iac adapter %q", infra.Type)
			}
			terraformAdapter, err := iac.NewTerraformTenantAdapter(
				infra.Executable,
				nil,
				materializeModule,
			)
			if err != nil {
				return err
			}
			return fn(terraformAdapter)
		},
	)
}

func (c WorkerConfig) moduleMaterializer(pool *pgxpool.Pool) iac.ModuleMaterializer {
	withUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) data.DataFileUoW {
		return db.NewPgUoW(conn)
	})
	return func(
		ctx context.Context,
		source datasource.GenericDataSource,
		modulePath string,
	) (dir string, err error) {
		fileDir, err := filepath.Abs(filepath.Join(c.SyncConfig.TmpDir, "iacinator", "datasources"))
		if err != nil {
			return "", err
		}
		err = withUoW(ctx, func(uow data.DataFileUoW) error {
			writedown := data.WritedownService{
				DataFileRepository: uow.DataFileRepo(),
				FileDir:            fileDir,
			}
			dir, err = writedown.WriteDownPartial(ctx, source, modulePath)
			return err
		})
		return dir, err
	}
}

func (c WorkerConfig) buildProviderTypeSchemaSyncWorker(
	pool *pgxpool.Pool,
) (*worker.ProviderTypeSchemaSyncWorker, error) {
	withUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) svcprovider.ProviderTypeUoW {
		return db.NewPgUoW(conn)
	})
	// TODO: implement more generic way of providing iac adapters to the workers
	terraformPath, err := exec.LookPath("terraform")
	if err != nil {
		return nil, fmt.Errorf("terraform executable: %w", err)
	}
	terraformAdapter, err := iac.NewTerraformAdapter(terraformPath, nil)
	if err != nil {
		return nil, err
	}
	svc := svcprovider.NewProviderTypeSchemaSyncService(withUoW, terraformAdapter)
	return worker.NewProviderTypeSchemaSyncWorker(svc), nil
}
