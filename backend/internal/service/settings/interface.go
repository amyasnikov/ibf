package settings

import (
	"context"

	"github.com/amyasnikov/ibf/internal/domain/user"
	"github.com/amyasnikov/ibf/internal/ports/repository"
	"github.com/amyasnikov/ibf/internal/service"
)

type SettingsUoW interface {
	service.BaseUoW
	SettingsRepo() repository.SettingsRepository
}

type withSettingsUoW func(context.Context, func(SettingsUoW) error) error

type superuserAuthorizer interface {
	RequireSuperuser(ctx context.Context, caller user.User) error
}
