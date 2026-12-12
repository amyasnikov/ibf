package mcp

import (
	"net/http"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/amyasnikov/ibf/internal/api/rest"
	"github.com/amyasnikov/ibf/internal/domain/user"
)

func testCatalog(t *testing.T) *catalog {
	t.Helper()
	document, err := parseOpenAPI(rest.OpenAPISpec)
	require.NoError(t, err)
	c, err := newCatalog(Services{}, document)
	require.NoError(t, err)
	return c
}

// restRouteGrants registers the REST controllers on one engine per route group and reports the grant of each route.
func restRouteGrants() map[string]user.Grant {
	engines := map[user.Grant]*gin.Engine{
		user.GrantWrite: gin.New(), user.GrantWorkflows: gin.New(), user.GrantApply: gin.New(),
	}
	routes := rest.ProtectedRoutes{
		Default: engines[user.GrantWrite], Workflows: engines[user.GrantWorkflows], Apply: engines[user.GrantApply],
	}
	rest.NewUserController(nil).Register(routes)
	rest.NewTeamController(nil).Register(routes)
	rest.NewSettingsController(nil).Register(routes)
	rest.NewInfraController(nil).Register(routes)
	rest.NewProviderSyncController(nil).Register(routes)
	rest.NewInfraScopeController(nil).Register(routes)
	rest.NewBlockController(nil).Register(routes)
	rest.NewBlockTemplateController(nil).Register(routes)
	rest.NewProviderController(nil).Register(routes)
	rest.NewProviderTypeController(nil).Register(routes)
	rest.NewDataSourceController(nil).Register(routes)
	rest.NewDataFileController(nil).Register(routes)
	rest.NewJobController(nil).Register(routes)
	rest.NewSavedFilterController(nil).Register(routes)
	rest.NewAuditController(nil).Register(routes)
	rest.NewApiTokenController(nil).Register(routes)

	grants := make(map[string]user.Grant)
	for grant, engine := range engines {
		for _, route := range engine.Routes() {
			grants[route.Method+" "+strings.ReplaceAll(route.Path, ":id", "{id}")] = grant
		}
	}
	return grants
}

func TestCatalogMatchesProtectedRESTRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	catalog := testCatalog(t)
	restGrants := restRouteGrants()

	catalogRoutes := make(map[string]operation, len(catalog.operations))
	for _, op := range catalog.operations {
		key := op.Method + " " + op.Path
		require.NotContains(t, catalogRoutes, key, "duplicate route")
		catalogRoutes[key] = op
		grant, ok := restGrants[key]
		require.True(t, ok, "catalog route %s is not a protected REST route", key)
		if op.Method != http.MethodGet {
			require.Equal(t, grant, op.Grant, "grant of %s differs from REST", op.ID)
		}
	}
	for key := range restGrants {
		if strings.Contains(key, "/apitokens") || key == http.MethodPatch+" /settings" {
			require.NotContains(t, catalogRoutes, key)
			continue
		}
		require.Contains(t, catalogRoutes, key)
	}
}
