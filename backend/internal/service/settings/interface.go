package settings

import (
	"context"

	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/internal/service"
)

type SettingsUoW interface {
	service.BaseUoW
	SettingsRepo() repository.SettingsRepository
}

type withSettingsUoW func(context.Context, func(SettingsUoW) error) error

type superuserAuthorizer interface {
	RequireSuperuser(ctx context.Context, caller user.User) error
}
