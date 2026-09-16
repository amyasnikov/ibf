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

type InfraScopeUoW interface {
	service.BaseUoW
	InfraScopeRepo() repository.InfraScopeRepository
	BlockRepo() repository.BlockRepository
	InfraRepo() repository.InfraRepository
	ProviderRepo() repository.ProviderRepository
	TeamRepo() repository.TeamRepository
	PermissionRepo() repository.PermissionRepository
	JobRunner() jobrunner.JobRunner
	JobRepo() repository.JobRepository
}

type withInfraScopeUoW func(context.Context, func(InfraScopeUoW) error) error

type ownerConsumerAuthorizer interface {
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
	) error
}
