package provider

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/jobrunner"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
	"github.com/amyasnikov/iacinator/internal/service/authz"
)

type ProviderTypeUoW interface {
	service.BaseUoW
	ProviderTypeRepo() repository.ProviderTypeRepository
	PermissionRepo() repository.PermissionRepository
	InfraRepo() repository.InfraRepository
	JobRunner() jobrunner.JobRunner
	JobRepo() repository.JobRepository
}

type withProviderTypeUoW func(context.Context, func(ProviderTypeUoW) error) error

type ProviderUoW interface {
	service.BaseUoW
	ProviderRepo() repository.ProviderRepository
	ProviderTypeRepo() repository.ProviderTypeRepository
	PermissionRepo() repository.PermissionRepository
}

type withProviderUoW func(context.Context, func(ProviderUoW) error) error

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
