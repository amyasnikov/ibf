package datasource

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"reflect"
	"strconv"
	"strings"

	"github.com/go-viper/mapstructure/v2"
	"github.com/itchyny/gojq"

	"github.com/amyasnikov/ibf/internal/domain/meta"
)

const DefaultRESTMaxParallel = 5

type RESTHeader struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Secret bool   `json:"secret"`
}

type RESTPagination struct {
	QueryParam  string `json:"query_param"`
	StartFrom   int    `json:"start_from"`
	IncrementBy int    `json:"increment_by"`
}

type RESTEndpoint struct {
	Path       string          `json:"path"`
	File       string          `json:"file"`
	JQ         string          `json:"jq"`
	Pagination *RESTPagination `json:"pagination"`
}

func (e RESTEndpoint) URL(baseURL string, pageValue *int) (string, error) {
	base, err := url.Parse(baseURL)
	if err != nil {
		return "", fmt.Errorf("parse base URL: %w", err)
	}
	reference, err := url.Parse(e.Path)
	if err != nil {
		return "", fmt.Errorf("parse endpoint path: %w", err)
	}
	resolved := base.ResolveReference(reference)
	if pageValue != nil {
		query := resolved.Query()
		query.Set(e.Pagination.QueryParam, strconv.Itoa(*pageValue))
		resolved.RawQuery = query.Encode()
	}
	return resolved.String(), nil
}

type RESTDataSource struct {
	LocalDataSource `json:"-"`
	BaseURL         string         `json:"base_url"`
	MaxParallel     int            `json:"max_parallel"`
	Headers         []RESTHeader   `json:"headers"`
	Endpoints       []RESTEndpoint `json:"endpoints"`
}

func (d RESTDataSource) TypeValues() map[string]any {
	return d.renderTypeValues(false)
}

func (d *RESTDataSource) UpdateTypeValues(updates map[string]any) (bool, error) {
	secretSubmitted := false
	if rawHeaders, exists := updates["headers"]; exists {
		if headers, ok := rawHeaders.([]any); ok {
			secretSubmitted = hasExplicitSecretValue(headers)
			merged, err := d.MergeHeaders(headers)
			if err != nil {
				return false, err
			}
			updates = maps.Clone(updates)
			updates["headers"] = merged
		}
	}
	current := d.TypeValues()
	values := mergeTypeValues(current, updates)
	updated, err := parseRESTDataSource(d.LocalDataSource, values)
	if err != nil {
		return false, err
	}
	if !secretSubmitted && reflect.DeepEqual(current, updated.TypeValues()) {
		return false, nil
	}
	*d = updated
	return true, nil
}

// PublicTypeValues renders type values without values of secret headers.
func (d RESTDataSource) PublicTypeValues() map[string]any {
	return d.renderTypeValues(true)
}

// SecretValues maps JSON Pointers of secret header values to their values.
func (d RESTDataSource) SecretValues() map[string]any {
	secrets := map[string]any{}
	for i, header := range d.Headers {
		if header.Secret {
			secrets[fmt.Sprintf("/type_values/headers/%d/value", i)] = header.Value
		}
	}
	return secrets
}

// HeadersMap returns headers keyed by their lower-case names.
func (d RESTDataSource) HeadersMap() map[string]RESTHeader {
	headers := make(map[string]RESTHeader, len(d.Headers))
	for _, header := range d.Headers {
		headers[strings.ToLower(header.Name)] = header
	}
	return headers
}

// MergeHeaders preserves values omitted from submitted secret headers.
func (d RESTDataSource) MergeHeaders(headers []any) ([]any, error) {
	existing := d.HeadersMap()
	merged := make([]any, len(headers))
	for i, raw := range headers {
		header, ok := raw.(map[string]any)
		if !ok {
			merged[i] = raw
			continue
		}
		header = maps.Clone(header)
		merged[i] = header
		if err := mergeHeaderSecret(header, existing, i); err != nil {
			return nil, err
		}
	}
	return merged, nil
}

func hasExplicitSecretValue(headers []any) bool {
	for _, raw := range headers {
		header, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		secret, _ := header["secret"].(bool)
		_, supplied := header["value"]
		if secret && supplied {
			return true
		}
	}
	return false
}

func mergeHeaderSecret(header map[string]any, existing map[string]RESTHeader, index int) error {
	if _, supplied := header["value"]; supplied {
		return nil
	}
	secret := false
	if rawSecret, exists := header["secret"]; exists {
		value, ok := rawSecret.(bool)
		if !ok {
			return nil
		}
		secret = value
	}
	name, _ := header["name"].(string)
	current, exists := existing[strings.ToLower(name)]
	if secret && exists && current.Secret {
		header["value"] = current.Value
		return nil
	}
	return meta.NewEntityValErrorField(
		"Data Source", fmt.Sprintf("type_values.headers[%d].value", index), "is required",
	)
}

