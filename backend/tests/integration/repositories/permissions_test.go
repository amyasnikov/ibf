//go:build integration

package repositories

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/infra/db"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/tests/integration/helpers"
)

type PermissionRepositorySuite struct {
	helpers.DBSuite
}

func (s *PermissionRepositorySuite) SetupTest() {
	s.ensureInfraTenantsTable()
	s.TruncateTables("infra_tenants", "data_files", "data_sources", "infras", "team_users", "teams", "users")
}

func (s *PermissionRepositorySuite) withRepo(
	ctx context.Context,
	fn func(repo repository.PermissionRepository),
) {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	fn(uow.PermissionRepo())
}

// --- helpers ---

func (s *PermissionRepositorySuite) createUser(username string) int64 {
	row := s.Pool.QueryRow(s.Ctx,
		`INSERT INTO users (username, email, password_hash)
		 VALUES ($1, $2, $3) RETURNING id`,
		username, username+"@test.com", "hash",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *PermissionRepositorySuite) createTeam(shortName, fullName string) int64 {
	row := s.Pool.QueryRow(s.Ctx,
		`INSERT INTO teams (short_name, full_name) VALUES ($1, $2) RETURNING id`,
		shortName, fullName,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *PermissionRepositorySuite) addUserToTeam(userID, teamID int64) {
	_, err := s.Pool.Exec(s.Ctx,
		`INSERT INTO team_users (user_id, team_id) VALUES ($1, $2)`,
		userID, teamID,
	)
	s.Require().NoError(err)
}

func (s *PermissionRepositorySuite) createDataSource(teamID int64, name string) int64 {
	row := s.Pool.QueryRow(s.Ctx,
		`INSERT INTO data_sources (team_id, name, type, type_values)
		 VALUES ($1, $2, 'local', '{}') RETURNING id`,
		teamID, name,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *PermissionRepositorySuite) createInfra(teamID int64, name string) int64 {
	row := s.Pool.QueryRow(s.Ctx,
		`INSERT INTO infras (team_id, name, description, type, dedup_is_suffix)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		teamID, name, "desc", "terraform", false,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *PermissionRepositorySuite) ensureInfraTenantsTable() {
	_, err := s.Pool.Exec(s.Ctx, `
		CREATE TABLE IF NOT EXISTS infra_tenants (
			id BIGSERIAL PRIMARY KEY,
			infra_id BIGINT NOT NULL REFERENCES infras(id) ON DELETE CASCADE,
			granted_to BIGINT NOT NULL REFERENCES teams(id) ON DELETE CASCADE
		)
	`)
	s.Require().NoError(err)
}

func (s *PermissionRepositorySuite) createInfraTenant(infraID, grantedToTeamID int64) int64 {
	row := s.Pool.QueryRow(s.Ctx,
		`INSERT INTO infra_tenants (infra_id, granted_to) VALUES ($1, $2) RETURNING id`,
		infraID, grantedToTeamID,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *PermissionRepositorySuite) createDataFile(dataSourceID int64, path string) int64 {
	row := s.Pool.QueryRow(s.Ctx,
		`INSERT INTO data_files (data_source_id, path, data, checksum, is_used)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		dataSourceID, path, []byte("content"), "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", false,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

// --- IsUserInTeams ---

func (s *PermissionRepositorySuite) TestIsUserInTeam_True() {
	ctx := context.Background()
	userID := s.createUser("alice")
	teamID := s.createTeam("ALPHA", "Alpha Team")
	s.addUserToTeam(userID, teamID)

	s.withRepo(ctx, func(repo repository.PermissionRepository) {
		ok, err := repo.IsUserInTeams(ctx, userID, teamID)
		s.Require().NoError(err)
		s.True(ok)
	})
}

func (s *PermissionRepositorySuite) TestIsUserInTeam_False() {
	ctx := context.Background()
	userID := s.createUser("alice")
	teamID := s.createTeam("ALPHA", "Alpha Team")

	s.withRepo(ctx, func(repo repository.PermissionRepository) {
		ok, err := repo.IsUserInTeams(ctx, userID, teamID)
		s.Require().NoError(err)
		s.False(ok)
	})
}

func (s *PermissionRepositorySuite) TestIsUserInTeam_NonExistentUser() {
	ctx := context.Background()
	teamID := s.createTeam("ALPHA", "Alpha Team")

	s.withRepo(ctx, func(repo repository.PermissionRepository) {
		ok, err := repo.IsUserInTeams(ctx, 99999, teamID)
		s.Require().NoError(err)
		s.False(ok)
	})
}

func (s *PermissionRepositorySuite) TestIsUserInTeam_MultipleTeams() {
	ctx := context.Background()
	userID := s.createUser("alice")
	teamA := s.createTeam("ALPHA", "Alpha Team")
	teamB := s.createTeam("BETA", "Beta Team")
	s.addUserToTeam(userID, teamA)

	s.withRepo(ctx, func(repo repository.PermissionRepository) {
		ok, err := repo.IsUserInTeams(ctx, userID, teamA)
		s.Require().NoError(err)
		s.True(ok)

		ok, err = repo.IsUserInTeams(ctx, userID, teamB)
		s.Require().NoError(err)
		s.False(ok)
	})
}

// --- GetOwnerTeamID: Team ---

func (s *PermissionRepositorySuite) TestGetOwnerTeamID_Team() {
	ctx := context.Background()
	teamID := s.createTeam("ALPHA", "Alpha Team")

	s.withRepo(ctx, func(repo repository.PermissionRepository) {
		got, err := repo.GetOwnerTeamID(ctx, meta.EntityTypeTeam, teamID)
		s.Require().NoError(err)
		s.Equal(teamID, got)
	})
}

// --- GetOwnerTeamID: DataSource ---

func (s *PermissionRepositorySuite) TestGetOwnerTeamID_DataSource() {
	ctx := context.Background()
	teamID := s.createTeam("ALPHA", "Alpha Team")
	dsID := s.createDataSource(teamID, "ds-one")

	s.withRepo(ctx, func(repo repository.PermissionRepository) {
		got, err := repo.GetOwnerTeamID(ctx, meta.EntityTypeDataSource, dsID)
		s.Require().NoError(err)
		s.Equal(teamID, got)
	})
}

func (s *PermissionRepositorySuite) TestGetOwnerTeamID_DataSourceNotFound() {
	ctx := context.Background()

	s.withRepo(ctx, func(repo repository.PermissionRepository) {
		_, err := repo.GetOwnerTeamID(ctx, meta.EntityTypeDataSource, 99999)
		s.Require().True(errors.Is(err, db.ErrNotFound))
	})
}

// --- GetOwnerTeamID: Infra ---

func (s *PermissionRepositorySuite) TestGetOwnerTeamID_Infra() {
	ctx := context.Background()
	teamID := s.createTeam("ALPHA", "Alpha Team")
	infraID := s.createInfra(teamID, "core")

	s.withRepo(ctx, func(repo repository.PermissionRepository) {
		got, err := repo.GetOwnerTeamID(ctx, meta.EntityTypeInfra, infraID)
		s.Require().NoError(err)
		s.Equal(teamID, got)
	})
}

func (s *PermissionRepositorySuite) TestGetOwnerTeamID_InfraNotFound() {
	ctx := context.Background()

	s.withRepo(ctx, func(repo repository.PermissionRepository) {
		_, err := repo.GetOwnerTeamID(ctx, meta.EntityTypeInfra, 99999)
		s.Require().True(errors.Is(err, db.ErrNotFound))
	})
}

// --- GetOwnerTeamID: DataFile ---

func (s *PermissionRepositorySuite) TestGetOwnerTeamID_DataFile() {
	ctx := context.Background()
	teamID := s.createTeam("ALPHA", "Alpha Team")
	dsID := s.createDataSource(teamID, "ds-one")
	dfID := s.createDataFile(dsID, "config.yaml")

	s.withRepo(ctx, func(repo repository.PermissionRepository) {
		got, err := repo.GetOwnerTeamID(ctx, meta.EntityTypeDataFile, dfID)
		s.Require().NoError(err)
		s.Equal(teamID, got)
	})
}

func (s *PermissionRepositorySuite) TestGetOwnerTeamID_DataFileNotFound() {
	ctx := context.Background()

	s.withRepo(ctx, func(repo repository.PermissionRepository) {
		_, err := repo.GetOwnerTeamID(ctx, meta.EntityTypeDataFile, 99999)
		s.Require().True(errors.Is(err, db.ErrNotFound))
	})
}

// --- GetOwnerTeamID: unsupported entity type ---

func (s *PermissionRepositorySuite) TestGetOwnerTeamID_UnsupportedEntityType() {
	ctx := context.Background()

	s.withRepo(ctx, func(repo repository.PermissionRepository) {
		_, err := repo.GetOwnerTeamID(ctx, meta.EntityType("unknown"), 1)
		s.Require().Error(err)
		s.Contains(err.Error(), "not supported")
	})
}

// --- GetGranteeTeamID: unsupported for current entities ---

func (s *PermissionRepositorySuite) TestGetGranteeTeamID_UnsupportedForDataSource() {
	ctx := context.Background()

	s.withRepo(ctx, func(repo repository.PermissionRepository) {
		_, err := repo.GetGranteeTeamID(ctx, meta.EntityTypeDataSource, 1)
		s.Require().Error(err)
		s.Contains(err.Error(), "not supported")
	})
}

// --- GetAllGranteeTeamIDs ---

func (s *PermissionRepositorySuite) TestGetAllGranteeTeamIDs_Infra_Empty() {
	ctx := context.Background()
	ownerTeamID := s.createTeam("ALPHA", "Alpha Team")
	infraID := s.createInfra(ownerTeamID, "core")

	s.withRepo(ctx, func(repo repository.PermissionRepository) {
		got, err := repo.GetAllGranteeTeamIDs(ctx, meta.EntityTypeInfra, infraID)
		s.Require().NoError(err)
		s.Empty(got)
	})
}

func (s *PermissionRepositorySuite) TestGetAllGranteeTeamIDs_Infra_MultipleTenants() {
	ctx := context.Background()
	ownerTeamID := s.createTeam("ALPHA", "Alpha Team")
	granteeA := s.createTeam("BETA", "Beta Team")
	granteeB := s.createTeam("GAMMA", "Gamma Team")
	infraID := s.createInfra(ownerTeamID, "core")
	s.createInfraTenant(infraID, granteeA)
	s.createInfraTenant(infraID, granteeB)

	s.withRepo(ctx, func(repo repository.PermissionRepository) {
		got, err := repo.GetAllGranteeTeamIDs(ctx, meta.EntityTypeInfra, infraID)
		s.Require().NoError(err)
		s.ElementsMatch([]int64{granteeA, granteeB}, got)
	})
}

func (s *PermissionRepositorySuite) TestGetAllGranteeTeamIDs_UnsupportedEntityType() {
	ctx := context.Background()

	s.withRepo(ctx, func(repo repository.PermissionRepository) {
		_, err := repo.GetAllGranteeTeamIDs(ctx, meta.EntityTypeDataSource, 1)
		s.Require().Error(err)
		s.Contains(err.Error(), "not supported")
	})
}

func TestPermissionRepositorySuite(t *testing.T) {
	suite.Run(t, new(PermissionRepositorySuite))
}
