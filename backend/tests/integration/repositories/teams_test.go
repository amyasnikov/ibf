//go:build integration

package repositories

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/iacinator/internal/domain/team"
	"github.com/amyasnikov/iacinator/internal/infra/db"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/tests/integration/helpers"
)

type TeamRepositorySuite struct {
	helpers.DBSuite
}

func (s *TeamRepositorySuite) SetupTest() {
	s.TruncateTables("teams")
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

func (s *TeamRepositorySuite) TestCreateDuplicateShortName() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.TeamRepository) {
		_, err := repo.Create(ctx, newTeam("ALPHA", "Alpha Team"))
		s.Require().NoError(err)

		_, err = repo.Create(ctx, newTeam("ALPHA", "Different Name"))
		s.Require().Error(err)
		s.Contains(err.Error(), "ShortName")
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

func (s *TeamRepositorySuite) withRepo(ctx context.Context, fn func(repo repository.TeamRepository)) {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	fn(uow.TeamRepo())
}

func newTeam(shortName, fullName string) team.Team {
	return team.Team{
		ShortName: shortName,
		FullName:  fullName,
	}
}

func TestTeamRepositorySuite(t *testing.T) {
	suite.Run(t, new(TeamRepositorySuite))
}
