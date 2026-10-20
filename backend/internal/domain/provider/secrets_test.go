package provider

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func secretProvider(values string) Provider {
	return Provider{
		Values: json.RawMessage(values),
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
	}`, string(safe))
	assert.JSONEq(t, original, string(p.Values))
}

func TestProviderGetDefinedSecrets(t *testing.T) {
	t.Parallel()

	p := Provider{
		Values: json.RawMessage(`{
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
		Values: json.RawMessage(`{"token":"secret"}`),
		Type: ProviderType{Schema: ProviderSchema{
			Provider: json.RawMessage(`{"type":"object","x-secret":true}`),
		}},
	}
	defined, err := p.GetDefinedSecrets()
	require.NoError(t, err)
	assert.Equal(t, []string{""}, defined)

	p.Values = json.RawMessage(`null`)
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

	err := p.UpdateValues(json.RawMessage(`{
		"region":"new",
		"credentials":{"username":"bob"},
		"endpoints":[{"name":"updated-first"},{"name":"updated-second"}],
		"accounts":{"prod":{"name":"updated-production"},"dev":{"name":"development"}}
	}`))
	require.NoError(t, err)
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
	}`, string(p.Values))
}

func TestProviderUpdateValuesReplacesAndClearsSecrets(t *testing.T) {
	t.Parallel()

	p := secretProvider(`{
		"token":"old",
		"credentials":{"username":"alice","password":"old-password"},
		"secret_list":["old"]
	}`)

	err := p.UpdateValues(json.RawMessage(`{
		"token":"new",
		"credentials":{"username":"alice","password":null},
		"secret_list":null
	}`))
	require.NoError(t, err)
	assert.JSONEq(t, `{"token":"new","credentials":{"username":"alice"}}`, string(p.Values))
}

func TestProviderUpdateValuesReplacesListWhenLengthChanges(t *testing.T) {
	t.Parallel()

	p := secretProvider(`{"endpoints":[{"name":"first","key":"one"},{"name":"second","key":"two"}]}`)

	err := p.UpdateValues(json.RawMessage(`{"endpoints":[{"name":"only"}]}`))
	require.NoError(t, err)
	assert.JSONEq(t, `{"endpoints":[{"name":"only"}]}`, string(p.Values))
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

	require.NoError(t, p.UpdateValues(json.RawMessage(`{"token":null}`)))
	assert.Error(t, p.Validate())
}

func TestProviderSecretMethodsRejectMalformedDocuments(t *testing.T) {
	t.Parallel()

	p := secretProvider(`not-json`)
	_, err := p.GetSafeValues()
	assert.ErrorContains(t, err, "decode provider values")
	_, err = p.GetDefinedSecrets()
	assert.ErrorContains(t, err, "decode provider values")

	p = secretProvider(`{}`)
	err = p.UpdateValues(json.RawMessage(`not-json`))
	assert.ErrorContains(t, err, "decode new provider values")

	p.Type.Schema.Provider = json.RawMessage(`[]`)
	_, err = p.GetSafeValues()
	assert.ErrorContains(t, err, "expected object")
}

func TestProviderUpdateValuesWithoutSchemaReplacesDocument(t *testing.T) {
	t.Parallel()

	p := Provider{Values: json.RawMessage(`{"old":true}`)}
	require.NoError(t, p.UpdateValues(json.RawMessage(`{"new":true}`)))
	assert.JSONEq(t, `{"new":true}`, string(p.Values))
}

func TestProviderSecretOverridesRedactAndPreserveValues(t *testing.T) {
	t.Parallel()

	p := Provider{
		Values: json.RawMessage(`{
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
	}`, string(safe))
	defined, err := p.GetDefinedSecrets()
	require.NoError(t, err)
	assert.Equal(t, []string{
		"/accounts/prod/token",
		"/credentials/password",
		"/endpoints/0/key",
		"/token",
	}, defined)

	require.NoError(t, p.UpdateValues(json.RawMessage(`{
		"region":"new",
		"credentials":{"username":"bob"},
		"endpoints":[{"name":"updated"}],
		"accounts":{"prod":{"name":"updated"}}
	}`)))
	assert.JSONEq(t, `{
		"region":"new",
		"token":"root-secret",
		"credentials":{"username":"bob","password":"password"},
		"endpoints":[{"name":"updated","key":"one"}],
		"accounts":{"prod":{"name":"updated","token":"prod-secret"}}
	}`, string(p.Values))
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

	values, err = Provider{Values: json.RawMessage(`{"token":"x"}`)}.SecretValues()
	require.NoError(t, err)
	assert.Empty(t, values)
	assert.NotNil(t, values)
}
