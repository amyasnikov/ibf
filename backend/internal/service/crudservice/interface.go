package crudservice

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	"github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

type BaseUoW interface {
	Begin(ctx context.Context) error
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
	Release()
}

type DataSourceRepository interface {
	Create(ctx context.Context, ds datasource.GenericDataSource) (meta.WithMeta[datasource.GenericDataSource], error)
	Update(ctx context.Context, ds datasource.GenericDataSource) error
	Delete(ctx context.Context, id int64) error
	GetAllPage(ctx context.Context, page int, pageSize int) ([]meta.WithMeta[datasource.GenericDataSource], error)
	GetByID(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error)
	Count(ctx context.Context) (int, error)
}

type DataSourceUoW interface {
	BaseUoW
	DataSourceRepo() DataSourceRepository
}

type DataFileRepository interface {
	CountByDataSourceID(ctx context.Context, id int64) (int, error)
	GetBriefByDataSourceIDPage(ctx context.Context, id int64, page int, pageSize int) ([]meta.WithMeta[datasource.DataFile], error)
	GetByID(ctx context.Context, id int64) (meta.WithMeta[datasource.DataFile], error)
	FillContents(ctx context.Context, df *datasource.DataFile) error
	Create(ctx context.Context, datasourceId int64, datafile datasource.DataFile) (meta.WithMeta[datasource.DataFile], error)
	Update(ctx context.Context, datafile datasource.DataFile) error
	Delete(ctx context.Context, id int64) error
}

type DataFileUoW interface {
	BaseUoW
	DataFileRepo() DataFileRepository
	DataSourceRepo() DataSourceRepository
}

type validatable interface {
	Validate() error
}


type JobArgs interface {
	Kind() string
	SetJobID(id int64)
}

type JobRunner interface {
	RunJob(ctx context.Context, args JobArgs) (job.Job, error)
}

type JobRepository interface {
	GetByID(ctx context.Context, id int64) (job.Job, error)
	Delete(ctx context.Context, id int64) error
	GetAllPage(ctx context.Context, page int, pageSize int) ([]job.Job, error)
}

type JobUoW interface {
	BaseUoW
	JobRepo() JobRepository
}
