//go:build integration

package repositories

import (
	"context"
	"errors"
	"fmt"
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
	s.TruncateTables(
		"infra_data_sources",
		"providers",
		"provider_types",
		"infra_scopes",
		"data_files",
		"data_sources",
		"infras",
		"team_users",
		"teams",
		"users",
	)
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

func (s *PermissionRepositorySuite) createInfraScope(infraID, grantedToTeamID int64) int64 {
	name := fmt.Sprintf("scope-%d", grantedToTeamID)
	deduplicator := fmt.Sprintf("%03d", grantedToTeamID)

	row := s.Pool.QueryRow(s.Ctx,
		`INSERT INTO infra_scopes (infra_id, name, deduplicator, granted_to)
		 VALUES ($1, $2, $3, $4) RETURNING id`,
		infraID, name, deduplicator, grantedToTeamID,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *PermissionRepositorySuite) createDataFile(dataSourceID int64, path string) int64 {
	row := s.Pool.QueryRow(s.Ctx,
		`INSERT INTO data_files (data_source_id, path, data, checksum)
		 VALUES ($1, $2, $3, $4) RETURNING id`,
		dataSourceID, path, []byte("content"), "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *PermissionRepositorySuite) createProviderType(infraID int64, name string) int64 {
	row := s.Pool.QueryRow(s.Ctx,
		`INSERT INTO provider_types (infra_id, name, link, version, schema)
		 VALUES ($1, $2, $3, $4, '{}') RETURNING id`,
		infraID, name, "hashicorp/"+name, "1.0.0",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *PermissionRepositorySuite) createProvider(infraID, providerTypeID int64, name string) int64 {
	row := s.Pool.QueryRow(s.Ctx,
		`INSERT INTO providers (infra_id, provider_type_id, name, values)
		 VALUES ($1, $2, $3, '{}') RETURNING id`,
		infraID, providerTypeID, name,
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
		s.Require().True(errors.Is(err, repository.ErrNotFound))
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
		s.Require().True(errors.Is(err, repository.ErrNotFound))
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
		s.Require().True(errors.Is(err, repository.ErrNotFound))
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

// --- GetConsumerTeamID: unsupported for current entities ---

func (s *PermissionRepositorySuite) TestGetConsumerTeamID_UnsupportedForDataSource() {
	ctx := context.Background()

	s.withRepo(ctx, func(repo repository.PermissionRepository) {
		_, err := repo.GetConsumerTeamID(ctx, meta.EntityTypeDataSource, 1)
		s.Require().Error(err)
		s.Contains(err.Error(), "not supported")
	})
}

// --- GetAllConsumerTeamIDs ---

func (s *PermissionRepositorySuite) TestGetAllConsumerTeamIDs_Infra_Empty() {
	ctx := context.Background()
	ownerTeamID := s.createTeam("ALPHA", "Alpha Team")
	infraID := s.createInfra(ownerTeamID, "core")

	s.withRepo(ctx, func(repo repository.PermissionRepository) {
		got, err := repo.GetAllConsumerTeamIDs(ctx, meta.EntityTypeInfra, infraID)
		s.Require().NoError(err)
		s.Empty(got)
	})
}

func (s *PermissionRepositorySuite) TestGetAllConsumerTeamIDs_Infra_MultipleScopes() {
	ctx := context.Background()
	ownerTeamID := s.createTeam("ALPHA", "Alpha Team")
	consumerA := s.createTeam("BETA", "Beta Team")
	consumerB := s.createTeam("GAMMA", "Gamma Team")
	infraID := s.createInfra(ownerTeamID, "core")
	s.createInfraScope(infraID, consumerA)
	s.createInfraScope(infraID, consumerB)

	s.withRepo(ctx, func(repo repository.PermissionRepository) {
		got, err := repo.GetAllConsumerTeamIDs(ctx, meta.EntityTypeInfra, infraID)
		s.Require().NoError(err)
		s.ElementsMatch([]int64{consumerA, consumerB}, got)
	})
}

func (s *PermissionRepositorySuite) TestGetAllConsumerTeamIDs_ProviderType_MultipleScopes() {
	ctx := context.Background()
	ownerTeamID := s.createTeam("ALPHA", "Alpha Team")
	consumerA := s.createTeam("BETA", "Beta Team")
	consumerB := s.createTeam("GAMMA", "Gamma Team")
	infraID := s.createInfra(ownerTeamID, "core")
	s.createInfraScope(infraID, consumerA)
	s.createInfraScope(infraID, consumerB)
	providerTypeID := s.createProviderType(infraID, "aws")

	s.withRepo(ctx, func(repo repository.PermissionRepository) {
		got, err := repo.GetAllConsumerTeamIDs(ctx, meta.EntityTypeProviderType, providerTypeID)
		s.Require().NoError(err)
		s.ElementsMatch([]int64{consumerA, consumerB}, got)
	})
}

func (s *PermissionRepositorySuite) TestGetAllConsumerTeamIDs_Provider_MultipleScopes() {
	ctx := context.Background()
	ownerTeamID := s.createTeam("ALPHA", "Alpha Team")
	consumerA := s.createTeam("BETA", "Beta Team")
	consumerB := s.createTeam("GAMMA", "Gamma Team")
	infraID := s.createInfra(ownerTeamID, "core")
	s.createInfraScope(infraID, consumerA)
	s.createInfraScope(infraID, consumerB)
	providerTypeID := s.createProviderType(infraID, "aws")
	providerID := s.createProvider(infraID, providerTypeID, "aws-main")

	s.withRepo(ctx, func(repo repository.PermissionRepository) {
		got, err := repo.GetAllConsumerTeamIDs(ctx, meta.EntityTypeProvider, providerID)
		s.Require().NoError(err)
		s.ElementsMatch([]int64{consumerA, consumerB}, got)
	})
}

func (s *PermissionRepositorySuite) linkInfraDataSource(infraID, dataSourceID int64, refCount int) {
	_, err := s.Pool.Exec(s.Ctx,
		`INSERT INTO infra_data_sources (infra_id, data_source_id, ref_count)
		 VALUES ($1, $2, $3)`,
		infraID, dataSourceID, refCount,
	)
	s.Require().NoError(err)
}

func (s *PermissionRepositorySuite) TestGetAllConsumerTeamIDs_DataSource_LinkedInfra() {
	ctx := context.Background()
	ownerTeamID := s.createTeam("ALPHA", "Alpha Team")
	consumerA := s.createTeam("BETA", "Beta Team")
	consumerB := s.createTeam("GAMMA", "Gamma Team")
	infraID := s.createInfra(ownerTeamID, "core")
	dsID := s.createDataSource(ownerTeamID, "modules")
	s.createInfraScope(infraID, consumerA)
	s.createInfraScope(infraID, consumerB)
	s.linkInfraDataSource(infraID, dsID, 1)

	s.withRepo(ctx, func(repo repository.PermissionRepository) {
		got, err := repo.GetAllConsumerTeamIDs(ctx, meta.EntityTypeDataSource, dsID)
		s.Require().NoError(err)
		s.ElementsMatch([]int64{consumerA, consumerB}, got)
	})
}

func (s *PermissionRepositorySuite) TestGetAllConsumerTeamIDs_DataFile_LinkedInfra() {
	ctx := context.Background()
	ownerTeamID := s.createTeam("ALPHA", "Alpha Team")
	consumerTeamID := s.createTeam("BETA", "Beta Team")
	infraID := s.createInfra(ownerTeamID, "core")
	dsID := s.createDataSource(ownerTeamID, "modules")
	fileID := s.createDataFile(dsID, "main.tf")
	s.createInfraScope(infraID, consumerTeamID)
	s.linkInfraDataSource(infraID, dsID, 1)

	s.withRepo(ctx, func(repo repository.PermissionRepository) {
		got, err := repo.GetAllConsumerTeamIDs(ctx, meta.EntityTypeDataFile, fileID)
		s.Require().NoError(err)
		s.ElementsMatch([]int64{consumerTeamID}, got)
	})
}

func (s *PermissionRepositorySuite) TestGetAllConsumerTeamIDs_DataSource_NotLinked() {
	ctx := context.Background()
	ownerTeamID := s.createTeam("ALPHA", "Alpha Team")
	consumerTeamID := s.createTeam("BETA", "Beta Team")
	infraID := s.createInfra(ownerTeamID, "core")
	dsID := s.createDataSource(ownerTeamID, "modules")
	s.createInfraScope(infraID, consumerTeamID)

	s.withRepo(ctx, func(repo repository.PermissionRepository) {
		got, err := repo.GetAllConsumerTeamIDs(ctx, meta.EntityTypeDataSource, dsID)
		s.Require().NoError(err)
		s.Empty(got)
	})
}

func (s *PermissionRepositorySuite) TestGetAllConsumerTeamIDs_UnsupportedEntityType() {
	ctx := context.Background()

	s.withRepo(ctx, func(repo repository.PermissionRepository) {
		_, err := repo.GetAllConsumerTeamIDs(ctx, meta.EntityTypeTeam, 1)
		s.Require().Error(err)
		s.Contains(err.Error(), "not supported")
	})
}

func TestPermissionRepositorySuite(t *testing.T) {
	suite.Run(t, new(PermissionRepositorySuite))
}
