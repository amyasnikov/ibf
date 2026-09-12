//go:build integration

package repositories

import (
	"context"
	"errors"
	"testing"

	"github.com/amyasnikov/iacinator/internal/domain/meta"

	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/infra/db"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/tests/integration/helpers"
)

type UserRepositorySuite struct {
	helpers.DBSuite
}

func (s *UserRepositorySuite) SetupTest() {
	s.TruncateTables("sessions", "users")
}

func (s *UserRepositorySuite) TestCount() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.UserRepository) {
		_, err := repo.Create(ctx, newUser("alice", "alice@example.com"))
		s.Require().NoError(err)
		_, err = repo.Create(ctx, newUser("bob", "bob@example.com"))
		s.Require().NoError(err)

		count, err := repo.Count(ctx)
		s.Require().NoError(err)
		s.Equal(2, count)
	})
}

func (s *UserRepositorySuite) TestGetList() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.UserRepository) {
		_, err := repo.Create(ctx, newUser("alice", "alice@example.com"))
		s.Require().NoError(err)
		_, err = repo.Create(ctx, newUser("bob", "bob@example.com"))
		s.Require().NoError(err)

		list, err := repo.GetList(ctx, repository.WithPage(1), repository.WithPageSize(10))
		s.Require().NoError(err)
		s.Len(list.Items, 2)
		s.Equal(10, list.PageSize)
	})
}

func (s *UserRepositorySuite) TestGetListPaginated() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.UserRepository) {
		_, err := repo.Create(ctx, newUser("alice", "alice@example.com"))
		s.Require().NoError(err)
		_, err = repo.Create(ctx, newUser("bob", "bob@example.com"))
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

func (s *UserRepositorySuite) TestCreate() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.UserRepository) {
		created, err := repo.Create(ctx, newUser("alice", "alice@example.com"))
		s.Require().NoError(err)
		s.NotZero(created.Obj.ID)
		s.Equal("alice", created.Obj.Username)
		s.Equal("alice@example.com", created.Obj.Email)
		s.Equal(user.IdentitySourceLocal, created.Obj.IdentitySource)
		s.False(created.CreatedAt.IsZero())
		s.False(created.UpdatedAt.IsZero())
	})
}

func (s *UserRepositorySuite) TestCreateDuplicateUsername() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.UserRepository) {
		_, err := repo.Create(ctx, newUser("alice", "alice@example.com"))
		s.Require().NoError(err)

		_, err = repo.Create(ctx, newUser("alice", "alice2@example.com"))
		s.Require().Error(err)
		meta.AssertDuplicateFieldError(s.T(), err, "User", "Username")
	})
}

func (s *UserRepositorySuite) TestCreateDuplicateEmail() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.UserRepository) {
		_, err := repo.Create(ctx, newUser("alice", "alice@example.com"))
		s.Require().NoError(err)

		_, err = repo.Create(ctx, newUser("alice2", "alice@example.com"))
		s.Require().Error(err)
		meta.AssertDuplicateFieldError(s.T(), err, "User", "Email")
	})
}

func (s *UserRepositorySuite) TestGetByID() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.UserRepository) {
		created, err := repo.Create(ctx, newUser("alice", "alice@example.com"))
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal(created.Obj.ID, got.Obj.ID)
		s.Equal("alice", got.Obj.Username)
	})
}

func (s *UserRepositorySuite) TestGetByIDNotFound() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.UserRepository) {
		_, err := repo.GetByID(ctx, 999)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *UserRepositorySuite) TestGetByUsername() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.UserRepository) {
		_, err := repo.Create(ctx, newUser("alice", "alice@example.com"))
		s.Require().NoError(err)

		got, err := repo.GetByUsername(ctx, "alice")
		s.Require().NoError(err)
		s.Equal("alice", got.Obj.Username)
	})
}

func (s *UserRepositorySuite) TestGetByUsernameNotFound() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.UserRepository) {
		_, err := repo.GetByUsername(ctx, "nonexistent")
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *UserRepositorySuite) TestUpdate() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.UserRepository) {
		created, err := repo.Create(ctx, newUser("alice", "alice@example.com"))
		s.Require().NoError(err)

		updated := created.Obj
		updated.Email = "newalice@example.com"
		err = repo.Update(ctx, updated)
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, updated.ID)
		s.Require().NoError(err)
		s.Equal("newalice@example.com", got.Obj.Email)
	})
}

func (s *UserRepositorySuite) TestUpdateNotFound() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.UserRepository) {
		u := newUser("alice", "alice@example.com")
		u.ID = 999
		err := repo.Update(ctx, u)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *UserRepositorySuite) TestDelete() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.UserRepository) {
		created, err := repo.Create(ctx, newUser("alice", "alice@example.com"))
		s.Require().NoError(err)

		err = repo.Delete(ctx, created.Obj.ID)
		s.Require().NoError(err)

		_, err = repo.GetByID(ctx, created.Obj.ID)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *UserRepositorySuite) TestDeleteNotFound() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.UserRepository) {
		err := repo.Delete(ctx, 999)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *UserRepositorySuite) withRepo(ctx context.Context, fn func(repo repository.UserRepository)) {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	fn(uow.UserRepo())
}

func newUser(username, email string) user.User {
	u := user.User{
		Username:       username,
		Email:          email,
		IdentitySource: user.IdentitySourceLocal,
	}
	_ = u.SetPassword("password123")
	return u
}

func TestUserRepositorySuite(t *testing.T) {
	suite.Run(t, new(UserRepositorySuite))
}
