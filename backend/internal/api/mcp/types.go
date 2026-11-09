package mcp

import (
	"context"

	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/service/audit"
	"github.com/amyasnikov/infrabuf/internal/service/auth"
	"github.com/amyasnikov/infrabuf/internal/service/block"
	"github.com/amyasnikov/infrabuf/internal/service/data"
	"github.com/amyasnikov/infrabuf/internal/service/infra"
	"github.com/amyasnikov/infrabuf/internal/service/jobs"
	"github.com/amyasnikov/infrabuf/internal/service/provider"
	"github.com/amyasnikov/infrabuf/internal/service/savedfilter"
	"github.com/amyasnikov/infrabuf/internal/service/settings"
)

type Services struct {
	Audit          *audit.Service
	Users          *auth.UserService
	Teams          *auth.TeamService
	Settings       *settings.SettingsService
	Infras         *infra.InfraService
	Scopes         *infra.InfraScopeService
	Blocks         *block.BlockService
	BlockTemplates *block.BlockTemplateService
	Providers      *provider.ProviderService
	ProviderTypes  *provider.ProviderTypeService
	DataSources    *data.DataSourceService
	DataFiles      *data.DataFileService
	SavedFilters   *savedfilter.Service
	Jobs           *jobs.JobService
}

type ExecuteInput struct {
	Operation string         `json:"operation" jsonschema:"operation ID returned by infrabuf_search"`
	ID        *int64         `json:"id,omitempty" jsonschema:"the {id} path parameter, when the path has one"`
	Query     map[string]any `json:"query,omitempty" jsonschema:"query parameters; use an array for a repeated filter"`
	Body      map[string]any `json:"body,omitempty" jsonschema:"JSON request body accepted by the REST operation"`
}

type operationExecutor func(context.Context, user.User, ExecuteInput) (any, error)

type operation struct {
	ID       string
	Method   string
	Path     string
	Summary  string
	Entity   string
	Action   string
	Keywords []string
	Notes    []string
	// Grant is the API-token grant a mutating operation needs; it mirrors the REST route group.
	Grant   user.Grant
	spec    openAPIOperation
	execute operationExecutor
}

type catalog struct {
	operations []operation
	byID       map[string]operation
	spec       openAPIDocument
}
