package repository

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	"github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

type DataFileRepository interface {
	CountByDataSourceID(ctx context.Context, id int64) (int, error)
	GetBriefByDataSourceID(
		ctx context.Context,
		id int64,
	) ([]meta.WithMeta[datasource.DataFile], error)
	GetBriefByDataSourceIDPage(
		ctx context.Context,
		id int64,
		page int,
		pageSize int,
	) ([]meta.WithMeta[datasource.DataFile], error)
	FillContents(ctx context.Context, df *datasource.DataFile) error
	BulkCreate(ctx context.Context, datasourceId int64, datafiles []datasource.DataFile) error
	BulkUpdate(ctx context.Context, datafiles []datasource.DataFile) error
	BulkDelete(ctx context.Context, ids []int64) error
	GetByID(ctx context.Context, id int64) (meta.WithMeta[datasource.DataFile], error)
	Create(
		ctx context.Context,
		datasourceId int64,
		datafile datasource.DataFile,
	) (meta.WithMeta[datasource.DataFile], error)
	Update(ctx context.Context, datafile datasource.DataFile) error
	Delete(ctx context.Context, id int64) error
}

// Field represents a single database column update.
type Field struct {
	Name  string // db column name
	Value any
}

type DataSourceRepository interface {
	Count(ctx context.Context) (int, error)
	GetAllPage(
		ctx context.Context,
		page int,
		pageSize int,
	) ([]meta.WithMeta[datasource.GenericDataSource], error)
	GetByID(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error)
	GetByDataFileID(
		ctx context.Context,
		id int64,
	) (meta.WithMeta[datasource.GenericDataSource], error)
	Create(
		ctx context.Context,
		ds datasource.GenericDataSource,
	) (meta.WithMeta[datasource.GenericDataSource], error)
	Update(ctx context.Context, ds datasource.GenericDataSource) error
	UpdateFields(ctx context.Context, id int64, fields ...Field) error
	Delete(ctx context.Context, id int64) error
}

type JobRepository interface {
	Count(ctx context.Context) (int, error)
	GetAllPage(ctx context.Context, page int, pageSize int) ([]job.Job, error)
	GetByID(ctx context.Context, id int64) (job.Job, error)
	Update(ctx context.Context, jb job.Job) error
	StartNew(ctx context.Context, wf job.Workflow, arguments []byte) (job.Job, error)
	Delete(ctx context.Context, id int64) error
}
