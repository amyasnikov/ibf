package data

import (
	"context"

	"github.com/amyasnikov/ibf/internal/domain/datasource"
	"github.com/amyasnikov/ibf/internal/domain/user"
	"github.com/amyasnikov/ibf/internal/ports/jobrunner"
	"github.com/amyasnikov/ibf/internal/ports/repository"
	"github.com/amyasnikov/ibf/internal/service"
	"github.com/amyasnikov/ibf/internal/service/authz"
)

type DataSourceUoW interface {
	service.BaseUoW
	DataSourceRepo() repository.DataSourceRepository
	PermissionRepo() repository.PermissionRepository
	JobRunner() jobrunner.JobRunner
	JobRepo() repository.JobRepository
	AuditRepo() repository.AuditRepository
}

type withDataSourceUoW func(context.Context, func(DataSourceUoW) error) error

type infraOwnerAuthorizer interface {
	Bypass(caller user.User) bool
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

// DataFileUoW is the unit of work for data file operations and data source synchronization.
type DataFileUoW interface {
	service.BaseUoW
	DataFileRepo() repository.DataFileRepository
	DataSourceRepo() repository.DataSourceRepository
	PermissionRepo() repository.PermissionRepository
	JobRepo() repository.JobRepository
	AuditRepo() repository.AuditRepository
}

type withDataFileUoW func(context.Context, func(DataFileUoW) error) error

type gitCloner interface {
	CloneTo(ctx context.Context, ds *datasource.GitDataSource, dir string) error
}

type restFetcher interface {
	Fetch(ctx context.Context, ds *datasource.RESTDataSource) ([]datasource.DataFile, error)
}

type fileFetcher interface {
	Fetch(ctx context.Context, ds datasource.GenericDataSource) ([]fetchedFile, error)
}
