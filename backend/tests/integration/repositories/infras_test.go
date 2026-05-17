//go:build integration

package repositories

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	"github.com/amyasnikov/iacinator/internal/infra/db"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/tests/integration/helpers"
)

type InfraRepositorySuite struct {
	helpers.DBSuite
	teamID int64
}

func (s *InfraRepositorySuite) SetupTest() {
	s.TruncateTables("infras", "teams")
	s.teamID = s.createTeam("TST", "Test Team")
}

func (s *InfraRepositorySuite) TestCount() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraRepository) {
		_, err := repo.Create(ctx, s.teamID, newInfra("core", "Core infra", true))
		s.Require().NoError(err)
		_, err = repo.Create(ctx, s.teamID, newInfra("edge", "Edge infra", false))
		s.Require().NoError(err)

		count, err := repo.Count(ctx, repository.WithTeamID(s.teamID))
		s.Require().NoError(err)
		s.Equal(2, count)
	})
}

func (s *InfraRepositorySuite) TestGetList() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraRepository) {
		_, err := repo.Create(ctx, s.teamID, newInfra("core", "Core infra", true))
		s.Require().NoError(err)
		_, err = repo.Create(ctx, s.teamID, newInfra("edge", "Edge infra", false))
		s.Require().NoError(err)

		list, err := repo.GetList(
			ctx,
			repository.WithTeamID(s.teamID),
			repository.WithPage(1),
			repository.WithPageSize(10),
		)
		s.Require().NoError(err)
		s.Len(list.Items, 2)
	})
}

func (s *InfraRepositorySuite) TestGetByID() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraRepository) {
		created, err := repo.Create(ctx, s.teamID, newInfra("core", "Core infra", true))
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal(created.Obj.ID, got.Obj.ID)
		s.Equal("core", got.Obj.Name)
		s.Equal("Core infra", got.Obj.Description)
		s.Equal("/usr/bin/terraform", got.Obj.Executable)
		s.Equal(domaininfra.InfraTypeTerraform, got.Obj.Type)
		s.Equal(3, got.Obj.DedupLength)
		s.Equal(s.teamID, got.GetLink("Team").ID)
	})
}

func (s *InfraRepositorySuite) TestGetByIDNotFound() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraRepository) {
		_, err := repo.GetByID(ctx, 999)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *InfraRepositorySuite) TestCreateDuplicateNameInSameTeam() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraRepository) {
		_, err := repo.Create(ctx, s.teamID, newInfra("core", "Core infra", true))
		s.Require().NoError(err)

		_, err = repo.Create(ctx, s.teamID, newInfra("core", "Different", false))
		s.Require().Error(err)
		s.Contains(err.Error(), "Name")
	})
}

func (s *InfraRepositorySuite) TestCreateSameNameInDifferentTeamAllowed() {
	ctx := context.Background()
	otherTeamID := s.createTeam("OTH", "Other Team")
	s.withRepo(ctx, func(repo repository.InfraRepository) {
		_, err := repo.Create(ctx, s.teamID, newInfra("core", "Core infra", true))
		s.Require().NoError(err)
		_, err = repo.Create(ctx, otherTeamID, newInfra("core", "Other core infra", false))
		s.Require().NoError(err)
	})
}

func (s *InfraRepositorySuite) TestUpdate() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraRepository) {
		created, err := repo.Create(ctx, s.teamID, newInfra("core", "Core infra", true))
		s.Require().NoError(err)

		updated := created.Obj
		updated.Description = "Updated description"
		updated.Executable = "/opt/bin/terraform"
		updated.DedupIsSuffix = false
		updated.DedupLength = 4
		err = repo.Update(ctx, s.teamID, updated)
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, updated.ID)
		s.Require().NoError(err)
		s.Equal("Updated description", got.Obj.Description)
		s.Equal("/opt/bin/terraform", got.Obj.Executable)
		s.False(got.Obj.DedupIsSuffix)
		s.Equal(4, got.Obj.DedupLength)
	})
}

func (s *InfraRepositorySuite) TestUpdateNotFound() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraRepository) {
		i := newInfra("core", "Core infra", true)
		i.ID = 999
		err := repo.Update(ctx, s.teamID, i)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *InfraRepositorySuite) TestDelete() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraRepository) {
		created, err := repo.Create(ctx, s.teamID, newInfra("core", "Core infra", true))
		s.Require().NoError(err)

		err = repo.Delete(ctx, created.Obj.ID)
		s.Require().NoError(err)

		_, err = repo.GetByID(ctx, created.Obj.ID)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *InfraRepositorySuite) TestDeleteNotFound() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraRepository) {
		err := repo.Delete(ctx, 999)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *InfraRepositorySuite) withRepo(ctx context.Context, fn func(repo repository.InfraRepository)) {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	fn(uow.InfraRepo())
}

func (s *InfraRepositorySuite) createTeam(shortName, fullName string) int64 {
	row := s.Pool.QueryRow(
		s.Ctx,
		"INSERT INTO teams (short_name, full_name) VALUES ($1, $2) RETURNING id",
		shortName,
		fullName,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func newInfra(name, description string, dedupIsSuffix bool) domaininfra.Infra {
	return domaininfra.Infra{
		Name:          name,
		Description:   description,
		Executable:    "/usr/bin/terraform",
		Type:          domaininfra.InfraTypeTerraform,
		DedupIsSuffix: dedupIsSuffix,
		DedupLength:   3,
	}
}

func TestInfraRepositorySuite(t *testing.T) {
	suite.Run(t, new(InfraRepositorySuite))
}
