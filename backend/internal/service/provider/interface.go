package provider

import (
	"context"

	"github.com/amyasnikov/ibf/internal/domain/user"
	"github.com/amyasnikov/ibf/internal/ports/jobrunner"
	"github.com/amyasnikov/ibf/internal/ports/repository"
	"github.com/amyasnikov/ibf/internal/service"
	"github.com/amyasnikov/ibf/internal/service/authz"
)

type ProviderTypeUoW interface {
	service.BaseUoW
	AuditRepo() repository.AuditRepository
	ProviderRepo() repository.ProviderRepository
	ProviderTypeRepo() repository.ProviderTypeRepository
	PermissionRepo() repository.PermissionRepository
	InfraRepo() repository.InfraRepository
	JobRunner() jobrunner.JobRunner
	JobRepo() repository.JobRepository
}

type withProviderTypeUoW func(context.Context, func(ProviderTypeUoW) error) error

type ProviderUoW interface {
	service.BaseUoW
	AuditRepo() repository.AuditRepository
	InfraRepo() repository.InfraRepository
	ProviderRepo() repository.ProviderRepository
	ProviderTypeRepo() repository.ProviderTypeRepository
	PermissionRepo() repository.PermissionRepository
	JobRepo() repository.JobRepository
}

type withProviderUoW func(context.Context, func(ProviderUoW) error) error

type SyncUoW interface {
	ProviderUoW
	DataSourceRepo() repository.DataSourceRepository
	JobRunner() jobrunner.JobRunner
}

type withSyncUoW func(context.Context, func(SyncUoW) error) error

type SyncRunUoW interface {
	ProviderUoW
	DataFileRepo() repository.DataFileRepository
}

type withSyncRunUoW func(context.Context, func(SyncRunUoW) error) error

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
