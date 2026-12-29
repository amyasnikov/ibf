package datasource

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amyasnikov/ibf/internal/domain/meta"
)

func validRESTTypeValues() map[string]any {
	return map[string]any{
		"base_url": "https://netbox.example.com/api/",
		"headers": []any{
			map[string]any{"name": "Authorization", "value": "Token secret", "secret": true},
			map[string]any{"name": "Accept", "value": "application/json"},
		},
		"endpoints": []any{
			map[string]any{
				"path": "dcim/devices/?limit=100",
				"file": "netbox/devices.json",
				"jq":   ".results",
				"pagination": map[string]any{
					"query_param": "offset", "start_from": json.Number("0"), "increment_by": json.Number("100"),
				},
			},
		},
	}
}

func validGenericRESTDataSource() GenericDataSource {
	return GenericDataSource{ID: 1, Name: "netbox", Type: DataSourceTypeREST, TypeValues: validRESTTypeValues()}
}

func TestParseDataSourceTypeREST(t *testing.T) {
	t.Parallel()
	parsed, err := ParseDataSourceType("rest")
	require.NoError(t, err)
	assert.Equal(t, DataSourceTypeREST, parsed)
	assert.True(t, validGenericRESTDataSource().IsSyncable())
}

func TestGenericDataSourceValidateREST(t *testing.T) {
	t.Parallel()
	ds := validGenericRESTDataSource()
	require.NoError(t, ds.Validate())

	rest, err := ds.AsRESTDataSource()
	require.NoError(t, err)
	assert.Equal(t, "https://netbox.example.com/api/", rest.BaseURL)
	assert.Equal(t, DefaultRESTMaxParallel, rest.MaxParallel)
	assert.Equal(t, []RESTHeader{
		{Name: "Authorization", Value: "Token secret", Secret: true},
		{Name: "Accept", Value: "application/json"},
	}, rest.Headers)
	require.Len(t, rest.Endpoints, 1)
	assert.Equal(t, RESTPagination{QueryParam: "offset", StartFrom: 0, IncrementBy: 100}, *rest.Endpoints[0].Pagination)

	values := ds.TypeValues
	assert.Equal(t, json.Number("5"), values["max_parallel"])
	headers := values["headers"].([]any)
	assert.Equal(t, false, headers[1].(map[string]any)["secret"])
	assert.Equal(
		t,
		json.Number("0"),
		values["endpoints"].([]any)[0].(map[string]any)["pagination"].(map[string]any)["start_from"],
	)
}

func TestGenericDataSourceValidateRESTMaxParallel(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		value any
		want  string
	}{
		{name: "minimum", value: json.Number("1")},
		{name: "zero", value: json.Number("0"), want: "at least 1"},
		{name: "negative", value: json.Number("-1"), want: "at least 1"},
		{name: "fractional", value: json.Number("1.5"), want: "integer"},
		{name: "string", value: "5", want: "integer"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			ds := validGenericRESTDataSource()
			ds.TypeValues["max_parallel"] = test.value
			err := ds.Validate()
			if test.want == "" {
				require.NoError(t, err)
				assert.Equal(t, json.Number("1"), ds.TypeValues["max_parallel"])
				return
			}
			meta.AssertValidationErrorContains(t, err, "type_values.max_parallel")
			meta.AssertValidationErrorContains(t, err, test.want)
		})
	}
}

func TestGenericDataSourceValidateRESTEmptyEndpoints(t *testing.T) {
	t.Parallel()
	ds := validGenericRESTDataSource()
	ds.TypeValues["headers"] = []any{}
	ds.TypeValues["endpoints"] = []any{}
	require.NoError(t, ds.Validate())
	assert.NotNil(t, ds.TypeValues["headers"])
	assert.NotNil(t, ds.TypeValues["endpoints"])
}

