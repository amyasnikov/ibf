//go:build integration

package entrypoints_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/entrypoints"
	"github.com/amyasnikov/infrabuf/internal/infra/db"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/tests/integration/helpers"
)

type AddSuperuserSuite struct {
	helpers.DBSuite
}

func (s *AddSuperuserSuite) SetupTest() {
	s.TruncateTables("users")
}

func (s *AddSuperuserSuite) TestRunCreatesSuperuser() {
	cfg := entrypoints.AddSuperuserConfig{
		DBString:    s.DBURL,
		GetUsername: func() string { return "admin" },
		GetEmail:    func() string { return "admin@test.com" },
		GetPassword: func() string { return "securepassword123" },
	}
	err := cfg.Run(s.Ctx)
	s.Require().NoError(err)

	s.withUserRepo(func(repo repository.UserRepository) {
		got, err := repo.GetByUsername(s.Ctx, "admin")
		s.Require().NoError(err)
		s.Equal("admin", got.Obj.Username)
		s.Equal("admin@test.com", got.Obj.Email)
		s.True(got.Obj.IsSuperuser)
		s.True(got.Obj.CheckPassword("securepassword123"))
	})
}

func (s *AddSuperuserSuite) TestRunDuplicateUsernameReturnsError() {
	cfg := entrypoints.AddSuperuserConfig{
		DBString:    s.DBURL,
		GetUsername: func() string { return "admin" },
		GetEmail:    func() string { return "admin@test.com" },
		GetPassword: func() string { return "securepassword123" },
	}
	err := cfg.Run(s.Ctx)
	s.Require().NoError(err)

	cfgDup := entrypoints.AddSuperuserConfig{
		DBString:    s.DBURL,
		GetUsername: func() string { return "admin" },
		GetEmail:    func() string { return "other@test.com" },
		GetPassword: func() string { return "securepassword123" },
	}
	err = cfgDup.Run(s.Ctx)
	s.Require().Error(err)

	var dupErr meta.DuplicateFieldError
	s.Require().True(errors.As(err, &dupErr))
	s.Equal("User", dupErr.Entity)
	s.Equal("admin", dupErr.Fields["Username"])
}

func (s *AddSuperuserSuite) withUserRepo(fn func(repo repository.UserRepository)) {
	conn, err := s.Pool.Acquire(s.Ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	fn(uow.UserRepo())
}

func TestAddSuperuserSuite(t *testing.T) {
	suite.Run(t, new(AddSuperuserSuite))
}
