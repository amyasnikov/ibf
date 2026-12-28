package datasource

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"strings"

	"github.com/itchyny/gojq"

	"github.com/amyasnikov/ibf/internal/domain/meta"
)

type RESTHeader struct {
	Name   string
	Value  string
	Secret bool
}

type RESTPagination struct {
	QueryParam  string
	StartFrom   int
	IncrementBy int
}

type RESTEndpoint struct {
	Path       string
	File       string
	JQ         string
	Pagination *RESTPagination
}

type RESTDataSource struct {
	LocalDataSource
	BaseURL   string
	Headers   []RESTHeader
	Endpoints []RESTEndpoint
}

var restTypeValueKeys = map[string]struct{}{
	"base_url":  {},
	"headers":   {},
	"endpoints": {},
}

var restHeaderKeys = map[string]struct{}{"name": {}, "value": {}, "secret": {}}
var restEndpointKeys = map[string]struct{}{"path": {}, "file": {}, "jq": {}, "pagination": {}}
var restPaginationKeys = map[string]struct{}{"query_param": {}, "start_from": {}, "increment_by": {}}

func (d RESTDataSource) TypeValues() map[string]any {
	return d.renderTypeValues(false)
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
				"start_from":   endpoint.Pagination.StartFrom,
				"increment_by": endpoint.Pagination.IncrementBy,
			}
		}
		endpoints[i] = value
	}
	return map[string]any{"base_url": d.BaseURL, "headers": headers, "endpoints": endpoints}
}

func (d *RESTDataSource) Validate() error {
	errs := meta.NewEntityValidationError("Data Source")
	errs.AddError(d.validateName())
	errs.AddError(d.validateBaseURL())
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
	if err := rejectUnknownFields(d.TypeValues, restTypeValueKeys, "type_values"); err != nil {
		return RESTDataSource{}, err
	}
	errs := meta.NewEntityValidationError("Data Source")
	baseURL, err := d.getStringRequired("base_url")
	errs.AddError(err)
	headers, err := parseRESTHeaders(d.TypeValues["headers"])
	errs.AddError(err)
	endpoints, err := parseRESTEndpoints(d.TypeValues["endpoints"])
	errs.AddError(err)
	if err := errs.Err(); err != nil {
		return RESTDataSource{}, err
	}
	return RESTDataSource{
		LocalDataSource: LocalDataSource{ID: d.ID, Name: d.Name},
		BaseURL:         baseURL, Headers: headers, Endpoints: endpoints,
	}, nil
}

func parseRESTHeaders(raw any) ([]RESTHeader, error) {
	if raw == nil {
		return []RESTHeader{}, nil
	}
	items, ok := raw.([]any)
	if !ok {
		return nil, meta.NewFieldError("type_values.headers", "must be an array")
	}
	headers := make([]RESTHeader, len(items))
	for i, item := range items {
		field := fmt.Sprintf("type_values.headers[%d]", i)
		header, err := parseRESTHeader(item, field)
		if err != nil {
			return nil, err
		}
		headers[i] = header
	}
	return headers, nil
}

func parseRESTHeader(raw any, field string) (RESTHeader, error) {
	object, err := parseRESTObject(raw, field, restHeaderKeys)
	if err != nil {
		return RESTHeader{}, err
	}
	name, err := requiredRESTString(object, "name", field)
	if err != nil {
		return RESTHeader{}, err
	}
	value, err := requiredRESTStringAllowEmpty(object, "value", field)
	if err != nil {
		return RESTHeader{}, err
	}
	secret := false
	if rawSecret, exists := object["secret"]; exists {
		var ok bool
		secret, ok = rawSecret.(bool)
		if !ok {
			return RESTHeader{}, meta.NewFieldError(field+".secret", "must be a boolean")
		}
	}
	return RESTHeader{Name: name, Value: value, Secret: secret}, nil
}

