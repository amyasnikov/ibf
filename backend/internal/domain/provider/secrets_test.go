package provider

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func secretProvider(values string) Provider {
	return Provider{
		Values: testProviderValues(values),
		Type: ProviderType{Schema: ProviderSchema{Provider: json.RawMessage(`{
			"type": "object",
			"properties": {
				"region": {"type": "string"},
				"token": {"type": "string", "x-secret": true},
				"credentials": {
					"type": "object",
					"properties": {
						"username": {"type": "string"},
						"password": {"type": "string", "x-secret": true}
					}
				},
				"endpoints": {
					"type": "array",
					"items": {
						"type": "object",
						"properties": {
							"name": {"type": "string"},
							"key": {"type": "string", "x-secret": true}
						}
					}
				},
				"accounts": {
					"type": "object",
					"additionalProperties": {
						"type": "object",
						"properties": {
							"name": {"type": "string"},
							"token": {"type": "string", "x-secret": true}
						}
					}
				},
				"secret_object": {"type": "object", "x-secret": true},
				"secret_map": {
					"type": "object",
					"additionalProperties": {"type": "string"},
					"x-secret": true
				},
				"secret_list": {"type": "array", "x-secret": true}
			}
		}`)}},
	}
}

func TestProviderGetSafeValues(t *testing.T) {
	t.Parallel()

	original := `{
		"region":"eu-central-1",
		"token":"root-secret",
		"credentials":{"username":"alice","password":"password"},
		"endpoints":[{"name":"first","key":"one"},{"name":"second","key":"two"}],
		"accounts":{"prod":{"name":"production","token":"prod-secret"}},
		"secret_object":{"value":"hidden"},
		"secret_map":{"first":"hidden"},
		"secret_list":["one","two"]
	}`
	p := secretProvider(original)

	safe, err := p.GetSafeValues()
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"region":"eu-central-1",
		"credentials":{"username":"alice"},
		"endpoints":[{"name":"first"},{"name":"second"}],
		"accounts":{"prod":{"name":"production"}}
	}`, providerValuesJSON(safe))
	assert.JSONEq(t, original, providerValuesJSON(p.Values))
}

func TestProviderGetDefinedSecrets(t *testing.T) {
	t.Parallel()

	p := Provider{
		Values: testProviderValues(`{
			"token":"",
			"unset":null,
			"flag":false,
			"credentials":{"password":"password"},
			"endpoints":[{"key":"one"},{"key":null}],
			"accounts":{"prod":{"token":"prod-secret"}},
			"secret_object":{"value":"hidden"},
			"escaped":{"a/b~c":"hidden"},
			"tuple":[{"key":"first"},{}]
		}`),
		Type: ProviderType{Schema: ProviderSchema{Provider: json.RawMessage(`{
			"type":"object",
			"properties":{
				"token":{"x-secret":true},
				"unset":{"x-secret":true},
				"flag":{"x-secret":true},
				"credentials":{"type":"object","properties":{"password":{"x-secret":true}}},
				"endpoints":{"type":"array","items":{"type":"object","properties":{"key":{"x-secret":true}}}},
				"accounts":{"type":"object","additionalProperties":{"type":"object","properties":{
					"token":{"x-secret":true}
				}}},
				"secret_object":{"type":"object","x-secret":true},
				"escaped":{"type":"object","additionalProperties":{"x-secret":true}},
				"tuple":{"type":"array","prefixItems":[
					{"type":"object","properties":{"key":{"x-secret":true}}},
					{"type":"object","properties":{"key":{"x-secret":true}}}
				]}
			}
		}`)}},
	}

	defined, err := p.GetDefinedSecrets()
	require.NoError(t, err)
	assert.Equal(t, []string{
		"/accounts/prod/token",
		"/credentials/password",
		"/endpoints/0/key",
		"/escaped/a~1b~0c",
		"/flag",
		"/secret_object",
		"/token",
		"/tuple/0/key",
	}, defined)
}

func TestProviderGetDefinedSecretsAtRoot(t *testing.T) {
	t.Parallel()

	p := Provider{
		Values: testProviderValues(`{"token":"secret"}`),
		Type: ProviderType{Schema: ProviderSchema{
			Provider: json.RawMessage(`{"type":"object","x-secret":true}`),
		}},
	}
	defined, err := p.GetDefinedSecrets()
	require.NoError(t, err)
	assert.Equal(t, []string{""}, defined)

	p.Values = testProviderValues(`null`)
	defined, err = p.GetDefinedSecrets()
	require.NoError(t, err)
	assert.Empty(t, defined)
	assert.NotNil(t, defined)
}

func TestProviderUpdateValuesPreservesOmittedSecrets(t *testing.T) {
	t.Parallel()

	p := secretProvider(`{
		"region":"old",
		"token":"root-secret",
		"credentials":{"username":"alice","password":"password"},
		"endpoints":[{"name":"first","key":"one"},{"name":"second","key":"two"}],
		"accounts":{"prod":{"name":"production","token":"prod-secret"}},
		"secret_object":{"value":"hidden"},
		"secret_map":{"first":"hidden"},
		"secret_list":["one","two"]
	}`)

	changed, err := p.UpdateValues(testProviderValues(`{
		"region":"new",
		"credentials":{"username":"bob"},
		"endpoints":[{"name":"updated-first"},{"name":"updated-second"}],
		"accounts":{"prod":{"name":"updated-production"},"dev":{"name":"development"}}
	}`))
	require.NoError(t, err)
	assert.True(t, changed)
	assert.JSONEq(t, `{
		"region":"new",
		"token":"root-secret",
		"credentials":{"username":"bob","password":"password"},
		"endpoints":[
			{"name":"updated-first","key":"one"},
			{"name":"updated-second","key":"two"}
		],
		"accounts":{
			"prod":{"name":"updated-production","token":"prod-secret"},
			"dev":{"name":"development"}
		},
		"secret_object":{"value":"hidden"},
		"secret_map":{"first":"hidden"},
		"secret_list":["one","two"]
	}`, providerValuesJSON(p.Values))
}

func TestProviderUpdateValuesReplacesAndClearsSecrets(t *testing.T) {
	t.Parallel()

	p := secretProvider(`{
		"token":"old",
		"credentials":{"username":"alice","password":"old-password"},
		"secret_list":["old"]
	}`)

	changed, err := p.UpdateValues(testProviderValues(`{
		"token":"new",
		"credentials":{"username":"alice","password":null},
		"secret_list":null
	}`))
	require.NoError(t, err)
	assert.True(t, changed)
	assert.JSONEq(t, `{"token":"new","credentials":{"username":"alice"}}`, providerValuesJSON(p.Values))
}

func TestProviderUpdateValuesReplacesListWhenLengthChanges(t *testing.T) {
	t.Parallel()

	p := secretProvider(`{"endpoints":[{"name":"first","key":"one"},{"name":"second","key":"two"}]}`)

	changed, err := p.UpdateValues(testProviderValues(`{"endpoints":[{"name":"only"}]}`))
	require.NoError(t, err)
	assert.True(t, changed)
	assert.JSONEq(t, `{"endpoints":[{"name":"only"}]}`, providerValuesJSON(p.Values))
}

func TestProviderUpdateValuesClearingRequiredSecretFailsValidation(t *testing.T) {
	t.Parallel()

	p := secretProvider(`{"token":"old"}`)
	p.Name = "provider"
	p.Type.ID = 1
	p.Type.Schema.Provider = json.RawMessage(`{
		"type":"object",
		"properties":{"token":{"type":"string","x-secret":true}},
		"required":["token"]
	}`)

	changed, err := p.UpdateValues(testProviderValues(`{"token":null}`))
	require.NoError(t, err)
	assert.True(t, changed)
	assert.Error(t, p.Validate())
}

func TestProviderSecretMethodsRejectMalformedSchema(t *testing.T) {
	t.Parallel()

	p := secretProvider(`{}`)
	p.Type.Schema.Provider = json.RawMessage(`[]`)
	_, err := p.GetSafeValues()
	assert.ErrorContains(t, err, "expected object")
	_, err = p.GetDefinedSecrets()
	assert.ErrorContains(t, err, "expected object")
	changed, err := p.UpdateValues(map[string]any{})
	assert.ErrorContains(t, err, "expected object")
	assert.False(t, changed)
}

func TestProviderUpdateValuesWithoutSchemaReplacesDocument(t *testing.T) {
	t.Parallel()

	p := Provider{Values: testProviderValues(`{"old":true}`)}
	changed, err := p.UpdateValues(testProviderValues(`{"new":true}`))
	require.NoError(t, err)
	assert.True(t, changed)
	assert.JSONEq(t, `{"new":true}`, providerValuesJSON(p.Values))
}

const storedSecretValues = `{
	"region":"eu",
	"token":"root-secret",
	"credentials":{"username":"alice","password":"password"},
	"endpoints":[{"name":"first","key":"one"}],
	"accounts":{"prod":{"name":"production","token":"prod-secret"}},
	"secret_map":{"first":"hidden"}
}`

func TestProviderUpdateValuesReportsChange(t *testing.T) {
	t.Parallel()

	// Secrets are never shown to clients, so a request containing a secret at any depth is a change
	// even when its value equals the stored one. Without secrets only non-secret values are compared.
	tests := []struct {
		name    string
		request string
		changed bool
	}{
		{
			name: "same non-secret values, secrets omitted",
			request: `{
				"region":"eu",
				"credentials":{"username":"alice"},
				"endpoints":[{"name":"first"}],
				"accounts":{"prod":{"name":"production"}}
			}`,
			changed: false,
		},
		{
			name: "top-level value changed",
			request: `{
				"region":"us",
				"credentials":{"username":"alice"},
				"endpoints":[{"name":"first"}],
				"accounts":{"prod":{"name":"production"}}
			}`,
			changed: true,
		},
		{
			name: "nested value changed",
			request: `{
				"region":"eu",
				"credentials":{"username":"bob"},
				"endpoints":[{"name":"first"}],
				"accounts":{"prod":{"name":"production"}}
			}`,
			changed: true,
		},
		{
			name: "value omitted",
			request: `{
				"credentials":{"username":"alice"},
				"endpoints":[{"name":"first"}],
				"accounts":{"prod":{"name":"production"}}
			}`,
			changed: true,
		},
		{
			name: "list item removed",
			request: `{
				"region":"eu",
				"credentials":{"username":"alice"},
				"endpoints":[],
				"accounts":{"prod":{"name":"production"}}
			}`,
			changed: true,
		},
		{
			name: "map entry added",
			request: `{
				"region":"eu",
				"credentials":{"username":"alice"},
				"endpoints":[{"name":"first"}],
				"accounts":{"prod":{"name":"production"},"dev":{"name":"development"}}
			}`,
			changed: true,
		},
		{
			name: "top-level secret with the same value",
			request: `{
				"region":"eu",
				"token":"root-secret",
				"credentials":{"username":"alice"},
				"endpoints":[{"name":"first"}],
				"accounts":{"prod":{"name":"production"}}
			}`,
			changed: true,
		},
		{
			name: "top-level secret cleared",
			request: `{
				"region":"eu",
				"token":null,
				"credentials":{"username":"alice"},
				"endpoints":[{"name":"first"}],
				"accounts":{"prod":{"name":"production"}}
			}`,
			changed: true,
		},
		{
			name: "secret object as a whole",
			request: `{
				"region":"eu",
				"credentials":{"username":"alice"},
				"endpoints":[{"name":"first"}],
				"accounts":{"prod":{"name":"production"}},
				"secret_map":{"first":"hidden"}
			}`,
			changed: true,
		},
		{
			name: "secret inside an object",
			request: `{
				"region":"eu",
				"credentials":{"username":"alice","password":"password"},
				"endpoints":[{"name":"first"}],
				"accounts":{"prod":{"name":"production"}}
			}`,
			changed: true,
		},
		{
			name: "secret inside a list item",
			request: `{
				"region":"eu",
				"credentials":{"username":"alice"},
				"endpoints":[{"name":"first","key":"one"}],
				"accounts":{"prod":{"name":"production"}}
			}`,
			changed: true,
		},
		{
			name: "secret inside a map value",
			request: `{
				"region":"eu",
				"credentials":{"username":"alice"},
				"endpoints":[{"name":"first"}],
				"accounts":{"prod":{"name":"production","token":"prod-secret"}}
			}`,
			changed: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			p := secretProvider(storedSecretValues)
			changed, err := p.UpdateValues(testProviderValues(tt.request))
			require.NoError(t, err)
			assert.Equal(t, tt.changed, changed)
		})
	}
}

func TestProviderUpdateValuesWithoutChangeKeepsProviderValues(t *testing.T) {
	t.Parallel()

	p := secretProvider(storedSecretValues)

	changed, err := p.UpdateValues(testProviderValues(`{
		"region":"eu",
		"credentials":{"username":"alice"},
		"endpoints":[{"name":"first"}],
		"accounts":{"prod":{"name":"production"}}
	}`))
	require.NoError(t, err)
	assert.False(t, changed)
	assert.Equal(t, testProviderValues(storedSecretValues), p.Values)
}

func TestProviderUpdateValuesAppliesSecretOnlyChange(t *testing.T) {
	t.Parallel()

	p := secretProvider(storedSecretValues)

	// every non-secret value is the stored one, only secrets (nested ones included) are rotated
	changed, err := p.UpdateValues(testProviderValues(`{
		"region":"eu",
		"credentials":{"username":"alice","password":"new-password"},
		"endpoints":[{"name":"first","key":"new-key"}],
		"accounts":{"prod":{"name":"production","token":"new-prod-secret"}}
	}`))
	require.NoError(t, err)
	assert.True(t, changed)
	assert.JSONEq(t, `{
		"region":"eu",
		"token":"root-secret",
		"credentials":{"username":"alice","password":"new-password"},
		"endpoints":[{"name":"first","key":"new-key"}],
		"accounts":{"prod":{"name":"production","token":"new-prod-secret"}},
		"secret_map":{"first":"hidden"}
	}`, providerValuesJSON(p.Values))
}

func TestProviderUpdateValuesWithoutSchemaReportsChange(t *testing.T) {
	t.Parallel()

	p := Provider{Values: testProviderValues(`{"old":true}`)}

	changed, err := p.UpdateValues(testProviderValues(`{"old":true}`))
	require.NoError(t, err)
	assert.False(t, changed)

	changed, err = p.UpdateValues(testProviderValues(`{"old":false}`))
	require.NoError(t, err)
	assert.True(t, changed)
}

func TestProviderUpdateValuesDetectsSecretOverrides(t *testing.T) {
	t.Parallel()

	p := Provider{
		Values: testProviderValues(`{"credentials":{"username":"alice","password":"password"}}`),
		Type: ProviderType{
			Schema: ProviderSchema{Provider: json.RawMessage(`{
				"type":"object",
				"properties":{"credentials":{"type":"object","properties":{
					"username":{"type":"string"},"password":{"type":"string"}
				}}}
			}`)},
			SecretOverrides: []string{"/credentials/password"},
		},
	}

	changed, err := p.UpdateValues(testProviderValues(`{"credentials":{"username":"alice"}}`))
	require.NoError(t, err)
	assert.False(t, changed)

	changed, err = p.UpdateValues(testProviderValues(`{"credentials":{"username":"alice","password":"password"}}`))
	require.NoError(t, err)
	assert.True(t, changed)
}

func TestProviderSecretOverridesRedactAndPreserveValues(t *testing.T) {
	t.Parallel()

	p := Provider{
		Values: testProviderValues(`{
			"region":"old",
			"token":"root-secret",
			"credentials":{"username":"alice","password":"password"},
			"endpoints":[{"name":"first","key":"one"}],
			"accounts":{"prod":{"name":"production","token":"prod-secret"}}
		}`),
		Type: ProviderType{
			Schema: ProviderSchema{Provider: json.RawMessage(`{
				"type":"object",
				"properties":{
					"region":{"type":"string"},
					"token":{"type":"string"},
					"credentials":{"type":"object","properties":{
						"username":{"type":"string"},"password":{"type":"string"}
					}},
					"endpoints":{"type":"array","items":{"type":"object","properties":{
						"name":{"type":"string"},"key":{"type":"string"}
					}}},
					"accounts":{"type":"object","additionalProperties":{"type":"object","properties":{
						"name":{"type":"string"},"token":{"type":"string"}
					}}}
				}
			}`)},
			SecretOverrides: []string{
				"/token",
				"/credentials/password",
				"/endpoints/*/key",
				"/accounts/*/token",
			},
		},
	}

	safe, err := p.GetSafeValues()
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"region":"old",
		"credentials":{"username":"alice"},
		"endpoints":[{"name":"first"}],
		"accounts":{"prod":{"name":"production"}}
	}`, providerValuesJSON(safe))
	defined, err := p.GetDefinedSecrets()
	require.NoError(t, err)
	assert.Equal(t, []string{
		"/accounts/prod/token",
		"/credentials/password",
		"/endpoints/0/key",
		"/token",
	}, defined)

	changed, err := p.UpdateValues(testProviderValues(`{
		"region":"new",
		"credentials":{"username":"bob"},
		"endpoints":[{"name":"updated"}],
		"accounts":{"prod":{"name":"updated"}}
	}`))
	require.NoError(t, err)
	assert.True(t, changed)
	assert.JSONEq(t, `{
		"region":"new",
		"token":"root-secret",
		"credentials":{"username":"bob","password":"password"},
		"endpoints":[{"name":"updated","key":"one"}],
		"accounts":{"prod":{"name":"updated","token":"prod-secret"}}
	}`, providerValuesJSON(p.Values))
}