func (d RESTDataSource) renderTypeValues(redactSecrets bool) map[string]any {
	headers := make([]any, len(d.Headers))
	for i, header := range d.Headers {
		entry := map[string]any{"name": header.Name, "secret": header.Secret}
		if !redactSecrets || !header.Secret {
			entry["value"] = header.Value
		}
		headers[i] = entry
	}
	endpoints := make([]any, len(d.Endpoints))
	for i, endpoint := range d.Endpoints {
		value := map[string]any{"path": endpoint.Path, "file": endpoint.File}
		if endpoint.JQ != "" {
			value["jq"] = endpoint.JQ
		}
		if endpoint.Pagination != nil {
			value["pagination"] = map[string]any{
				"query_param":  endpoint.Pagination.QueryParam,
				"start_from":   json.Number(strconv.Itoa(endpoint.Pagination.StartFrom)),
				"increment_by": json.Number(strconv.Itoa(endpoint.Pagination.IncrementBy)),
			}
		}
		endpoints[i] = value
	}
	return map[string]any{
		"base_url":     d.BaseURL,
		"max_parallel": json.Number(strconv.Itoa(d.MaxParallel)),
		"headers":      headers,
		"endpoints":    endpoints,
	}
}

func (d *RESTDataSource) Validate() error {
	errs := meta.NewEntityValidationError("Data Source")
	errs.AddError(d.validateName())
	errs.AddError(d.validateBaseURL())
	if d.MaxParallel < 1 {
		errs.AddError(meta.NewFieldError("type_values.max_parallel", "must be at least 1"))
	}
	d.validateHeaders(&errs)
	d.validateEndpoints(&errs)
	return errs.Err()
}

func (d *RESTDataSource) validateBaseURL() error {
	parsed, err := url.Parse(d.BaseURL)
	if err != nil || parsed.Host == "" || !isHTTPScheme(parsed.Scheme) {
		return meta.NewFieldError("type_values.base_url", "must be an absolute HTTP or HTTPS URL with a host")
	}
	return nil
}

func (d *RESTDataSource) validateHeaders(errs *meta.EntityValidationError) {
	seen := map[string]struct{}{}
	for i, header := range d.Headers {
		field := fmt.Sprintf("type_values.headers[%d].name", i)
		if header.Name == "" {
			errs.AddError(meta.NewFieldError(field, "is required"))
		}
		name := strings.ToLower(header.Name)
		if _, exists := seen[name]; exists {
			errs.AddError(meta.NewFieldError(field, "header names must be unique case-insensitively"))
		}
		seen[name] = struct{}{}
	}
}

func (d *RESTDataSource) validateEndpoints(errs *meta.EntityValidationError) {
	seen := map[string]int{}
	for i := range d.Endpoints {
		endpoint := &d.Endpoints[i]
		prefix := fmt.Sprintf("type_values.endpoints[%d]", i)
		errs.AddError(validateRESTEndpointPath(endpoint.Path, prefix+".path"))
		if err := validateRESTJQ(endpoint.JQ); err != nil {
			errs.AddError(meta.NewFieldError(prefix+".jq", err.Error()))
		}
		if endpoint.Pagination != nil {
			validateRESTPagination(*endpoint.Pagination, prefix+".pagination", errs)
		}
		file := DataFile{Path: endpoint.File}
		if err := file.validatePath(); err != nil {
			errs.AddError(meta.NewFieldError(prefix+".file", restFileErrorMessage(err)))
			continue
		}
		endpoint.File = file.Path
		if previous, exists := seen[file.Path]; exists {
			errs.AddError(meta.NewFieldError(
				prefix+".file", fmt.Sprintf("duplicates normalized file in endpoint %d", previous),
			))
		}
		seen[file.Path] = i
	}
}

func validateRESTEndpointPath(path, field string) error {
	if path == "" {
		return meta.NewFieldError(field, "is required")
	}
	parsed, err := url.Parse(path)
	if err != nil || parsed.IsAbs() || parsed.Host != "" {
		return meta.NewFieldError(field, "must be a relative reference without a scheme or host")
	}
	return nil
}

func validateRESTJQ(expression string) error {
	if expression == "" {
		return nil
	}
	if _, err := gojq.Parse(expression); err != nil {
		return fmt.Errorf("invalid JQ expression: %w", err)
	}
	return nil
}

