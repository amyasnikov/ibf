package mcp

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/amyasnikov/infrabuf/internal/api/rest"
	"github.com/amyasnikov/infrabuf/internal/api/rest/queryparams"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/service/block"
)

func TestDecodeBodyUsesCustomUnmarshalAndValidation(t *testing.T) {
	request, err := decodeBody[block.BlockCreateRequest](map[string]any{
		"scope": 1, "name": "web", "block_template": 2, "values": map[string]any{"count": 3},
	}, false)
	require.NoError(t, err)
	require.Equal(t, json.Number("3"), request.Values["count"])

	_, err = decodeBody[block.BlockCreateRequest](map[string]any{"name": "missing fields"}, false)
	require.Error(t, err)

	request, err = decodeBody[block.BlockCreateRequest](nil, true)
	require.NoError(t, err)
	require.Empty(t, request.Name)
}

func TestDecodeQueryPreservesRepeatedFilters(t *testing.T) {
	qset, err := decodeQuery(map[string]any{
		"scope__in": []any{1.0, "2"}, "owner_managed": true, "values__environment": []any{"prod", "stage"},
	}, user.User{ID: 7}, &queryparams.BlockQSet{})
	require.NoError(t, err)
	options, err := qset.QueryOptions()
	require.NoError(t, err)
	require.NotEmpty(t, options)
	require.Equal(t, []int64{1, 2}, qset.ScopeIn)
	require.NotNil(t, qset.OwnerManaged)
	require.True(t, *qset.OwnerManaged)
}

func TestToolHandlerReturnsStructuredErrors(t *testing.T) {
	handler := toolHandler(func(context.Context, struct{}) (any, error) {
		return nil, meta.NewAuthorizationError("denied")
	})
	result, err := handler(context.Background(), &sdk.CallToolRequest{Params: &sdk.CallToolParamsRaw{
		Arguments: json.RawMessage(`{}`),
	}})
	require.NoError(t, err)
	require.True(t, result.IsError)
	apiErr := result.StructuredContent.(rest.ApiError)
	require.Equal(t, 403, apiErr.Code)
}

func TestTokenGrantRequired(t *testing.T) {
	s := &server{catalog: newCatalog(Services{})}
	caller := user.User{AuthMethod: user.AuthMethodToken}
	for _, operation := range []string{"blocks.create", "scopes.calcdiff", "scopes.applyplanned"} {
		_, err := s.execute(user.ContextWithUser(context.Background(), caller), ExecuteInput{
			Operation: operation, Body: map[string]any{},
		})
		require.Error(t, err)
		require.Equal(t, meta.ErrorKindAuthorization, rest.NewApiError(err).Category)
	}
}