func TestGenericDataSourceValidateRESTURLs(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		field string
		value string
	}{
		{name: "empty base URL", field: "base_url", value: ""},
		{name: "relative base URL", field: "base_url", value: "example.com"},
		{name: "missing base host", field: "base_url", value: "https:///api"},
		{name: "non HTTP base URL", field: "base_url", value: "ftp://example.com"},
		{name: "malformed base URL", field: "base_url", value: "https://example.com/%zz"},
		{name: "absolute endpoint", field: "path", value: "https://other.example.com/api"},
		{name: "endpoint host", field: "path", value: "//other.example.com/api"},
		{name: "malformed endpoint", field: "path", value: "/%zz"},
		{name: "empty endpoint", field: "path", value: ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			ds := validGenericRESTDataSource()
			wantField := "type_values.base_url"
			if test.field == "base_url" {
				ds.TypeValues["base_url"] = test.value
			} else {
				ds.TypeValues["endpoints"].([]any)[0].(map[string]any)["path"] = test.value
				wantField = "type_values.endpoints[0].path"
			}
			meta.AssertValidationErrorContains(t, ds.Validate(), wantField)
		})
	}
}

func TestGenericDataSourceValidateRESTFiles(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		files []string
		want  string
	}{
		{name: "absolute", files: []string{"/tmp/devices.json"}, want: "relative"},
		{name: "escaping", files: []string{"../devices.json"}, want: "stay within"},
		{name: "current directory", files: []string{"."}, want: "current directory"},
		{
			name:  "normalized duplicate",
			files: []string{"netbox/devices.json", "netbox/nested/../devices.json"},
			want:  "duplicates normalized",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			ds := validGenericRESTDataSource()
			endpoints := ds.TypeValues["endpoints"].([]any)
			endpoints[0].(map[string]any)["file"] = test.files[0]
			if len(test.files) == 2 {
				endpoints = append(endpoints, map[string]any{"path": "/sites/", "file": test.files[1]})
				ds.TypeValues["endpoints"] = endpoints
			}
			meta.AssertValidationErrorContains(t, ds.Validate(), test.want)
		})
	}
}

func TestGenericDataSourceValidateRESTNormalizesFile(t *testing.T) {
	t.Parallel()
	ds := validGenericRESTDataSource()
	ds.TypeValues["endpoints"].([]any)[0].(map[string]any)["file"] = "netbox/nested/../devices.json"
	require.NoError(t, ds.Validate())
	file := ds.TypeValues["endpoints"].([]any)[0].(map[string]any)["file"]
	assert.Equal(t, "netbox/devices.json", file)
}

func TestGenericDataSourceValidateRESTHeaders(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		headers any
		want    string
	}{
		{name: "not array", headers: "Authorization", want: "must be an array"},
		{name: "item not object", headers: []any{"Authorization"}, want: "headers[0]"},
		{name: "missing name", headers: []any{map[string]any{"value": "b"}}, want: "name"},
		{name: "empty name", headers: []any{map[string]any{"name": "", "value": "b"}}, want: "name"},
		{name: "non-string name", headers: []any{map[string]any{"name": 1, "value": "b"}}, want: "must be a string"},
		{name: "missing value", headers: []any{map[string]any{"name": "A"}}, want: "value"},
		{name: "non-string value", headers: []any{map[string]any{"name": "A", "value": 1}}, want: "value"},
		{
			name:    "non-boolean secret",
			headers: []any{map[string]any{"name": "A", "value": "b", "secret": "yes"}},
			want:    "secret",
		},
		{name: "case insensitive duplicate", headers: []any{
			map[string]any{"name": "Authorization", "value": "one"},
			map[string]any{"name": "authorization", "value": "two"},
		}, want: "unique case-insensitively"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			ds := validGenericRESTDataSource()
			ds.TypeValues["headers"] = test.headers
			meta.AssertValidationErrorContains(t, ds.Validate(), test.want)
		})
	}
}

