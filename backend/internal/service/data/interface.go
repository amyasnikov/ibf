package data

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/jobrunner"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
	"github.com/amyasnikov/iacinator/internal/service/authz"
)

type DataSourceUoW interface {
	service.BaseUoW
	DataSourceRepo() repository.DataSourceRepository
	PermissionRepo() repository.PermissionRepository
	JobRunner() jobrunner.JobRunner
	JobRepo() repository.JobRepository
}

type withDataSourceUoW func(context.Context, func(DataSourceUoW) error) error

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

// DataFileUoW is the unit of work for data file operations.
// It also serves as the UoW for git sync operations (merged from the former dataservice.UoW).
type DataFileUoW interface {
	service.BaseUoW
	DataFileRepo() repository.DataFileRepository
	DataSourceRepo() repository.DataSourceRepository
	PermissionRepo() repository.PermissionRepository
	JobRepo() repository.JobRepository
}

type withDataFileUoW func(context.Context, func(DataFileUoW) error) error

type gitCloner interface {
	CloneTo(ctx context.Context, ds *datasource.GitDataSource, dir string) error
}
