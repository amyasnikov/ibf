package data

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
	"github.com/amyasnikov/iacinator/internal/service/authz"
)

type DataSourceUoW interface {
	service.BaseUoW
	DataSourceRepo() repository.DataSourceRepository
	PermissionRepo() repository.PermissionRepository
}

type WithDataSourceUoW func(context.Context, func(DataSourceUoW) error) error

type InfraOwnerAuthorizer interface {
	RequireOwner(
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
}

type WithDataFileUoW func(context.Context, func(DataFileUoW) error) error

type GitCloner interface {
	CloneTo(ctx context.Context, ds *datasource.GitDataSource, dir string) error
}