func TestGenericDataSourceUpdateTypeValuesMergesRESTHeaders(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		headers    []any
		wantSecret string
		wantErr    string
	}{
		{
			name: "retain existing secret case-insensitively",
			headers: []any{
				map[string]any{"name": "authorization", "secret": true},
				map[string]any{"name": "Accept", "value": "application/yaml"},
			},
			wantSecret: "Token secret",
		},
		{
			name: "explicit empty secret",
			headers: []any{
				map[string]any{"name": "Authorization", "value": "", "secret": true},
			},
			wantSecret: "",
		},
		{
			name: "explicit null secret",
			headers: []any{
				map[string]any{"name": "Authorization", "value": nil, "secret": true},
			},
			wantErr: "headers[0].value",
		},
		{
			name:    "new secret without value",
			headers: []any{map[string]any{"name": "X-New", "secret": true}},
			wantErr: "headers[0].value",
		},
		{
			name:    "non-secret without value",
			headers: []any{map[string]any{"name": "X-New"}},
			wantErr: "headers[0].value",
		},
		{
			name:    "existing non-secret cannot become secret without value",
			headers: []any{map[string]any{"name": "Accept", "secret": true}},
			wantErr: "headers[0].value",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			ds := validGenericRESTDataSource()
			changed, err := ds.UpdateTypeValues(map[string]any{"headers": test.headers})
			if test.wantErr != "" {
				meta.AssertValidationErrorContains(t, err, test.wantErr)
				return
			}
			require.NoError(t, err)
			assert.True(t, changed)
			headers := ds.TypeValues["headers"].([]any)
			assert.Equal(t, test.wantSecret, headers[0].(map[string]any)["value"])
		})
	}
}

func TestGenericDataSourceUpdateTypeValuesRESTChangeDetection(t *testing.T) {
	t.Parallel()
	unchangedHeaders := []any{
		map[string]any{"name": "Authorization", "secret": true},
		map[string]any{"name": "Accept", "value": "application/json"},
	}
	explicitSecretHeaders := []any{
		map[string]any{"name": "Authorization", "value": "Token secret", "secret": true},
		map[string]any{"name": "Accept", "value": "application/json"},
	}
	tests := []struct {
		name    string
		updates map[string]any
		want    bool
	}{
		{name: "same base URL", updates: map[string]any{"base_url": "https://netbox.example.com/api/"}, want: false},
		{name: "same max parallel", updates: map[string]any{"max_parallel": json.Number("5")}, want: false},
		{
			name:    "unchanged headers with retained secret",
			updates: map[string]any{"headers": unchangedHeaders},
			want:    false,
		},
		{name: "explicit same secret", updates: map[string]any{"headers": explicitSecretHeaders}, want: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			ds := validGenericRESTDataSource()
			changed, err := ds.UpdateTypeValues(test.updates)
			require.NoError(t, err)
			assert.Equal(t, test.want, changed)
		})
	}
}

func TestGenericDataSourceValidateRESTEndpointFields(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		mutate func(map[string]any)
		want   string
	}{
		{name: "missing file", mutate: func(e map[string]any) { delete(e, "file") }, want: "file"},
		{name: "non-string file", mutate: func(e map[string]any) { e["file"] = 1 }, want: "file"},
		{name: "non-string JQ", mutate: func(e map[string]any) { e["jq"] = 1 }, want: "jq"},
		{name: "invalid JQ", mutate: func(e map[string]any) { e["jq"] = ".results[" }, want: "invalid JQ"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			ds := validGenericRESTDataSource()
			test.mutate(ds.TypeValues["endpoints"].([]any)[0].(map[string]any))
			meta.AssertValidationErrorContains(t, ds.Validate(), test.want)
		})
	}
}

func TestGenericDataSourceValidateRESTDropsUnknownFields(t *testing.T) {
	t.Parallel()
	ds := validGenericRESTDataSource()
	ds.TypeValues["unknown"] = "drop"
	header := ds.TypeValues["headers"].([]any)[0].(map[string]any)
	header["unknown"] = "drop"
	endpoint := ds.TypeValues["endpoints"].([]any)[0].(map[string]any)
	endpoint["unknown"] = "drop"
	pagination := endpoint["pagination"].(map[string]any)
	pagination["unknown"] = "drop"

	require.NoError(t, ds.Validate())
	assert.NotContains(t, ds.TypeValues, "unknown")
	headers := ds.TypeValues["headers"].([]any)
	assert.NotContains(t, headers[0].(map[string]any), "unknown")
	endpoints := ds.TypeValues["endpoints"].([]any)
	assert.NotContains(t, endpoints[0].(map[string]any), "unknown")
	pagination = endpoints[0].(map[string]any)["pagination"].(map[string]any)
	assert.NotContains(t, pagination, "unknown")
}

