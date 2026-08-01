//go:build integration

package helpers

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/suite"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/amyasnikov/iacinator/internal/entrypoints"
)

type DBSuite struct {
	suite.Suite
	Ctx       context.Context
	Cancel    context.CancelFunc
	Container *postgres.PostgresContainer
	DBURL     string
	Pool      *pgxpool.Pool
}

func (s *DBSuite) SetupSuite() {
	s.Ctx, s.Cancel = context.WithCancel(context.Background())
	container, err := postgres.Run(
		s.Ctx,
		"postgres:17",
		postgres.WithDatabase("iacinator_test"),
		postgres.WithUsername("iacinator"),
		postgres.WithPassword("iacinator"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).WithStartupTimeout(30*time.Second)),
	)
	s.Require().NoError(err)
	s.Container = container

	dbURL, err := container.ConnectionString(s.Ctx, "sslmode=disable")
	s.Require().NoError(err)
	s.DBURL = dbURL

	cfg := entrypoints.MigrationConfig{
		Command:  entrypoints.CommandUp,
		DbString: dbURL,
	}
	s.Require().NoError(cfg.Migrate(s.Ctx))

	pool, err := pgxpool.New(s.Ctx, dbURL)
	s.Require().NoError(err)
	s.Pool = pool
	s.Require().NoError(pool.Ping(s.Ctx))
}

func (s *DBSuite) TearDownSuite() {
	if s.Pool != nil {
		s.Pool.Close()
	}
	if s.Container != nil {
		_ = s.Container.Terminate(s.Ctx)
	}
	if s.Cancel != nil {
		s.Cancel()
	}
}

func (s *DBSuite) TruncateTables(tables ...string) {
	if len(tables) == 0 {
		return
	}
	sql := fmt.Sprintf(
		"TRUNCATE TABLE %s RESTART IDENTITY CASCADE",
		strings.Join(tables, ", "),
	)
	_, err := s.Pool.Exec(s.Ctx, sql)
	s.Require().NoError(err)
}

// EnsureMockAuthUser creates the user referenced by rest.MockAuthMiddleware (id 1).
func (s *DBSuite) EnsureMockAuthUser() {
	_, err := s.Pool.Exec(
		s.Ctx,
		`INSERT INTO users (id, username, email, password_hash, is_superuser)
		 VALUES (1, 'mock', 'mock@example.com', 'unused', true)
		 ON CONFLICT (id) DO UPDATE
		 SET username = EXCLUDED.username,
		     email = EXCLUDED.email,
		     password_hash = EXCLUDED.password_hash,
		     is_superuser = EXCLUDED.is_superuser`,
	)
	s.Require().NoError(err)
	_, err = s.Pool.Exec(
		s.Ctx,
		`SELECT setval(pg_get_serial_sequence('users', 'id'), (SELECT COALESCE(MAX(id), 1) FROM users))`,
	)
	s.Require().NoError(err)
}
