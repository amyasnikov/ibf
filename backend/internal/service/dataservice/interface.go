package dataservice

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

type DataFileRepository interface {
	GetBriefByDataSourceID(ctx context.Context, id int64) ([]meta.WithMeta[datasource.DataFile], error)
	FillContents(ctx context.Context, df *datasource.DataFile) error
}

type DataFileRWRepository interface {
	DataFileRepository
	BulkCreate(ctx context.Context, datafiles []datasource.DataFile) error
	BulkUpdate(ctx context.Context, datafiles []datasource.DataFile) error
	BulkDelete(ctx context.Context, ids []int64) error
}

type DataSourceRepository interface {
	GetByID(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error)
}

type UoW interface {
	DataFileRepo() DataFileRWRepository
	Begin(ctx context.Context) error
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
	DataSourceRepo() DataSourceRepository
}

type WithUoW func(context.Context, func(UoW) error) error

type GitCloner interface {
	CloneTo(ctx context.Context, ds *datasource.GitDataSource, dir string) error
}

type Logger interface {
	Info(message string, extra ...any)
	Warning(message string, extra ...any)
	Error(message string, extra ...any)
}
