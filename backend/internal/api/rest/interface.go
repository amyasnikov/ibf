package rest

import (
	"context"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/iacinator/internal/service/crudservice"
)

type DataSourceService interface {
	List(
		ctx context.Context,
		page int,
		pageSize int,
	) (crudservice.ListContainer[crudservice.DataSource], error)
	GetByID(ctx context.Context, id int64) (crudservice.DataSource, error)
	Create(
		ctx context.Context,
		request crudservice.DataSourceCreateRequest,
	) (crudservice.DataSourceCreateResponse, error)
	Update(ctx context.Context, id int64, request crudservice.DataSourceUpdateRequest) error
	Delete(ctx context.Context, id int64) error
	ScheduleSync(ctx context.Context, id int64) (crudservice.Job, error)
}

type DataFileService interface {
	List(
		ctx context.Context,
		datasourceId int64,
		page int,
		pageSize int,
	) (crudservice.ListContainer[crudservice.DataFileBrief], error)
	GetByID(ctx context.Context, id int64) (crudservice.DataFileFull, error)
	Create(
		ctx context.Context,
		datasourceId int64,
		request crudservice.DataFileCreateRequest,
	) (crudservice.DataFileCreateResponse, error)
	Update(ctx context.Context, id int64, request crudservice.DataFileUpdateRequest) error
	Delete(ctx context.Context, id int64) error
}

type JobService interface {
	GetByID(ctx context.Context, id int64) (crudservice.Job, error)
	GetAllPage(
		ctx context.Context,
		page int,
		pageSize int,
	) (crudservice.ListContainer[crudservice.Job], error)
	Delete(ctx context.Context, id int64) error
}

type Controller interface {
	Register(gin.IRouter)
}
