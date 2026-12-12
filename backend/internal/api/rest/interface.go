package rest

import (
	"context"

	"github.com/gin-gonic/gin"

	domainaudit "github.com/amyasnikov/ibf/internal/domain/audit"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/domain/user"
	"github.com/amyasnikov/ibf/internal/ports/repository"
	"github.com/amyasnikov/ibf/internal/service"
	"github.com/amyasnikov/ibf/internal/service/auth"
	blocksvc "github.com/amyasnikov/ibf/internal/service/block"
	"github.com/amyasnikov/ibf/internal/service/data"
	infsvc "github.com/amyasnikov/ibf/internal/service/infra"
	"github.com/amyasnikov/ibf/internal/service/jobs"
	providersvc "github.com/amyasnikov/ibf/internal/service/provider"
	savedfiltersvc "github.com/amyasnikov/ibf/internal/service/savedfilter"
	"github.com/amyasnikov/ibf/internal/service/settings"
)

type qSet interface {
	SetCaller(user.User)
	UpdateRaw(map[string][]string)
}

type auditService interface {
	List(
		ctx context.Context,
		caller user.User,
		qset repository.QueryOptionSet,
	) (service.ListContainer[domainaudit.Entry], error)
	ListByScope(
		ctx context.Context,
		caller user.User,
		scopeID int64,
		qset repository.QueryOptionSet,
	) (service.ListContainer[domainaudit.Entry], error)
	ListByTeam(
		ctx context.Context,
		caller user.User,
		teamID int64,
		qset repository.QueryOptionSet,
	) (service.ListContainer[domainaudit.Entry], error)
	ListByUser(
		ctx context.Context,
		caller user.User,
		userID int64,
		qset repository.QueryOptionSet,
	) (service.ListContainer[domainaudit.Entry], error)
	GetByID(ctx context.Context, caller user.User, id int64) (domainaudit.Entry, error)
}

type dataSourceService interface {
	List(
		ctx context.Context,
		caller user.User,
		teamID int64,
		qset repository.QueryOptionSet,
	) (service.ListContainer[data.DataSourceBrief], error)
	GetByID(ctx context.Context, caller user.User, id int64) (data.DataSource, error)
	Create(
		ctx context.Context,
		caller user.User,
		teamID int64,
		request data.DataSourceCreateRequest,
	) (data.DataSourceCreateResponse, error)
	Update(ctx context.Context, caller user.User, id int64, request data.DataSourceUpdateRequest) error
	Delete(ctx context.Context, caller user.User, id int64) error
	DeletePreview(ctx context.Context, caller user.User, id int64) (meta.DeletePreview, error)
	ScheduleSync(ctx context.Context, caller user.User, id int64) (jobs.Job, error)
}

type dataFileService interface {
	List(
		ctx context.Context,
		caller user.User,
		datasourceId int64,
		qset repository.QueryOptionSet,
	) (service.ListContainer[data.DataFileBrief], error)
	GetByID(ctx context.Context, caller user.User, id int64) (data.DataFileFull, error)
	Create(
		ctx context.Context,
		caller user.User,
		datasourceId int64,
		request data.DataFileCreateRequest,
	) (data.DataFileCreateResponse, error)
	Update(ctx context.Context, caller user.User, id int64, request data.DataFileUpdateRequest) error
	Delete(ctx context.Context, caller user.User, id int64) error
}

type jobService interface {
	GetByID(ctx context.Context, caller user.User, id int64) (jobs.Job, error)
	List(
		ctx context.Context,
		qset repository.QueryOptionSet,
	) (service.ListContainer[jobs.JobBrief], error)
	Cancel(ctx context.Context, caller user.User, id int64) error
	Delete(ctx context.Context, caller user.User, id int64) error
	DeletePreview(ctx context.Context, caller user.User, id int64) (meta.DeletePreview, error)
}

type controller interface {
	Register(gin.IRouter)
}

type expectedError interface {
	error
	ErrorKind() meta.ErrorKind
	ErrorExtra() any
	Summary() string
}

type bearerAuthenticator interface {
	AuthenticateToken(ctx context.Context, token string) (user.User, error)
}

