package infra

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/jobrunner"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
	"github.com/amyasnikov/iacinator/internal/service/authz"
)

type InfraUoW interface {
	service.BaseUoW
	InfraRepo() repository.InfraRepository
	PermissionRepo() repository.PermissionRepository
}

type withInfraUoW func(context.Context, func(InfraUoW) error) error

type InfraTenantUoW interface {
	service.BaseUoW
	InfraTenantRepo() repository.InfraTenantRepository
	BlockRepo() repository.BlockRepository
	InfraRepo() repository.InfraRepository
	ProviderRepo() repository.ProviderRepository
	TeamRepo() repository.TeamRepository
	PermissionRepo() repository.PermissionRepository
	JobRunner() jobrunner.JobRunner
	JobRepo() repository.JobRepository
}

type withInfraTenantUoW func(context.Context, func(InfraTenantUoW) error) error

type ownerGranteeAuthorizer interface {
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
	) error
}
