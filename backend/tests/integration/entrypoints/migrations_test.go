//go:build integration

package entrypoints_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/ibf/internal/entrypoints"
	"github.com/amyasnikov/ibf/tests/integration/helpers"
)

type MigrationSuite struct {
	helpers.DBSuite
}

func (s *MigrationSuite) TestStatusRunsSuccessfully() {
	cfg := entrypoints.MigrationConfig{
		Command:  entrypoints.CommandStatus,
		DbString: s.DBURL,
	}
	err := cfg.Migrate(s.Ctx)
	s.Require().NoError(err)
}

func (s *MigrationSuite) TestProviderSyncMigrationRoundTrip() {
	cfg := entrypoints.MigrationConfig{Command: entrypoints.CommandDown, DbString: s.DBURL}
	s.Require().NoError(cfg.Migrate(s.Ctx))
	s.checkInfraTeamDeleteAction("c")
	_, err := s.Pool.Exec(s.Ctx, `
		INSERT INTO teams (id, short_name, full_name) VALUES (10, 'NET', 'Network');
		INSERT INTO infras (id, team_id, name) VALUES (11, 10, 'devices');
		INSERT INTO provider_types (id, infra_id, name, link, version) VALUES (12, 11, 'net', 'example/net', '1');
		INSERT INTO providers (id, infra_id, provider_type_id, name) VALUES (13, 11, 12, 'switch');`)
	s.Require().NoError(err)

	cfg.Command = entrypoints.CommandUp
	s.Require().NoError(cfg.Migrate(s.Ctx))
	s.checkInfraTeamDeleteAction("r")
	var managed bool
	s.Require().NoError(s.Pool.QueryRow(s.Ctx, "SELECT managed_by_sync FROM providers WHERE id = 13").Scan(&managed))
	s.False(managed)
}

func (s *MigrationSuite) checkInfraTeamDeleteAction(want string) {
	var action string
	s.Require().NoError(s.Pool.QueryRow(s.Ctx, `
		SELECT confdeltype::text FROM pg_constraint
		WHERE conname = 'infras_team_id_fkey' AND conrelid = 'infras'::regclass
	`).Scan(&action))
	s.Equal(want, action)
}

func TestMigrationSuite(t *testing.T) {
	suite.Run(t, new(MigrationSuite))
}
