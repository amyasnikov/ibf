package provider

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProviderTypeEffectiveSchemaAppliesSecretOverrides(t *testing.T) {
	t.Parallel()

	raw := json.RawMessage(`{
		"type":"object",
		"properties":{
			"native":{"type":"string","x-secret":true},
			"secret_key":{"type":"string"},
			"credentials":{"type":"object","properties":{"password":{"type":"string"}}},
			"roles":{"type":"array","items":{"type":"object","properties":{"external_id":{"type":"string"}}}},
			"accounts":{"type":"object","additionalProperties":{"type":"object","properties":{"token":{"type":"string"}}}},
			"tuple":{"type":"array","prefixItems":[
				{"type":"object","properties":{"key":{"type":"string"}}},
				{"type":"object","properties":{"key":{"type":"string"}}}
			]},
			"a/b":{"type":"object","properties":{"~key":{"type":"string"}}}
		}
	}`)
	pt := ProviderType{
		Schema: ProviderSchema{Provider: raw},
		SecretOverrides: []string{
			"/secret_key",
			"/credentials/password",
			"/roles/*/external_id",
			"/accounts/*/token",
			"/tuple/*/key",
			"/a~1b/~0key",
			"/missing",
		},
	}

	effective, err := pt.EffectiveSchema()
	require.NoError(t, err)
	var schema map[string]any
	require.NoError(t, json.Unmarshal(effective.Provider, &schema))
	assert.True(t, schemaSecretAt(schema, "native"))
	assert.True(t, schemaSecretAt(schema, "secret_key"))
	assert.True(t, schemaSecretAt(schema, "credentials", "password"))
	assert.True(t, schemaSecretAt(schema, "roles", "items", "external_id"))
	assert.True(t, schemaSecretAt(schema, "accounts", "additionalProperties", "token"))
	assert.True(t, schemaSecretAt(schema, "tuple", "prefixItems", "0", "key"))
	assert.True(t, schemaSecretAt(schema, "tuple", "prefixItems", "1", "key"))
	assert.True(t, schemaSecretAt(schema, "a/b", "~key"))
	assert.NotContains(t, string(raw), `"secret_key":{"type":"string","x-secret":true}`)
}

func schemaSecretAt(schema map[string]any, path ...string) bool {
	current := any(schema)
	for _, token := range path {
		switch typed := current.(type) {
		case map[string]any:
			if token != "items" && token != "additionalProperties" && token != "prefixItems" {
				properties, _ := typed["properties"].(map[string]any)
				current = properties[token]
			} else {
				current = typed[token]
			}
		case []any:
			if token == "0" {
				current = typed[0]
			} else {
				current = typed[1]
			}
		}
	}
	node, _ := current.(map[string]any)
	secret, _ := node[SecretSchemaAttribute].(bool)
	return secret
}
