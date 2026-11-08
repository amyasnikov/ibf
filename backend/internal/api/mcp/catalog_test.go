package mcp

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/amyasnikov/infrabuf/internal/api/rest"
)

func TestCatalogMatchesProtectedOpenAPIOperations(t *testing.T) {
	catalog := newCatalog(Services{})
	document, err := parseOpenAPI(rest.OpenAPISpec)
	require.NoError(t, err)

	catalogRoutes := make(map[string]string, len(catalog.operations))
	for _, op := range catalog.operations {
		key := op.Method + " " + op.Path
		require.NotContains(t, catalogRoutes, key, "duplicate route")
		catalogRoutes[key] = op.ID
		require.NotContains(t, op.ID, "apitokens")
		pathItem, ok := document.Paths[op.Path]
		require.True(t, ok, "catalog path %s is absent from OpenAPI", op.Path)
		_, ok = pathItem[strings.ToLower(op.Method)]
		require.True(t, ok, "catalog method %s is absent from OpenAPI", key)
		if op.Method == http.MethodGet {
			require.Equal(t, "read", operationKind(op))
		} else {
			require.Equal(t, "write", operationKind(op))
		}
	}

	for path, pathItem := range document.Paths {
		for method := range pathItem {
			if path == "/login" || path == "/logout" || strings.HasPrefix(path, "/apitokens") ||
				(path == "/settings" && strings.EqualFold(method, http.MethodPatch)) {
				require.NotContains(t, catalogRoutes, strings.ToUpper(method)+" "+path)
				continue
			}
			require.Contains(t, catalogRoutes, strings.ToUpper(method)+" "+path)
		}
	}
}
