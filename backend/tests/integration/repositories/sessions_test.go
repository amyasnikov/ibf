//go:build integration

package repositories

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/infra/db"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/tests/integration/helpers"
)

type SessionRepositorySuite struct {
	helpers.DBSuite
}

func (s *SessionRepositorySuite) SetupTest() {
	s.TruncateTables("sessions", "users")
}

func (s *SessionRepositorySuite) TestCreateAndGetByID() {
	ctx := context.Background()
	userID := s.createUser(ctx, "alice", "alice@example.com")

	s.withRepo(ctx, func(userRepo repository.UserRepository, sessionRepo repository.SessionRepository) {
		session, err := user.NewSession(userID, user.DefaultSessionTTL)
		s.Require().NoError(err)

		err = sessionRepo.Create(ctx, session)
		s.Require().NoError(err)

		got, err := sessionRepo.GetByID(ctx, session.ID)
		s.Require().NoError(err)
		s.Equal(session.ID, got.ID)
		s.Equal(userID, got.UserID)
		s.False(got.ExpiresAt.IsZero())
		s.False(got.CreatedAt.IsZero())
	})
}

func (s *SessionRepositorySuite) TestGetByIDNotFound() {
	ctx := context.Background()
	s.withRepo(ctx, func(_ repository.UserRepository, sessionRepo repository.SessionRepository) {
		_, err := sessionRepo.GetByID(ctx, "nonexistent-session-id")
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *SessionRepositorySuite) TestDelete() {
	ctx := context.Background()
	userID := s.createUser(ctx, "alice", "alice@example.com")

	s.withRepo(ctx, func(_ repository.UserRepository, sessionRepo repository.SessionRepository) {
		session, err := user.NewSession(userID, user.DefaultSessionTTL)
		s.Require().NoError(err)
		s.Require().NoError(sessionRepo.Create(ctx, session))

		err = sessionRepo.Delete(ctx, session.ID)
		s.Require().NoError(err)

		_, err = sessionRepo.GetByID(ctx, session.ID)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *SessionRepositorySuite) TestDeleteNotFound() {
	ctx := context.Background()
	s.withRepo(ctx, func(_ repository.UserRepository, sessionRepo repository.SessionRepository) {
		err := sessionRepo.Delete(ctx, "nonexistent")
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *SessionRepositorySuite) TestDeleteByUserID() {
	ctx := context.Background()
	userID := s.createUser(ctx, "alice", "alice@example.com")

	s.withRepo(ctx, func(_ repository.UserRepository, sessionRepo repository.SessionRepository) {
		s1, err := user.NewSession(userID, user.DefaultSessionTTL)
		s.Require().NoError(err)
		s.Require().NoError(sessionRepo.Create(ctx, s1))

		s2, err := user.NewSession(userID, user.DefaultSessionTTL)
		s.Require().NoError(err)
		s.Require().NoError(sessionRepo.Create(ctx, s2))

		err = sessionRepo.DeleteByUserID(ctx, userID)
		s.Require().NoError(err)

		_, err = sessionRepo.GetByID(ctx, s1.ID)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
		_, err = sessionRepo.GetByID(ctx, s2.ID)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *SessionRepositorySuite) TestDeleteByUserIDNoSessions() {
	ctx := context.Background()
	s.withRepo(ctx, func(_ repository.UserRepository, sessionRepo repository.SessionRepository) {
		err := sessionRepo.DeleteByUserID(ctx, 999)
		s.Require().NoError(err)
	})
}

func (s *SessionRepositorySuite) TestDeleteExpired() {
	ctx := context.Background()
	userID := s.createUser(ctx, "alice", "alice@example.com")

	s.withRepo(ctx, func(_ repository.UserRepository, sessionRepo repository.SessionRepository) {
		// Create an expired session
		expired := user.Session{
			ID:        "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			UserID:    userID,
			ExpiresAt: time.Now().UTC().Add(-1 * time.Hour),
			CreatedAt: time.Now().UTC().Add(-2 * time.Hour),
		}
		s.Require().NoError(sessionRepo.Create(ctx, expired))

		// Create a valid session
		valid, err := user.NewSession(userID, user.DefaultSessionTTL)
		s.Require().NoError(err)
		s.Require().NoError(sessionRepo.Create(ctx, valid))

		count, err := sessionRepo.DeleteExpired(ctx)
		s.Require().NoError(err)
		s.Equal(int64(1), count)

		// Valid session still exists
		_, err = sessionRepo.GetByID(ctx, valid.ID)
		s.Require().NoError(err)

		// Expired session is gone
		_, err = sessionRepo.GetByID(ctx, expired.ID)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *SessionRepositorySuite) TestCascadeDeleteOnUserDelete() {
	ctx := context.Background()
	userID := s.createUser(ctx, "alice", "alice@example.com")

	s.withRepo(ctx, func(userRepo repository.UserRepository, sessionRepo repository.SessionRepository) {
		session, err := user.NewSession(userID, user.DefaultSessionTTL)
		s.Require().NoError(err)
		s.Require().NoError(sessionRepo.Create(ctx, session))

		err = userRepo.Delete(ctx, userID)
		s.Require().NoError(err)

		_, err = sessionRepo.GetByID(ctx, session.ID)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *SessionRepositorySuite) createUser(ctx context.Context, username, email string) int64 {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	u := newUser(username, email)
	created, err := uow.UserRepo().Create(ctx, u)
	s.Require().NoError(err)
	return created.Obj.ID
}

func (s *SessionRepositorySuite) withRepo(
	ctx context.Context,
	fn func(userRepo repository.UserRepository, sessionRepo repository.SessionRepository),
) {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	fn(uow.UserRepo(), uow.SessionRepo())
}

func TestSessionRepositorySuite(t *testing.T) {
	suite.Run(t, new(SessionRepositorySuite))
}
