//go:build integration

package repositories

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/domain/team"
	"github.com/amyasnikov/ibf/internal/domain/user"
	"github.com/amyasnikov/ibf/internal/infra/db"
	"github.com/amyasnikov/ibf/internal/ports/repository"
	"github.com/amyasnikov/ibf/tests/integration/helpers"
)

type TeamRepositorySuite struct {
	helpers.DBSuite
}

func (s *TeamRepositorySuite) SetupTest() {
	s.TruncateTables(
		"dynamic_relations",
		"blocks",
		"block_templates",
		"data_files",
		"data_sources",
		"infras",
		"teams",
	)
}

func (s *TeamRepositorySuite) TestCount() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.TeamRepository) {
		_, err := repo.Create(ctx, newTeam("ALPHA", "Alpha Team"))
		s.Require().NoError(err)
		_, err = repo.Create(ctx, newTeam("BETA", "Beta Team"))
		s.Require().NoError(err)

		count, err := repo.Count(ctx)
		s.Require().NoError(err)
		s.Equal(2, count)
	})
}

func (s *TeamRepositorySuite) TestGetList() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.TeamRepository) {
		_, err := repo.Create(ctx, newTeam("ALPHA", "Alpha Team"))
		s.Require().NoError(err)
		_, err = repo.Create(ctx, newTeam("BETA", "Beta Team"))
		s.Require().NoError(err)

		list, err := repo.GetList(ctx, repository.WithPage(1), repository.WithPageSize(10))
		s.Require().NoError(err)
		s.Len(list.Items, 2)
		s.Equal(10, list.PageSize)
	})
}

func (s *TeamRepositorySuite) TestGetListPaginated() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.TeamRepository) {
		_, err := repo.Create(ctx, newTeam("ALPHA", "Alpha Team"))
		s.Require().NoError(err)
		_, err = repo.Create(ctx, newTeam("BETA", "Beta Team"))
		s.Require().NoError(err)

		list, err := repo.GetList(ctx, repository.WithPage(1), repository.WithPageSize(1))
		s.Require().NoError(err)
		s.Len(list.Items, 1)
		s.Equal(1, list.Page)
		s.Equal(1, list.PageSize)

		list, err = repo.GetList(ctx, repository.WithPage(2), repository.WithPageSize(1))
		s.Require().NoError(err)
		s.Len(list.Items, 1)
		s.Equal(2, list.Page)
		s.Equal(1, list.PageSize)

		list, err = repo.GetList(ctx, repository.WithPage(3), repository.WithPageSize(1))
		s.Require().NoError(err)
		s.Len(list.Items, 0)
		s.Equal(3, list.Page)
		s.Equal(1, list.PageSize)
	})
}

func (s *TeamRepositorySuite) TestCreate() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.TeamRepository) {
		created, err := repo.Create(ctx, newTeam("PLAT", "Platform Engineering"))
		s.Require().NoError(err)
		s.NotZero(created.Obj.ID)
		s.Equal("PLAT", created.Obj.ShortName)
		s.Equal("Platform Engineering", created.Obj.FullName)
		s.False(created.CreatedAt.IsZero())
		s.False(created.UpdatedAt.IsZero())
	})
}

func (s *TeamRepositorySuite) TestBulkCreateExternalIdentity() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.TeamRepository) {
		teams := []team.Team{
			{ShortName: "LOCAL1", FullName: "Local One", IdentitySource: "local", AllowCreateInfra: true},
			{ShortName: "LOCAL2", FullName: "Local Two", IdentitySource: "local"},
			{ShortName: "LDAP", FullName: "LDAP Team", IdentitySource: "ldap", ExternalID: "group-id"},
		}
		s.Require().NoError(repo.BulkCreate(ctx, teams))
		s.NotEqual(teams[0].ID, teams[1].ID)
		for _, want := range teams {
			got, err := repo.GetByID(ctx, want.ID)
			s.Require().NoError(err)
			s.Equal(want.ExternalID, got.Obj.ExternalID)
			s.Equal(want.AllowCreateInfra, got.Obj.AllowCreateInfra)
		}
		existingID := teams[2].ID
		teams[2].ID = 0
		teams[2].AllowCreateInfra = true
		s.Require().NoError(repo.BulkCreate(ctx, teams[2:]))
		s.Equal(existingID, teams[2].ID)
		existing, err := repo.GetByID(ctx, existingID)
		s.Require().NoError(err)
		s.False(existing.Obj.AllowCreateInfra)
	})
}

