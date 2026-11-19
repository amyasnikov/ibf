package block

import (
	"context"

	"github.com/amyasnikov/ibf/internal/domain/user"
	"github.com/amyasnikov/ibf/internal/ports/repository"
	"github.com/amyasnikov/ibf/internal/service"
	"github.com/amyasnikov/ibf/internal/service/authz"
)

type BlockTemplateUoW interface {
	service.BaseUoW
	AuditRepo() repository.AuditRepository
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
	AuditRepo() repository.AuditRepository
	BlockRepo() repository.BlockRepository
	BlockTemplateRepo() repository.BlockTemplateRepository
	PermissionRepo() repository.PermissionRepository
	ProviderRepo() repository.ProviderRepository
	InfraScopeRepo() repository.InfraScopeRepository
	JobRepo() repository.JobRepository
	SavedFilterRepo() repository.SavedFilterRepository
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
	RequireAnyConsumer(
		ctx context.Context,
		repo repository.PermissionRepository,
		caller user.User,
		entity authz.Entity,
		opts ...authz.AuthorizerOption,
	) error
}
