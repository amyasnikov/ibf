package auth

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/user"
	portsauth "github.com/amyasnikov/iacinator/internal/ports/auth"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
)

type AuthUoW interface {
	service.BaseUoW
	UserRepo() repository.UserRepository
	SessionRepo() repository.SessionRepository
	TeamRepo() repository.TeamRepository
	SettingsRepo() repository.SettingsRepository
}

type withAuthUoW func(context.Context, func(AuthUoW) error) error

type UserUoW interface {
	service.BaseUoW
	UserRepo() repository.UserRepository
	TeamRepo() repository.TeamRepository
}

type withUserUoW func(context.Context, func(UserUoW) error) error

type TeamUoW interface {
	service.BaseUoW
	TeamRepo() repository.TeamRepository
}

type withTeamUoW func(context.Context, func(TeamUoW) error) error

type superuserAuthorizer interface {
	RequireSuperuser(ctx context.Context, caller user.User) error
}

type IdentityProviderFactory func(context.Context, func(portsauth.IdentityProvider) error) error
