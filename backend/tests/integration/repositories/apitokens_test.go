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
		Grants:    user.TokenGrants{Workflows: true, Apply: true},
		TokenHash: generated.Hash(), CreatedAt: time.Now().UTC(),
	}
	s.Require().NoError(repo.Create(ctx, token))
	s.Require().NoError(uow.Begin(ctx))
	defer uow.Rollback(ctx)
	token.Name = "collision"
	token.Grants = user.TokenGrants{Write: true}
	s.ErrorIs(repo.Create(ctx, token), repository.ErrIDCollision)
	token.ID = user.GenerateToken().ID
	s.Require().NoError(repo.Create(ctx, token))
	s.Require().NoError(uow.Commit(ctx))
	stored, err := repo.GetByID(ctx, generated.ID)
	s.Require().NoError(err)
	s.Equal("original", stored.Name)
	s.Equal(user.TokenGrants{Workflows: true, Apply: true}, stored.Grants)
	s.Equal("alice", stored.User.Name)
	s.True(stored.SecretMatches(generated))
	stored, err = repo.GetByID(ctx, token.ID)
	s.Require().NoError(err)
	s.Equal(user.TokenGrants{Write: true}, stored.Grants)
	listed, err := repo.GetList(ctx, repository.WithEqFilter("user_id", userID))
	s.Require().NoError(err)
	s.Require().Len(listed.Items, 2)
	for _, item := range listed.Items {
		s.Equal(item.ID != generated.ID, item.Grants.Write)
		s.Equal(item.ID == generated.ID, item.Grants.Apply)
	}
	token.ID = user.GenerateToken().ID
	token.User.ID = -1
	err = repo.Create(ctx, token)
	s.Require().Error(err)
	s.NotErrorIs(err, repository.ErrIDCollision)
	s.Require().NoError(uow.UserRepo().Delete(ctx, userID))
	_, err = repo.GetByID(ctx, generated.ID)
	s.ErrorIs(err, repository.ErrNotFound)
}
