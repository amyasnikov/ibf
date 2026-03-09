package infra

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
	"github.com/amyasnikov/iacinator/internal/service/authz"
)

type InfraUoW interface {
	service.BaseUoW
	InfraRepo() repository.InfraRepository
	PermissionRepo() repository.PermissionRepository
}

type WithInfraUoW func(context.Context, func(InfraUoW) error) error

type OwnerAuthorizer interface {
	RequireOwner(
		ctx context.Context,
		repo repository.PermissionRepository,
		caller user.User,
		entity authz.Entity,
		opts ...authz.AuthorizerOption,
	) error
}