func parseRESTEndpoints(raw any) ([]RESTEndpoint, error) {
	items, ok := raw.([]any)
	if !ok {
		return nil, meta.NewFieldError("type_values.endpoints", "is required and must be an array")
	}
	endpoints := make([]RESTEndpoint, len(items))
	for i, item := range items {
		field := fmt.Sprintf("type_values.endpoints[%d]", i)
		endpoint, err := parseRESTEndpoint(item, field)
		if err != nil {
			return nil, err
		}
		endpoints[i] = endpoint
	}
	return endpoints, nil
}

func parseRESTEndpoint(raw any, field string) (RESTEndpoint, error) {
	object, err := parseRESTObject(raw, field, restEndpointKeys)
	if err != nil {
		return RESTEndpoint{}, err
	}
	path, err := requiredRESTString(object, "path", field)
	if err != nil {
		return RESTEndpoint{}, err
	}
	file, err := requiredRESTString(object, "file", field)
	if err != nil {
		return RESTEndpoint{}, err
	}
	endpoint := RESTEndpoint{Path: path, File: file}
	if rawJQ, exists := object["jq"]; exists {
		jq, ok := rawJQ.(string)
		if !ok {
			return RESTEndpoint{}, meta.NewFieldError(field+".jq", "must be a string")
		}
		endpoint.JQ = jq
	}
	if rawPagination, exists := object["pagination"]; exists {
		pagination, err := parseRESTPagination(rawPagination, field+".pagination")
		if err != nil {
			return RESTEndpoint{}, err
		}
		endpoint.Pagination = &pagination
	}
	return endpoint, nil
}

func parseRESTPagination(raw any, field string) (RESTPagination, error) {
	object, err := parseRESTObject(raw, field, restPaginationKeys)
	if err != nil {
		return RESTPagination{}, err
	}
	queryParam, err := requiredRESTString(object, "query_param", field)
	if err != nil {
		return RESTPagination{}, err
	}
	startFrom, err := requiredRESTInt(object, "start_from", field)
	if err != nil {
		return RESTPagination{}, err
	}
	incrementBy, err := requiredRESTInt(object, "increment_by", field)
	if err != nil {
		return RESTPagination{}, err
	}
	return RESTPagination{QueryParam: queryParam, StartFrom: startFrom, IncrementBy: incrementBy}, nil
}

func parseRESTObject(raw any, field string, allowed map[string]struct{}) (map[string]any, error) {
	object, ok := raw.(map[string]any)
	if !ok {
		return nil, meta.NewFieldError(field, "must be an object")
	}
	if err := rejectUnknownFields(object, allowed, field); err != nil {
		return nil, err
	}
	return object, nil
}

func rejectUnknownFields(object map[string]any, allowed map[string]struct{}, field string) error {
	for key := range object {
		if _, ok := allowed[key]; !ok {
			return meta.NewFieldError(field+"."+key, "field is not allowed")
		}
	}
	return nil
}

func requiredRESTString(object map[string]any, key, field string) (string, error) {
	value, err := requiredRESTStringAllowEmpty(object, key, field)
	if err == nil && value == "" {
		return "", meta.NewFieldError(field+"."+key, "is required")
	}
	return value, err
}

func requiredRESTStringAllowEmpty(object map[string]any, key, field string) (string, error) {
	raw, exists := object[key]
	if !exists {
		return "", meta.NewFieldError(field+"."+key, "is required")
	}
	value, ok := raw.(string)
	if !ok {
		return "", meta.NewFieldError(field+"."+key, "must be a string")
	}
	return value, nil
}

func requiredRESTInt(object map[string]any, key, field string) (int, error) {
	raw, exists := object[key]
	if !exists {
		return 0, meta.NewFieldError(field+"."+key, "is required")
	}
	value, ok := restInt(raw)
	if !ok {
		return 0, meta.NewFieldError(field+"."+key, "must be an integer")
	}
	return value, nil
}

func restInt(raw any) (int, bool) {
	switch value := raw.(type) {
	case int:
		return value, true
	case int64:
		return int(value), int64(int(value)) == value
	case float64:
		integer := int(value)
		return integer, value == float64(integer) && !math.IsInf(value, 0) && !math.IsNaN(value)
	case json.Number:
		integer, err := value.Int64()
		return int(integer), err == nil && int64(int(integer)) == integer
	default:
		return 0, false
	}
}
