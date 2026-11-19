package savedfilter

import (
	"context"

	"github.com/amyasnikov/ibf/internal/ports/repository"
	"github.com/amyasnikov/ibf/internal/service"
)

type SavedFilterUoW interface {
	service.BaseUoW
	SavedFilterRepo() repository.SavedFilterRepository
	PermissionRepo() repository.PermissionRepository
}

type withSavedFilterUoW func(context.Context, func(SavedFilterUoW) error) error
