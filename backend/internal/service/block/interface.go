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
	InfraRepo() repository.InfraRepository
	PermissionRepo() repository.PermissionRepository
	ProviderTypeRepo() repository.ProviderTypeRepository
}

type withBlockTemplateUoW func(context.Context, func(BlockTemplateUoW) error) error

type BlockUoW interface {
	service.BaseUoW
	BlockRepo() repository.BlockRepository
	BlockTemplateRepo() repository.BlockTemplateRepository
	PermissionRepo() repository.PermissionRepository
	ProviderRepo() repository.ProviderRepository
	InfraScopeRepo() repository.InfraScopeRepository
	JobRepo() repository.JobRepository
	CustomFilterRepo() repository.CustomFilterRepository
}

type withBlockUoW func(context.Context, func(BlockUoW) error) error

type infraOwnerAuthorizer interface {
	RequireOwner(
		ctx context.Context,
		repo repository.PermissionRepository,
		caller user.User,
		entity authz.Entity,
		opts ...authz.AuthorizerOption,
	) error
	RequireAnyConsumer(
		ctx context.Context,
		repo repository.PermissionRepository,
		caller user.User,
		entity authz.Entity,
		opts ...authz.AuthorizerOption,
	) error
}

type blockAuthorizer interface {
	RequireOwner(
		ctx context.Context,
		repo repository.PermissionRepository,
		caller user.User,
		entity authz.Entity,
		opts ...authz.AuthorizerOption,
	) error
	RequireScopeConsumer(
		ctx context.Context,
		repo repository.PermissionRepository,
		caller user.User,
		entity authz.Entity,
		opts ...authz.AuthorizerOption,
	) (err error)
}
