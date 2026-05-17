package block

import (
	"encoding/json"
	"testing"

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
			assert.ErrorContains(t, err, "form_fields: invalid schema")
			assert.ErrorContains(t, err, "$: must be a JSON array")
		})
	}
}
