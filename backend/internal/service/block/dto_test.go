package block

import (
	"encoding/json"
	"testing"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBlockTemplateCreateRequestUnmarshalDefaultsMissingFormFields(t *testing.T) {
	t.Parallel()

	var request BlockTemplateCreateRequest
	err := json.Unmarshal([]byte(`{
		"name": "network",
		"iac": {"data_source": 1, "path": "modules/network"}
	}`), &request)

	require.NoError(t, err)
	assert.Empty(t, request.FormFields)
	assert.NotNil(t, request.FormFields)
}

func TestBlockTemplateUpdateRequestTracksFormFieldsPresence(t *testing.T) {
	t.Parallel()

	var absent BlockTemplateUpdateRequest
	err := json.Unmarshal([]byte(`{"name": "network"}`), &absent)
	require.NoError(t, err)
	assert.Nil(t, absent.FormFields)

	var empty BlockTemplateUpdateRequest
	err = json.Unmarshal([]byte(`{"form_fields": []}`), &empty)
	require.NoError(t, err)
	assert.NotNil(t, empty.FormFields)
	assert.Empty(t, *empty.FormFields)
}

func TestBlockTemplateRequestsRejectInvalidFormFields(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		payload string
		target  any
	}{
		{
			name: "create null",
			payload: `{
				"name": "network",
				"form_fields": null,
				"iac": {"data_source": 1, "path": "modules/network"}
			}`,
			target: &BlockTemplateCreateRequest{},
		},
		{
			name: "create empty string",
			payload: `{
				"name": "network",
				"form_fields": "",
				"iac": {"data_source": 1, "path": "modules/network"}
			}`,
			target: &BlockTemplateCreateRequest{},
		},
		{
			name:    "update null",
			payload: `{"form_fields": null}`,
			target:  &BlockTemplateUpdateRequest{},
		},
		{
			name:    "update empty string",
			payload: `{"form_fields": ""}`,
			target:  &BlockTemplateUpdateRequest{},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			err := json.Unmarshal([]byte(test.payload), test.target)

			require.Error(t, err)
			meta.AssertValidationErrorContains(
				t,
				err,
				"form_fields: invalid schema",
				"$: must be a JSON array",
			)
		})
	}
}

func TestBlockCreateRequestUnmarshalPreservesValueNumbers(t *testing.T) {
	t.Parallel()

	var request BlockCreateRequest
	err := json.Unmarshal([]byte(`{
		"name": "router_01",
		"block_template": 9,
		"values": {"provider": 42, "cidr": "10.0.0.0/24"}
	}`), &request)

	require.NoError(t, err)
	assert.Equal(t, "router_01", request.Name)
	assert.Equal(t, int64(9), request.BlockTemplateID)
	assert.IsType(t, json.Number(""), request.Values["provider"])
	assert.Equal(t, json.Number("42"), request.Values["provider"])
}

func TestBlockUpdateRequestTracksValuesPresence(t *testing.T) {
	t.Parallel()

	var absent BlockUpdateRequest
	err := json.Unmarshal([]byte(`{"name": "router_01"}`), &absent)
	require.NoError(t, err)
	assert.Nil(t, absent.Values)

	var empty BlockUpdateRequest
	err = json.Unmarshal([]byte(`{"values": {}}`), &empty)
	require.NoError(t, err)
	require.NotNil(t, empty.Values)
	assert.Empty(t, *empty.Values)
}

func TestBlockRequestsRejectInvalidValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		payload string
		target  any
	}{
		{
			name:    "create null",
			payload: `{"name": "router_01", "block_template": 9, "values": null}`,
			target:  &BlockCreateRequest{},
		},
		{
			name:    "create array",
			payload: `{"name": "router_01", "block_template": 9, "values": []}`,
			target:  &BlockCreateRequest{},
		},
		{
			name:    "update null",
			payload: `{"values": null}`,
			target:  &BlockUpdateRequest{},
		},
		{
			name:    "update string",
			payload: `{"values": ""}`,
			target:  &BlockUpdateRequest{},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			err := json.Unmarshal([]byte(test.payload), test.target)

			require.Error(t, err)
			meta.AssertValidationErrorContains(t, err, "values: invalid schema", "$: must be a JSON object")
		})
	}
}