func (s *TeamRepositorySuite) TestBulkCreateSkipsShortNameConflicts() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.TeamRepository) {
		local, err := repo.Create(ctx, newTeam("LOCAL", "Local Team"))
		s.Require().NoError(err)
		teams := []team.Team{
			{ID: 99, ShortName: "LOCAL", FullName: "LDAP Local", IdentitySource: "ldap", ExternalID: "local"},
			{ShortName: "LDAP", FullName: "First", IdentitySource: "ldap", ExternalID: "first"},
			{ShortName: "LDAP", FullName: "Second", IdentitySource: "ldap", ExternalID: "second"},
			{ShortName: "LOCAL", FullName: "First Renamed", IdentitySource: "ldap", ExternalID: "first"},
			{ShortName: "LAST", FullName: "Last", IdentitySource: "ldap", ExternalID: "last"},
		}
		s.Require().NoError(repo.BulkCreate(ctx, teams))
		s.Zero(teams[0].ID)
		s.NotZero(teams[1].ID)
		s.NotEqual(local.Obj.ID, teams[1].ID)
		s.Zero(teams[2].ID)
		s.Equal(teams[1].ID, teams[3].ID)
		s.NotZero(teams[4].ID)
		count, err := repo.Count(ctx)
		s.Require().NoError(err)
		s.Equal(3, count)
	})
}

func (s *TeamRepositorySuite) TestBulkCreateBatches() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.TeamRepository) {
		s.Require().NoError(repo.BulkCreate(ctx, nil))
		teams := make([]team.Team, 503)
		for i := range teams {
			name := fmt.Sprintf("TEAM%d", i)
			teams[i] = team.Team{ShortName: name, FullName: name, IdentitySource: "ldap", ExternalID: name}
		}
		teams[500] = teams[0]
		teams[501].ShortName = teams[1].ShortName
		s.Require().NoError(repo.BulkCreate(ctx, teams))
		for i, tm := range teams {
			if i == 501 {
				s.Zero(tm.ID)
			} else {
				s.NotZero(tm.ID)
			}
		}
		s.Equal(teams[0].ID, teams[500].ID)
		count, err := repo.Count(ctx)
		s.Require().NoError(err)
		s.Equal(501, count)
	})
}

func (s *TeamRepositorySuite) TestCreateDuplicateShortName() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.TeamRepository) {
		_, err := repo.Create(ctx, newTeam("ALPHA", "Alpha Team"))
		s.Require().NoError(err)

		_, err = repo.Create(ctx, newTeam("ALPHA", "Different Name"))
		s.Require().Error(err)
		meta.AssertDuplicateFieldError(s.T(), err, "Team", "ShortName")
	})
}

func (s *TeamRepositorySuite) TestGetByID() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.TeamRepository) {
		created, err := repo.Create(ctx, newTeam("ALPHA", "Alpha Team"))
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal(created.Obj.ID, got.Obj.ID)
		s.Equal("ALPHA", got.Obj.ShortName)
	})
}

func (s *TeamRepositorySuite) TestGetByIDNotFound() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.TeamRepository) {
		_, err := repo.GetByID(ctx, 999)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *TeamRepositorySuite) TestUpdate() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.TeamRepository) {
		created, err := repo.Create(ctx, newTeam("ALPHA", "Alpha Team"))
		s.Require().NoError(err)

		updated := created.Obj
		updated.FullName = "Updated Alpha Team"
		err = repo.Update(ctx, updated)
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, updated.ID)
		s.Require().NoError(err)
		s.Equal("Updated Alpha Team", got.Obj.FullName)
	})
}

func (s *TeamRepositorySuite) TestUpdateNotFound() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.TeamRepository) {
		t := newTeam("ALPHA", "Alpha Team")
		t.ID = 999
		err := repo.Update(ctx, t)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *TeamRepositorySuite) TestDelete() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.TeamRepository) {
		created, err := repo.Create(ctx, newTeam("ALPHA", "Alpha Team"))
		s.Require().NoError(err)

		err = repo.Delete(ctx, created.Obj.ID)
		s.Require().NoError(err)

		_, err = repo.GetByID(ctx, created.Obj.ID)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *TeamRepositorySuite) TestDeleteNotFound() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.TeamRepository) {
		err := repo.Delete(ctx, 999)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *TeamRepositorySuite) TestDeleteBlockedWhenCascadeHitsReferencedDataSource() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.TeamRepository) {
		created, err := repo.Create(ctx, newTeam("ALPHA", "Alpha Team"))
		s.Require().NoError(err)
		other, err := repo.Create(ctx, newTeam("BETA", "Beta Team"))
		s.Require().NoError(err)
		dataSourceID := s.insertDataSource(ctx, created.Obj.ID, "modules")
		infraID := s.insertInfra(ctx, other.Obj.ID)
		s.insertBlockTemplate(ctx, infraID, dataSourceID)

		err = repo.Delete(ctx, created.Obj.ID)
		s.requireDeletionBlocked(err)
	})
}

