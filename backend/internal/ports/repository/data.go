package repository

import (
	"context"

	"github.com/amyasnikov/ibf/internal/domain/datasource"
	"github.com/amyasnikov/ibf/internal/domain/meta"
)

type DataFileRepository interface {
	Count(ctx context.Context, opts ...QueryOption) (int, error)
	GetList(ctx context.Context, opts ...QueryOption) (PaginatedList[meta.WithMeta[datasource.DataFile]], error)
	FillContents(ctx context.Context, df *datasource.DataFile) error
	BulkCreate(ctx context.Context, datasourceId int64, datafiles []datasource.DataFile) error
	BulkUpdate(ctx context.Context, datafiles []datasource.DataFile) error
	BulkDelete(ctx context.Context, ids []int64) error
	GetByID(ctx context.Context, id int64) (meta.WithMeta[datasource.DataFile], error)
	GetByDataSourceAndPath(
		ctx context.Context,
		dataSourceID int64,
		path string,
	) (meta.WithMeta[datasource.DataFile], error)
	Create(
		ctx context.Context,
		datasourceId int64,
		datafile datasource.DataFile,
	) (meta.WithMeta[datasource.DataFile], error)
	Update(ctx context.Context, datafile datasource.DataFile, fields ...DataFileField) error
	Delete(ctx context.Context, id int64) error
}

type DataSourceRepository interface {
	Count(ctx context.Context, opts ...QueryOption) (int, error)
	GetList(
		ctx context.Context,
		opts ...QueryOption,
	) (PaginatedList[meta.WithMeta[datasource.GenericDataSource]], error)
	GetByID(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error)
	GetByDataFileID(
		ctx context.Context,
		id int64,
	) (meta.WithMeta[datasource.GenericDataSource], error)
	Create(
		ctx context.Context,
		teamID int64,
		ds datasource.GenericDataSource,
	) (meta.WithMeta[datasource.GenericDataSource], error)
	Update(ctx context.Context, ds datasource.GenericDataSource, fields ...DataSourceField) error
	UpdateFields(ctx context.Context, id int64, fields ...Field) error
	LockForSchedule(ctx context.Context, id int64) (lockedByJobID *int64, err error)
	SetLockedByJobID(ctx context.Context, id, jobID int64) error
	ClearLockedByJobID(ctx context.Context, id, jobID int64) (bool, error)
	GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error)
	Delete(ctx context.Context, id int64) error
}

func WithDataSourceID(id int64) QueryOption {
	return func(qs *QuerySpec) {
		qs.Filters = append(qs.Filters, Filter{
			Field: "data_source_id",
			Op:    OpEq,
			Value: id,
		})
	}
}

func WithFilePrefix(prefix string) QueryOption {
	return WithFilter("path", OpPrefix, prefix)
}

func WithTeamID(id int64) QueryOption {
	return func(qs *QuerySpec) {
		qs.Filters = append(qs.Filters, Filter{
			Field: "team_id",
			Op:    OpEq,
			Value: id,
		})
	}
}

func WithDataSourceReadAccess(userID int64) QueryOption {
	return func(qs *QuerySpec) {
		qs.ComplexFilters.DataSourceReadAccess = &teamAccess{UserID: userID}
	}
}
