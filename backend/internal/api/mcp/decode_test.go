package mcp

import (
	"context"
	"encoding/json"
	"io"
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
	})
	require.NoError(t, err)
	require.Equal(t, json.Number("3"), request.Values["count"])

	_, err = decodeBody[block.BlockCreateRequest](map[string]any{"name": "missing fields"})
	require.Error(t, err)

	_, err = decodeBody[block.BlockCreateRequest](nil)
	require.ErrorIs(t, err, io.EOF)
}

func TestDecodeQueryPreservesRepeatedFilters(t *testing.T) {
	qset := decodeQuery(map[string]any{
		"scope__in": []any{1.0, "2", 1000000.0}, "owner_managed": true, "values__environment": []any{"prod", "stage"},
	}, user.User{ID: 7}, &queryparams.BlockQSet{})
	options, err := qset.QueryOptions()
	require.NoError(t, err)
	require.NotEmpty(t, options)
	require.Equal(t, []int64{1, 2, 1000000}, qset.ScopeIn)
	require.NotNil(t, qset.OwnerManaged)
	require.True(t, *qset.OwnerManaged)
}

func TestToolHandlerReturnsStructuredErrors(t *testing.T) {
	handler := toolHandler(func(context.Context, struct{}) (any, error) {
		return nil, meta.NewAuthorizationError("denied")
	})
	result, output, err := handler(context.Background(), &sdk.CallToolRequest{}, struct{}{})
	require.NoError(t, err)
	require.Nil(t, output)
	require.True(t, result.IsError)
	apiErr := result.StructuredContent.(rest.ApiError)
	require.Equal(t, 403, apiErr.Code)
}

func TestTokenGrantRequired(t *testing.T) {
	s := &server{catalog: testCatalog(t)}
	readOnly := user.User{AuthMethod: user.AuthMethodToken}
	workflows := user.User{
		AuthMethod:  user.AuthMethodToken,
		TokenGrants: user.TokenGrants{Write: true, Workflows: true},
	}
	for _, call := range []struct {
		caller    user.User
		operation string
	}{
		{readOnly, "blocks.create"}, {readOnly, "scopes.calcdiff"}, {workflows, "scopes.applyplanned"},
	} {
		_, err := s.execute(user.ContextWithUser(context.Background(), call.caller), ExecuteInput{
			Operation: call.operation, ID: new(int64(1)), Body: map[string]any{},
		})
		require.Error(t, err)
		require.Equal(t, meta.ErrorKindAuthorization, rest.NewApiError(err).Category, call.operation)
	}
}
