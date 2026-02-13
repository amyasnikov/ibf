package rest

import (
	"context"

	"github.com/gin-gonic/gin"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/user"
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

type ExpectedError interface {
	ErrorKind() meta.ErrorKind
}

type AuthService interface {
	Login(ctx context.Context, request crudservice.LoginRequest) (string, crudservice.LoginResponse, error)
	Authenticate(ctx context.Context, sessionID string) (user.User, error)
	Logout(ctx context.Context, sessionID string) error
}

type UserService interface {
	Create(
		ctx context.Context,
		caller user.User,
		request crudservice.UserCreateRequest,
	) (crudservice.UserCreateResponse, error)
	List(ctx context.Context, page int, pageSize int) (crudservice.ListContainer[crudservice.UserDTO], error)
	GetByID(ctx context.Context, id int64) (crudservice.UserDTO, error)
	Update(ctx context.Context, caller user.User, id int64, request crudservice.UserUpdateRequest) error
}
