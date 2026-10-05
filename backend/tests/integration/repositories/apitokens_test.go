//go:build integration

package repositories

import (
	"context"
	"time"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/infra/db"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
)

func (s *SessionRepositorySuite) TestApiTokenCollisionKeepsTransactionUsable() {
	ctx := context.Background()
	userID := s.createUser(ctx, "alice", "alice@example.com")
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()
	uow := db.NewPgUoW(conn)
	repo := uow.ApiTokenRepo()
	generated := user.GenerateToken()
	token := user.ApiToken{
		ID: generated.ID, Name: "original", User: meta.Link{ID: userID},
		TokenHash: generated.Hash(), CreatedAt: time.Now().UTC(),
	}
	s.Require().NoError(repo.Create(ctx, token))
	s.Require().NoError(uow.Begin(ctx))
	defer uow.Rollback(ctx)
	token.Name = "collision"
	s.ErrorIs(repo.Create(ctx, token), repository.ErrApiTokenIDCollision)
	token.ID = user.GenerateToken().ID
	s.Require().NoError(repo.Create(ctx, token))
	s.Require().NoError(uow.Commit(ctx))
	stored, err := repo.GetByID(ctx, generated.ID)
	s.Require().NoError(err)
	s.Equal("original", stored.Name)
	s.Equal("alice", stored.User.Name)
	s.True(stored.SecretMatches(generated))
	_, err = repo.GetByID(ctx, token.ID)
	s.Require().NoError(err)
	token.ID = user.GenerateToken().ID
	token.User.ID = -1
	err = repo.Create(ctx, token)
	s.Require().Error(err)
	s.NotErrorIs(err, repository.ErrApiTokenIDCollision)
	s.Require().NoError(uow.UserRepo().Delete(ctx, userID))
	_, err = repo.GetByID(ctx, generated.ID)
	s.ErrorIs(err, repository.ErrNotFound)
}
