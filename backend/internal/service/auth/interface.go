package auth

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
)

type AuthUoW interface {
	service.BaseUoW
	UserRepo() repository.UserRepository
	SessionRepo() repository.SessionRepository
}

type WithAuthUoW func(context.Context, func(AuthUoW) error) error

type UserUoW interface {
	service.BaseUoW
	UserRepo() repository.UserRepository
	TeamRepo() repository.TeamRepository
}

type WithUserUoW func(context.Context, func(UserUoW) error) error

type TeamUoW interface {
	service.BaseUoW
	TeamRepo() repository.TeamRepository
}

type WithTeamUoW func(context.Context, func(TeamUoW) error) error