func TestProviderSecretValues(t *testing.T) {
	t.Parallel()

	p := secretProvider(`{
		"region":"eu",
		"token":null,
		"credentials":{"username":"admin","password":"password"},
		"endpoints":[{"name":"one","key":"first"}],
		"accounts":{"prod":{"token":"prod-secret"}}
	}`)
	values, err := p.SecretValues()
	require.NoError(t, err)
	assert.Equal(t, map[string]any{
		"/values/token":                nil,
		"/values/credentials/password": "password",
		"/values/endpoints/0/key":      "first",
		"/values/accounts/prod/token":  "prod-secret",
	}, values)

	values, err = Provider{Values: testProviderValues(`{"token":"x"}`)}.SecretValues()
	require.NoError(t, err)
	assert.Empty(t, values)
	assert.NotNil(t, values)
}

func TestProviderEffectiveValuesAndMetadata(t *testing.T) {
	t.Parallel()

	p := secretProvider(`{
		"token":"local-secret",
		"credentials":{"username":"local"},
		"accounts":{"local":{"token":"local-account-secret"}}
	}`)
	p.Type.DefaultValues = testProviderValues(`{
		"region":"eu-central-1",
		"token":"default-secret",
		"credentials":{"username":"admin","password":"default-password"},
		"endpoints":[{"name":"default","key":"default-key"}],
		"accounts":{"default":{"token":"default-account-secret"}},
		"secret_object":{"hidden":true}
	}`)

	safe, err := p.GetSafeEffectiveValues()
	require.NoError(t, err)
	assert.Equal(t, map[string]any{
		"region":      "eu-central-1",
		"credentials": map[string]any{"username": "local"},
		"endpoints":   []any{map[string]any{"name": "default"}},
		"accounts":    map[string]any{"local": map[string]any{}},
	}, safe)
	metadata, err := p.EffectiveValueMeta()
	require.NoError(t, err)
	assert.Equal(t, map[string]ValueMeta{
		"/region":               {Source: ProviderTypeValueSource},
		"/endpoints":            {Source: ProviderTypeValueSource},
		"/endpoints/0/key":      {Secret: true, Source: ProviderTypeValueSource},
		"/token":                {Secret: true},
		"/accounts/local/token": {Secret: true},
		"/secret_object":        {Secret: true, Source: ProviderTypeValueSource},
	}, metadata)
	assert.NotContains(t, metadata, "/credentials")
	assert.NotContains(t, metadata, "/credentials/password")
	assert.NotContains(t, metadata, "/accounts/default/token")
}

