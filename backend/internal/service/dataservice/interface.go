package dataservice

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type UoW interface {
	DataFileRepo() repository.DataFileRepository
	Begin(ctx context.Context) error
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
	DataSourceRepo() repository.DataSourceRepository
}

type WithUoW func(context.Context, func(UoW) error) error

type GitCloner interface {
	CloneTo(ctx context.Context, ds *datasource.GitDataSource, dir string) error
}