func validateRESTPagination(pagination RESTPagination, field string, errs *meta.EntityValidationError) {
	if pagination.QueryParam == "" {
		errs.AddError(meta.NewFieldError(field+".query_param", "is required"))
	}
	if pagination.StartFrom != 0 && pagination.StartFrom != 1 {
		errs.AddError(meta.NewFieldError(field+".start_from", "must be 0 or 1"))
	}
	if pagination.IncrementBy <= 0 {
		errs.AddError(meta.NewFieldError(field+".increment_by", "must be a positive integer"))
	}
}

func restFileErrorMessage(err error) string {
	if fieldErr, ok := errors.AsType[meta.FieldError](err); ok {
		return fieldErr.ErrorMessage
	}
	return err.Error()
}

func isHTTPScheme(scheme string) bool {
	return strings.EqualFold(scheme, "http") || strings.EqualFold(scheme, "https")
}

func (d GenericDataSource) AsRESTDataSource() (RESTDataSource, error) {
	if d.Type != DataSourceTypeREST {
		return RESTDataSource{}, fmt.Errorf("data source type is %v, not %v", d.Type, DataSourceTypeREST)
	}
	local := LocalDataSource{ID: d.ID, Name: d.Name}
	return parseRESTDataSource(local, d.TypeValues)
}

func parseRESTDataSource(local LocalDataSource, typeValues map[string]any) (RESTDataSource, error) {
	values := RESTDataSource{LocalDataSource: local, MaxParallel: DefaultRESTMaxParallel}
	decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		DecodeHook: decodeRESTJSONNumber,
		TagName:    "json",
		Result:     &values,
		MatchName:  func(mapKey, fieldName string) bool { return mapKey == fieldName },
	})
	if err != nil {
		return RESTDataSource{}, err
	}
	if err := decoder.Decode(typeValues); err != nil {
		return RESTDataSource{}, dataSourceDecodeError(err)
	}
	if values.Endpoints == nil {
		return RESTDataSource{}, meta.NewEntityValErrorField("Data Source", "type_values.endpoints", "is required")
	}
	headers, _ := typeValues["headers"].([]any)
	for i, raw := range headers {
		header := raw.(map[string]any)
		if value, exists := header["value"]; !exists || value == nil {
			field := fmt.Sprintf("type_values.headers[%d].value", i)
			return RESTDataSource{}, meta.NewEntityValErrorField("Data Source", field, "is required")
		}
	}
	for i, raw := range typeValues["endpoints"].([]any) {
		endpoint := raw.(map[string]any)
		rawPagination, exists := endpoint["pagination"]
		if !exists || rawPagination == nil {
			continue
		}
		pagination := rawPagination.(map[string]any)
		if startFrom, exists := pagination["start_from"]; !exists || startFrom == nil {
			field := fmt.Sprintf("type_values.endpoints[%d].pagination.start_from", i)
			return RESTDataSource{}, meta.NewEntityValErrorField("Data Source", field, "is required")
		}
	}
	return values, nil
}

func dataSourceDecodeError(err error) error {
	decodeErr, ok := errors.AsType[*mapstructure.DecodeError](err)
	if !ok {
		return meta.NewEntityValErrorField("Data Source", "type_values", err.Error())
	}
	message := decodeErr.Unwrap().Error()
	var expected reflect.Value
	if typeErr, ok := errors.AsType[*mapstructure.UnconvertibleTypeError](decodeErr); ok {
		expected = typeErr.Expected
	}
	if parseErr, ok := errors.AsType[*mapstructure.ParseError](decodeErr); ok {
		expected = parseErr.Expected
	}
	if expected.IsValid() {
		message = dataSourceTypeErrorMessage(expected.Kind(), message)
	}
	field := "type_values"
	if decodeErr.Name() != "" {
		field += "." + decodeErr.Name()
	}
	return meta.NewEntityValErrorField("Data Source", field, message)
}

func dataSourceTypeErrorMessage(kind reflect.Kind, fallback string) string {
	switch kind {
	case reflect.String:
		return "must be a string"
	case reflect.Int:
		return "must be an integer"
	case reflect.Bool:
		return "must be a boolean"
	case reflect.Slice, reflect.Array:
		return "must be an array"
	case reflect.Map, reflect.Struct:
		return "must be an object"
	default:
		return fallback
	}
}

func decodeRESTJSONNumber(from, to reflect.Type, value any) (any, error) {
	if from != reflect.TypeFor[json.Number]() || to.Kind() != reflect.Int {
		return value, nil
	}
	integer, err := value.(json.Number).Int64()
	if err != nil || int64(int(integer)) != integer {
		return nil, errors.New("must be an integer")
	}
	return int(integer), nil
}
