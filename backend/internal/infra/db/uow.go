package db

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/amyasnikov/infrabuf/internal/infra/worker"
	"github.com/amyasnikov/infrabuf/internal/ports/jobrunner"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
)

type PgUoW struct {
	proxy       *connProxy
	jobGovernor jobrunner.JobGovernor
}

func NewPgUoW(conn *pgxpool.Conn) *PgUoW {
	return &PgUoW{
		proxy: &connProxy{
			conn: conn,
		},
	}
}

func NewPgUoWWithJobRunner(conn *pgxpool.Conn, riverClient *river.Client[pgx.Tx]) *PgUoW {
	uow := NewPgUoW(conn)
	if riverClient != nil {
		uow.jobGovernor = worker.NewRiverRunner(riverClient, uow)
	}
	return uow
}

func (u *PgUoW) JobRunner() jobrunner.JobRunner {
	return u.jobGovernor
}

func (u *PgUoW) JobCanceller() jobrunner.JobCanceller {
	return u.jobGovernor
}

func (u *PgUoW) CurrentTx() (pgx.Tx, error) {
	return u.proxy.currentTx()
}

func (u *PgUoW) Begin(ctx context.Context) error {
	return u.proxy.Begin(ctx)
}

func (u *PgUoW) Commit(ctx context.Context) error {
	return u.proxy.Commit(ctx)
}

func (u *PgUoW) Rollback(ctx context.Context) error {
	return u.proxy.Rollback(ctx)
}

func (u *PgUoW) Release() {
	u.proxy.Release()
}

func (u *PgUoW) DataFileRepo() repository.DataFileRepository {
	return &DataFileRepository{
		db: u.proxy,
	}
}

func (u *PgUoW) DataSourceRepo() repository.DataSourceRepository {
	return &DataSourceRepository{
		db: u.proxy,
	}
}

func (u *PgUoW) InfraRepo() repository.InfraRepository {
	return &InfraRepository{
		db: u.proxy,
	}
}

func (u *PgUoW) InfraScopeRepo() repository.InfraScopeRepository {
	return &InfraScopeRepository{
		db: u.proxy,
	}
}

func (u *PgUoW) ProviderTypeRepo() repository.ProviderTypeRepository {
	return &ProviderTypeRepository{
		db: u.proxy,
	}
}

func (u *PgUoW) ProviderRepo() repository.ProviderRepository {
	return &ProviderRepository{
		db: u.proxy,
	}
}

func (u *PgUoW) BlockTemplateRepo() repository.BlockTemplateRepository {
	return &BlockTemplateRepository{
		db: u.proxy,
	}
}

func (u *PgUoW) BlockRepo() repository.BlockRepository {
	return &BlockRepository{
		db: u.proxy,
	}
}

func (u *PgUoW) SavedFilterRepo() repository.SavedFilterRepository {
	return &SavedFilterRepository{db: u.proxy}
}

func (u *PgUoW) JobRepo() repository.JobRepository {
	return &JobRepository{
		db: u.proxy,
	}
}

func (u *PgUoW) TeamRepo() repository.TeamRepository {
	return &TeamRepository{
		db: u.proxy,
	}
}

func (u *PgUoW) UserRepo() repository.UserRepository {
	return &UserRepository{
		db: u.proxy,
	}
}

func (u *PgUoW) SessionRepo() repository.SessionRepository {
	return &SessionRepository{
		db: u.proxy,
	}
}

func (u *PgUoW) ApiTokenRepo() repository.ApiTokenRepository {
	return &ApiTokenRepository{
		db: u.proxy,
	}
}

func (u *PgUoW) PermissionRepo() repository.PermissionRepository {
	return &PermissionRepository{
		db: u.proxy,
	}
}

func (u *PgUoW) AuditRepo() repository.AuditRepository {
	return &AuditRepository{db: u.proxy}
}

func (u *PgUoW) SettingsRepo() repository.SettingsRepository {
	return &SettingsRepository{
		db: u.proxy,
	}
}
