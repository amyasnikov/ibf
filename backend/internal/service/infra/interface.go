package infra

import (
	"context"

	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/jobrunner"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/internal/service"
	"github.com/amyasnikov/infrabuf/internal/service/authz"
)

type InfraUoW interface {
	service.BaseUoW
	AuditRepo() repository.AuditRepository
	InfraRepo() repository.InfraRepository
	PermissionRepo() repository.PermissionRepository
	TeamRepo() repository.TeamRepository
}

type withInfraUoW func(context.Context, func(InfraUoW) error) error

type InfraScopeUoW interface {
	service.BaseUoW
	AuditRepo() repository.AuditRepository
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