func TestProviderMetadataOmitsUndefinedSecrets(t *testing.T) {
	t.Parallel()

	p := secretProvider(`{"token":null,"credentials":{}}`)
	safe, err := p.GetSafeEffectiveValues()
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"credentials": map[string]any{}}, safe)
	metadata, err := p.EffectiveValueMeta()
	require.NoError(t, err)
	assert.Empty(t, metadata)
}

func TestProviderTypeDefaultMetadataAndSecretUpdates(t *testing.T) {
	t.Parallel()

	pt := secretProvider(`{}`).Type
	pt.DefaultValues = testProviderValues(`{
		"region":"eu-central-1",
		"token":"old",
		"credentials":{"username":"admin","password":"old-password"},
		"endpoints":[{"name":"one","key":"old-key"}],
		"secret_object":{"hidden":true}
	}`)
	safe, err := pt.GetSafeDefaultValues()
	require.NoError(t, err)
	assert.Equal(t, map[string]any{
		"region":      "eu-central-1",
		"credentials": map[string]any{"username": "admin"},
		"endpoints":   []any{map[string]any{"name": "one"}},
	}, safe)
	metadata, err := pt.DefaultValueMeta()
	require.NoError(t, err)
	assert.Equal(t, map[string]ValueMeta{
		"/token":                {Secret: true},
		"/credentials/password": {Secret: true},
		"/endpoints/0/key":      {Secret: true},
		"/secret_object":        {Secret: true},
	}, metadata)

	err = pt.UpdateDefaultValues(testProviderValues(`{
		"region":"eu-central-1",
		"credentials":{"username":"admin"},
		"endpoints":[{"name":"one"}],
		"secret_object":null
	}`))
	require.NoError(t, err)
	assert.Equal(t, "old", pt.DefaultValues["token"])
	assert.Equal(t, "old-password", pt.DefaultValues["credentials"].(map[string]any)["password"])
	assert.Equal(t, "old-key", pt.DefaultValues["endpoints"].([]any)[0].(map[string]any)["key"])
	assert.NotContains(t, pt.DefaultValues, "secret_object")

	require.NoError(t, pt.UpdateDefaultValues(map[string]any{"token": "new"}))
	assert.Equal(t, "new", pt.DefaultValues["token"])
	require.NoError(t, pt.UpdateDefaultValues(map[string]any{"token": nil}))
	assert.NotContains(t, pt.DefaultValues, "token")
}

func TestProviderTypeSnapshotOmitsDefaultSecrets(t *testing.T) {
	t.Parallel()

	pt := secretProvider(`{}`).Type
	pt.DefaultValues = map[string]any{"region": "eu", "token": "hidden"}
	snapshot, err := pt.Snapshot()
	require.NoError(t, err)
	encoded, err := json.Marshal(snapshot)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"name":"","link":"","version":"","secret_overrides":null,
		"default_values":{"region":"eu"}
	}`, string(encoded))
	secrets, err := pt.SecretValues()
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"/default_values/token": "hidden"}, secrets)
}
