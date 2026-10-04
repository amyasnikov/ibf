package savedfilter

import (
	"context"

	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/internal/service"
)

type SavedFilterUoW interface {
	service.BaseUoW
	SavedFilterRepo() repository.SavedFilterRepository
	PermissionRepo() repository.PermissionRepository
}

type withSavedFilterUoW func(context.Context, func(SavedFilterUoW) error) error
