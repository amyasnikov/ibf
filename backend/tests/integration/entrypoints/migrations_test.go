//go:build integration

package entrypoints_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/infrabuf/internal/entrypoints"
	"github.com/amyasnikov/infrabuf/tests/integration/helpers"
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

func TestMigrationSuite(t *testing.T) {
	suite.Run(t, new(MigrationSuite))
}
