package provider

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProviderRequestsDecodeValueObjects(t *testing.T) {
	t.Parallel()

	var create ProviderCreateRequest
	require.NoError(t, json.Unmarshal([]byte(`{
		"name":"aws","provider_type":1,"values":{"count":9007199254740993}
	}`), &create))
	assert.Equal(t, json.Number("9007199254740993"), create.Values["count"])

	var update ProviderUpdateRequest
	require.NoError(t, json.Unmarshal([]byte(`{"values":{}}`), &update))
	require.NotNil(t, update.Values)
	assert.Empty(t, *update.Values)
	require.NoError(t, json.Unmarshal([]byte(`{}`), &update))
	assert.Nil(t, update.Values)
}

func TestProviderRequestsRejectNonObjectValues(t *testing.T) {
	t.Parallel()

	for _, value := range []string{`null`, `[]`, `"value"`, `1`, `true`} {
		var create ProviderCreateRequest
		err := json.Unmarshal([]byte(`{"values":`+value+`}`), &create)
		assert.ErrorContains(t, err, "values must be a JSON object")
		var typeErr *json.UnmarshalTypeError
		assert.ErrorAs(t, err, &typeErr)

		var update ProviderTypeUpdateRequest
		err = json.Unmarshal([]byte(`{"default_values":`+value+`}`), &update)
		assert.ErrorContains(t, err, "default_values must be a JSON object")
		assert.ErrorAs(t, err, &typeErr)
	}
}

func TestProviderTypeUpdateDecodesDefaultValues(t *testing.T) {
	t.Parallel()

	var update ProviderTypeUpdateRequest
	require.NoError(t, json.Unmarshal([]byte(`{"default_values":{"count":1}}`), &update))
	require.NotNil(t, update.DefaultValues)
	assert.Equal(t, json.Number("1"), (*update.DefaultValues)["count"])
}