type authService interface {
	bearerAuthenticator
	Login(ctx context.Context, request auth.LoginRequest) (string, auth.LoginResponse, error)
	AuthenticateSession(ctx context.Context, sessionID string) (user.User, error)
	Logout(ctx context.Context, sessionID string) error
}

type apiTokenService interface {
	Create(
		ctx context.Context,
		caller user.User,
		tokenReq auth.ApiTokenCreateRequest,
	) (auth.ApiTokenCreateResponse, error)
	List(
		ctx context.Context,
		caller user.User,
		qset repository.QueryOptionSet,
	) (service.ListContainer[auth.ApiTokenDTO], error)
	GetByID(ctx context.Context, caller user.User, id int64) (auth.ApiTokenDTO, error)
	Delete(ctx context.Context, caller user.User, id int64) error
}

type settingsService interface {
	Get(context.Context, user.User) (settings.SettingsDTO, error)
	Update(context.Context, user.User, settings.SettingsUpdateRequest) error
}

type userService interface {
	Create(
		ctx context.Context,
		caller user.User,
		request auth.UserCreateRequest,
	) (auth.UserCreateResponse, error)
	List(ctx context.Context, qset repository.QueryOptionSet) (service.ListContainer[auth.UserDTO], error)
	GetByID(ctx context.Context, id int64) (auth.UserDTO, error)
	Update(ctx context.Context, caller user.User, id int64, request auth.UserUpdateRequest) error
	Delete(ctx context.Context, caller user.User, id int64) error
}

type teamService interface {
	List(ctx context.Context, qset repository.QueryOptionSet) (service.ListContainer[auth.TeamDTO], error)
	GetByID(ctx context.Context, id int64) (auth.TeamDTO, error)
	Create(ctx context.Context, caller user.User, request auth.TeamCreateRequest) (auth.TeamCreateResponse, error)
	Update(ctx context.Context, caller user.User, id int64, request auth.TeamUpdateRequest) error
	Delete(ctx context.Context, caller user.User, id int64) error
	DeletePreview(ctx context.Context, caller user.User, id int64) (meta.DeletePreview, error)
	ListMembers(ctx context.Context, teamID int64) ([]auth.UserDTO, error)
	AddMembers(ctx context.Context, caller user.User, teamID int64, request auth.TeamMembersRequest) error
	RemoveMembers(ctx context.Context, caller user.User, teamID int64, request auth.TeamMembersRequest) error
}

type infraService interface {
	List(ctx context.Context, qset repository.QueryOptionSet) (service.ListContainer[infsvc.InfraBrief], error)
	GetByID(ctx context.Context, id int64) (infsvc.Infra, error)
	Create(ctx context.Context, caller user.User, request infsvc.InfraCreateRequest) (infsvc.InfraCreateResponse, error)
	Update(ctx context.Context, caller user.User, id int64, request infsvc.InfraUpdateRequest) error
	Delete(ctx context.Context, caller user.User, id int64) error
	DeletePreview(ctx context.Context, caller user.User, id int64) (meta.DeletePreview, error)
}

type infraScopeService interface {
	List(ctx context.Context, qset repository.QueryOptionSet) (service.ListContainer[infsvc.InfraScopeBrief], error)
	GetByID(ctx context.Context, id int64) (infsvc.InfraScope, error)
	Create(
		ctx context.Context,
		caller user.User,
		request infsvc.InfraScopeCreateRequest,
	) (infsvc.InfraScopeCreateResponse, error)
	Update(ctx context.Context, caller user.User, id int64, request infsvc.InfraScopeUpdateRequest) error
	Delete(ctx context.Context, caller user.User, id int64) error
	DeletePreview(ctx context.Context, caller user.User, id int64) (meta.DeletePreview, error)
	ScheduleCalcDiff(ctx context.Context, caller user.User, id int64, blockIDs []int64) (jobs.Job, error)
	ScheduleApplyPlanned(ctx context.Context, caller user.User, id int64, planJobID int64) (jobs.Job, error)
	ScheduleCalcImport(ctx context.Context, caller user.User, id int64, blockIDs []int64) (jobs.Job, error)
	ScheduleDoImport(
		ctx context.Context,
		caller user.User,
		id int64,
		resources []infsvc.ImportResource,
	) (jobs.Job, error)
}

