package savedfilter

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
)

type SavedFilterUoW interface {
	service.BaseUoW
	SavedFilterRepo() repository.SavedFilterRepository
	PermissionRepo() repository.PermissionRepository
}

type withSavedFilterUoW func(context.Context, func(SavedFilterUoW) error) error
