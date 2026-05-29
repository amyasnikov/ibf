package block

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
	"github.com/amyasnikov/iacinator/internal/service/authz"
)

type BlockTemplateUoW interface {
	service.BaseUoW
	BlockTemplateRepo() repository.BlockTemplateRepository
	DataFileRepo() repository.DataFileRepository
	DataSourceRepo() repository.DataSourceRepository
	PermissionRepo() repository.PermissionRepository
	ProviderTypeRepo() repository.ProviderTypeRepository
}

type WithBlockTemplateUoW func(context.Context, func(BlockTemplateUoW) error) error

type BlockUoW interface {
	service.BaseUoW
	BlockRepo() repository.BlockRepository
	BlockTemplateRepo() repository.BlockTemplateRepository
	PermissionRepo() repository.PermissionRepository
	ProviderRepo() repository.ProviderRepository
	InfraTenantRepo() repository.InfraTenantRepository
}

type WithBlockUoW func(context.Context, func(BlockUoW) error) error

type InfraOwnerAuthorizer interface {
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

type TenantGranteeAuthorizer interface {
	RequireTenantGrantee(
		ctx context.Context,
		repo repository.PermissionRepository,
		caller user.User,
		entity authz.Entity,
		opts ...authz.AuthorizerOption,
	) (err error)
}

type BlockAuthorizer interface {
	RequireOwner(
		ctx context.Context,
		repo repository.PermissionRepository,
		caller user.User,
		entity authz.Entity,
		opts ...authz.AuthorizerOption,
	) error
	RequireTenantGrantee(
		ctx context.Context,
		repo repository.PermissionRepository,
		caller user.User,
		entity authz.Entity,
		opts ...authz.AuthorizerOption,
	) (err error)
}
