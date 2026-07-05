package provider

import (
	"context"

	domainprovider "github.com/amyasnikov/iacinator/internal/domain/provider"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
	"github.com/amyasnikov/iacinator/internal/service/authz"
)

type ProviderTypeUoW interface {
	service.BaseUoW
	ProviderTypeRepo() repository.ProviderTypeRepository
	PermissionRepo() repository.PermissionRepository
	InfraRepo() repository.InfraRepository
}

type withProviderTypeUoWFunc func(context.Context, func(ProviderTypeUoW) error) error

type ProviderUoW interface {
	service.BaseUoW
	ProviderRepo() repository.ProviderRepository
	ProviderTypeRepo() repository.ProviderTypeRepository
	PermissionRepo() repository.PermissionRepository
}

type withProviderUoWFunc func(context.Context, func(ProviderUoW) error) error

type infraOwnerAuthorizer interface {
	RequireOwner(
		ctx context.Context,
		repo repository.PermissionRepository,
		caller user.User,
		entity authz.Entity,
		opts ...authz.AuthorizerOption,
	) error
	RequireAnyGrantee(
		ctx context.Context,
		repo repository.PermissionRepository,
		caller user.User,
		entity authz.Entity,
		opts ...authz.AuthorizerOption,
	) error
}

type iaCProviderSchemaFiller interface {
	FillProviderSchema(ctx context.Context, providerType *domainprovider.ProviderType) error
}
