package customfilter

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
)

type CustomFilterUoW interface {
	service.BaseUoW
	CustomFilterRepo() repository.CustomFilterRepository
	PermissionRepo() repository.PermissionRepository
}

type withCustomFilterUoW func(context.Context, func(CustomFilterUoW) error) error