type providerService interface {
	List(
		ctx context.Context,
		caller user.User,
		infraID int64,
		qset repository.QueryOptionSet,
	) (service.ListContainer[providersvc.ProviderBrief], error)
	GetByID(ctx context.Context, caller user.User, id int64) (providersvc.Provider, error)
	Create(
		ctx context.Context,
		caller user.User,
		infraID int64,
		request providersvc.ProviderCreateRequest,
	) (providersvc.ProviderCreateResponse, error)
	Update(
		ctx context.Context,
		caller user.User,
		id int64,
		request providersvc.ProviderUpdateRequest,
	) error
	Delete(ctx context.Context, caller user.User, id int64) error
	DeletePreview(ctx context.Context, caller user.User, id int64) (meta.DeletePreview, error)
}

type providerSyncService interface {
	GetConfig(context.Context, user.User, int64) (providersvc.SyncConfig, error)
	UpdateConfig(context.Context, user.User, int64, providersvc.SyncConfigUpdate) error
	Schedule(context.Context, user.User, int64, providersvc.SyncRequest) (jobs.Job, error)
}

type providerTypeService interface {
	List(
		ctx context.Context,
		caller user.User,
		infraID int64,
		qset repository.QueryOptionSet,
	) (service.ListContainer[providersvc.ProviderTypeBrief], error)
	GetByID(ctx context.Context, caller user.User, id int64) (providersvc.ProviderType, error)
	Create(
		ctx context.Context,
		caller user.User,
		infraID int64,
		request providersvc.ProviderTypeCreateRequest,
	) (providersvc.ProviderTypeCreateResponse, error)
	Update(
		ctx context.Context,
		caller user.User,
		id int64,
		request providersvc.ProviderTypeUpdateRequest,
	) error
	Delete(ctx context.Context, caller user.User, id int64) error
	DeletePreview(ctx context.Context, caller user.User, id int64) (meta.DeletePreview, error)
	ScheduleSchemaSync(ctx context.Context, caller user.User, id int64) (jobs.Job, error)
}

type blockTemplateService interface {
	List(
		ctx context.Context,
		caller user.User,
		infraID int64,
		qset repository.QueryOptionSet,
	) (service.ListContainer[blocksvc.BlockTemplateBrief], error)
	GetByID(ctx context.Context, caller user.User, id int64) (blocksvc.BlockTemplate, error)
	Create(
		ctx context.Context,
		caller user.User,
		infraID int64,
		request blocksvc.BlockTemplateCreateRequest,
	) (blocksvc.BlockTemplateCreateResponse, error)
	Update(
		ctx context.Context,
		caller user.User,
		id int64,
		request blocksvc.BlockTemplateUpdateRequest,
	) error
	Delete(ctx context.Context, caller user.User, id int64) error
	DeletePreview(ctx context.Context, caller user.User, id int64) (meta.DeletePreview, error)
}

type blockService interface {
	List(
		ctx context.Context,
		caller user.User,
		infraID int64,
		qset repository.QueryOptionSet,
	) (service.ListContainer[blocksvc.BlockBrief], error)
	GetByID(ctx context.Context, caller user.User, id int64) (blocksvc.Block, error)
	Create(
		ctx context.Context,
		caller user.User,
		request blocksvc.BlockCreateRequest,
	) (blocksvc.BlockCreateResponse, error)
	Update(
		ctx context.Context,
		caller user.User,
		id int64,
		request blocksvc.BlockUpdateRequest,
	) error
	Delete(ctx context.Context, caller user.User, id int64) error
	DeletePreview(ctx context.Context, caller user.User, id int64) (meta.DeletePreview, error)
}

type savedFilterService interface {
	ListByScope(
		ctx context.Context,
		caller user.User,
		scopeID int64,
		qset repository.QueryOptionSet,
	) (service.ListContainer[savedfiltersvc.SavedFilter], error)
	GetByID(ctx context.Context, caller user.User, id int64) (savedfiltersvc.SavedFilter, error)
	Create(
		ctx context.Context,
		caller user.User,
		request savedfiltersvc.CreateRequest,
	) (savedfiltersvc.CreateResponse, error)
	Update(ctx context.Context, caller user.User, id int64, request savedfiltersvc.UpdateRequest) error
	Delete(ctx context.Context, caller user.User, id int64) error
}