func (s *TeamRepositorySuite) TestGetDeletePreviewShowsBlockersAndCascades() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.TeamRepository) {
		created, err := repo.Create(ctx, newTeam("ALPHA", "Alpha Team"))
		s.Require().NoError(err)
		other, err := repo.Create(ctx, newTeam("BETA", "Beta Team"))
		s.Require().NoError(err)

		ownedInfraID := s.insertInfra(ctx, created.Obj.ID)
		dataSourceID := s.insertDataSource(ctx, created.Obj.ID, "modules")
		dataFileID := s.insertDataFile(ctx, dataSourceID)
		externalInfraID := s.insertInfra(ctx, other.Obj.ID)
		blockTemplateID := s.insertBlockTemplate(ctx, externalInfraID, dataSourceID)

		preview, err := repo.GetDeletePreview(ctx, created.Obj.ID)
		s.Require().NoError(err)

		s.Equal(2, preview.PreventingDeletion.Total)
		blockTemplates, ok := previewEntity(preview.PreventingDeletion, meta.EntityTypeBlockTemplate)
		s.Require().True(ok)
		s.Equal([]int64{blockTemplateID}, previewLinkIDs(blockTemplates))

		infras, ok := previewEntity(preview.PreventingDeletion, meta.EntityTypeInfra)
		s.Require().True(ok)
		s.Equal([]int64{ownedInfraID}, previewLinkIDs(infras))
		s.Equal(2, preview.CascadeDeleted.Total)
		dataSources, ok := previewEntity(preview.CascadeDeleted, meta.EntityTypeDataSource)
		s.Require().True(ok)
		s.Equal([]int64{dataSourceID}, previewLinkIDs(dataSources))
		dataFiles, ok := previewEntity(preview.CascadeDeleted, meta.EntityTypeDataFile)
		s.Require().True(ok)
		s.Equal([]int64{dataFileID}, previewLinkIDs(dataFiles))
	})
}

func (s *TeamRepositorySuite) withRepo(ctx context.Context, fn func(repo repository.TeamRepository)) {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	fn(uow.TeamRepo())
}

func (s *TeamRepositorySuite) insertDataSource(ctx context.Context, teamID int64, name string) int64 {
	row := s.Pool.QueryRow(
		ctx,
		`INSERT INTO data_sources (team_id, name, type, type_values)
		 VALUES ($1, $2, $3, '{}'::jsonb)
		 RETURNING id`,
		teamID,
		name,
		"local",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *TeamRepositorySuite) insertDataFile(ctx context.Context, dataSourceID int64) int64 {
	row := s.Pool.QueryRow(
		ctx,
		`INSERT INTO data_files (data_source_id, path, data, checksum)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id`,
		dataSourceID,
		"main.tf",
		[]byte("data"),
		"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *TeamRepositorySuite) insertInfra(ctx context.Context, teamID int64) int64 {
	row := s.Pool.QueryRow(
		ctx,
		"INSERT INTO infras (team_id, name) VALUES ($1, $2) RETURNING id",
		teamID,
		"core",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *TeamRepositorySuite) insertBlockTemplate(
	ctx context.Context,
	infraID int64,
	dataSourceID int64,
) int64 {
	row := s.Pool.QueryRow(
		ctx,
		`INSERT INTO block_templates (
			infra_id,
			name,
			validator_type,
			iac_data_source_id,
			iac_path
		)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id`,
		infraID,
		"network",
		"",
		dataSourceID,
		"modules/network",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *TeamRepositorySuite) requireDeletionBlocked(err error) {
	var expected interface {
		ErrorKind() meta.ErrorKind
	}
	s.Require().ErrorAs(err, &expected)
	s.Equal(meta.ErrorKindDeletionBlocked, expected.ErrorKind())
}

func newTeam(shortName, fullName string) team.Team {
	return team.Team{
		ShortName:      shortName,
		FullName:       fullName,
		IdentitySource: user.IdentitySourceLocal,
	}
}

func TestTeamRepositorySuite(t *testing.T) {
	suite.Run(t, new(TeamRepositorySuite))
}
