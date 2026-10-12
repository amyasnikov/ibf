package utils

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateAgainstSchema_success(t *testing.T) {
	schema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"name": { "type": "string" }
		},
		"required": ["name"]
	}`)
	data := json.RawMessage(`{"name": "ok"}`)

	got, err := ValidateAgainstSchema(schema, data)
	require.NoError(t, err)
	require.Nil(t, got)
}

func TestValidateAgainstSchema_validationErrors(t *testing.T) {
	schema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"name": { "type": "string" }
		},
		"required": ["name"]
	}`)

	t.Run("missing required field", func(t *testing.T) {
		data := json.RawMessage(`{}`)
		got, err := ValidateAgainstSchema(schema, data)
		require.NoError(t, err)
		require.NotEmpty(t, got)
		var found bool
		for _, e := range got {
			msg := strings.ToLower(e.Message)
			if e.Path() == "$" && (strings.Contains(msg, "name") || strings.Contains(msg, "required")) {
				found = true
				break
			}
		}
		assert.True(t, found, "expected a schema error about missing required name, got %#v", got)
	})

	t.Run("wrong type", func(t *testing.T) {
		data := json.RawMessage(`{"name": 1}`)
		got, err := ValidateAgainstSchema(schema, data)
		require.NoError(t, err)
		require.NotEmpty(t, got)
		var pathMatch bool
		for _, e := range got {
			if e.Path() == "$.name" {
				pathMatch = true
				break
			}
		}
		assert.True(t, pathMatch, "expected an error at /name, got %#v", got)
	})
}

func TestValidateAgainstSchema_escapedJSONPointer(t *testing.T) {
	schema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"a/b": { "type": "string" }
		}
	}`)
	data := json.RawMessage(`{"a/b": 1}`)

	got, err := ValidateAgainstSchema(schema, data)
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, `$["a/b"]`, got[0].Path())
}

func TestValidateAgainstSchema_invalidSchemaJSON(t *testing.T) {
	schema := json.RawMessage(`not json`)
	data := json.RawMessage(`{}`)

	got, err := ValidateAgainstSchema(schema, data)
	assert.Error(t, err)
	assert.Nil(t, got)
}

func TestValidateAgainstSchema_invalidSchemaDocument(t *testing.T) {
	// Valid JSON but fails JSON Schema meta-validation (type must be string or array).
	schema := json.RawMessage(`{"type": 123}`)
	data := json.RawMessage(`{}`)

	got, err := ValidateAgainstSchema(schema, data)
	assert.Error(t, err)
	assert.Nil(t, got)
}

func TestValidateAgainstSchema_invalidDataJSON(t *testing.T) {
	schema := json.RawMessage(`{"type": "object"}`)
	data := json.RawMessage(`{`)

	got, err := ValidateAgainstSchema(schema, data)
	assert.Error(t, err)
	assert.Nil(t, got)
}

func TestValidateAgainstSchema_emptyData(t *testing.T) {
	schema := json.RawMessage(`{"type": "object"}`)
	data := json.RawMessage(``)

	got, err := ValidateAgainstSchema(schema, data)
	assert.Error(t, err)
	assert.Nil(t, got)
}