func TestGenericDataSourceRESTDecodeErrorField(t *testing.T) {
	t.Parallel()
	ds := validGenericRESTDataSource()
	pagination := ds.TypeValues["endpoints"].([]any)[0].(map[string]any)["pagination"]
	pagination.(map[string]any)["increment_by"] = "100"

	validationErr, ok := errors.AsType[meta.EntityValidationError](ds.Validate())
	require.True(t, ok)
	assert.Equal(t, []meta.FieldError{
		meta.NewFieldError("type_values.endpoints[0].pagination.increment_by", "must be an integer"),
	}, validationErr.FieldErrors)
}

func TestGenericDataSourceValidateRESTPagination(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		mutate func(map[string]any)
		want   string
	}{
		{name: "not object", mutate: func(p map[string]any) {}, want: ""},
		{name: "missing query param", mutate: func(p map[string]any) { delete(p, "query_param") }, want: "query_param"},
		{name: "empty query param", mutate: func(p map[string]any) { p["query_param"] = "" }, want: "query_param"},
		{name: "non-string query param", mutate: func(p map[string]any) { p["query_param"] = 1 }, want: "query_param"},
		{name: "missing start", mutate: func(p map[string]any) { delete(p, "start_from") }, want: "start_from"},
		{
			name:   "negative start",
			mutate: func(p map[string]any) { p["start_from"] = json.Number("-1") },
			want:   "must be 0 or 1",
		},
		{
			name:   "start above one",
			mutate: func(p map[string]any) { p["start_from"] = json.Number("2") },
			want:   "must be 0 or 1",
		},
		{
			name:   "fractional start",
			mutate: func(p map[string]any) { p["start_from"] = json.Number("1.5") },
			want:   "integer",
		},
		{name: "missing increment", mutate: func(p map[string]any) { delete(p, "increment_by") }, want: "increment_by"},
		{
			name:   "zero increment",
			mutate: func(p map[string]any) { p["increment_by"] = json.Number("0") },
			want:   "positive integer",
		},
		{
			name:   "negative increment",
			mutate: func(p map[string]any) { p["increment_by"] = json.Number("-1") },
			want:   "positive integer",
		},
		{
			name:   "fractional increment",
			mutate: func(p map[string]any) { p["increment_by"] = json.Number("1.5") },
			want:   "integer",
		},
		{
			name:   "string increment",
			mutate: func(p map[string]any) { p["increment_by"] = "100" },
			want:   "integer",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			ds := validGenericRESTDataSource()
			pagination := ds.TypeValues["endpoints"].([]any)[0].(map[string]any)["pagination"]
			if test.name == "not object" {
				ds.TypeValues["endpoints"].([]any)[0].(map[string]any)["pagination"] = "page"
				meta.AssertValidationErrorContains(t, ds.Validate(), "endpoints[0].pagination")
				return
			}
			test.mutate(pagination.(map[string]any))
			meta.AssertValidationErrorContains(t, ds.Validate(), test.want)
		})
	}
}

func TestGenericDataSourceValidateRESTPaginationFromRepositoryJSON(t *testing.T) {
	t.Parallel()
	data, err := json.Marshal(validRESTTypeValues())
	require.NoError(t, err)
	var values map[string]any
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&values))
	ds := GenericDataSource{Name: "netbox", Type: DataSourceTypeREST, TypeValues: values}
	assert.NoError(t, ds.Validate())
}

func TestGenericDataSourceRESTRedactsHeadersIndependently(t *testing.T) {
	t.Parallel()
	ds := validGenericRESTDataSource()
	public, err := ds.PublicTypeValues()
	require.NoError(t, err)
	headers := public["headers"].([]any)
	assert.NotContains(t, headers[0], "value")
	assert.Equal(t, "application/json", headers[1].(map[string]any)["value"])
	assert.Equal(t, "Token secret", ds.TypeValues["headers"].([]any)[0].(map[string]any)["value"])

	secrets, err := ds.SecretValues()
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"/type_values/headers/0/value": "Token secret"}, secrets)
	snapshot, err := ds.Snapshot()
	require.NoError(t, err)
	data, err := json.Marshal(snapshot)
	require.NoError(t, err)
	assert.NotContains(t, string(data), "Token secret")
	assert.Contains(t, string(data), "application/json")
}
