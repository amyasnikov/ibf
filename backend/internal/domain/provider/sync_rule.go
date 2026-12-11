package provider

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"regexp"
	"strconv"
	"strings"

	"github.com/go-openapi/jsonpointer"

	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/utils"
)

type SyncRule struct {
	Enabled  bool           `json:"enabled"`
	Path     string         `json:"path"`
	NamePath string         `json:"name_path"`
	Fields   []FieldBinding `json:"fields"`
}

type FieldBinding struct {
	FieldName string `json:"field_name"`
	Path      string `json:"path"`
}

var recordPathPattern = regexp.MustCompile(`^(/([^~/]|~[01])*)+$`)

func (p ProviderType) ValidateSyncRule(rule SyncRule) error {
	const entity = "Provider sync rule"
	if p.Schema.IsEmpty() {
		return meta.NewEntityValErrorGeneral(entity, "provider schema is not synchronized")
	}
	if rule.Path == "" || len(rule.Path) > 255 || path.IsAbs(rule.Path) || path.Clean(rule.Path) != rule.Path ||
		rule.Path == "." || rule.Path == ".." || strings.HasPrefix(rule.Path, "../") {
		return meta.NewEntityValErrorField(entity, "path", "must be a normalized path within the data source")
	}
	if !recordPathPattern.MatchString(rule.NamePath) {
		return meta.NewEntityValErrorField(entity, "name_path", "must be a non-root JSON Pointer")
	}
	var schema struct {
		Properties map[string]json.RawMessage `json:"properties"`
		Required   []string                   `json:"required"`
	}
	if err := json.Unmarshal(p.Schema.Provider, &schema); err != nil {
		return err
	}
	bound := make(map[string]bool, len(rule.Fields))
	for index, binding := range rule.Fields {
		field := fmt.Sprintf("fields[%d]", index)
		switch {
		case schema.Properties[binding.FieldName] == nil:
			return meta.NewEntityValErrorField(entity, field+".field_name", "unknown provider property")
		case bound[binding.FieldName]:
			return meta.NewEntityValErrorField(entity, field+".field_name", "duplicate binding")
		case !recordPathPattern.MatchString(binding.Path):
			return meta.NewEntityValErrorField(entity, field+".path", "must be a non-root JSON Pointer")
		}
		bound[binding.FieldName] = true
	}
	return validateRequiredBindings(schema.Required, schema.Properties, p.DefaultValues, bound)
}

func validateRequiredBindings(
	required []string,
	properties map[string]json.RawMessage,
	defaults map[string]any,
	bound map[string]bool,
) error {
	for _, field := range required {
		if bound[field] {
			continue
		}
		if value, ok := defaults[field]; ok {
			data, err := json.Marshal(value)
			if err != nil {
				return err
			}
			violations, err := utils.ValidateAgainstSchema(properties[field], data)
			if err != nil {
				return err
			}
			if len(violations) == 0 {
				continue
			}
		}
		return meta.NewEntityValErrorField("Provider sync rule", "fields", fmt.Sprintf("%q requires a binding", field))
	}
	return nil
}

func (r SyncRule) RecordName(record map[string]any) (string, error) {
	value, ok := recordValue(record, r.NamePath)
	name, isString := value.(string)
	if !ok || !isString {
		return "", errors.New("name_path must resolve to a string")
	}
	if err := validateProviderName(name); err != nil {
		return "", err
	}
	return name, nil
}

func (r SyncRule) RecordValues(record map[string]any) (map[string]any, error) {
	values := make(map[string]any, len(r.Fields))
	for _, binding := range r.Fields {
		value, ok := recordValue(record, binding.Path)
		if !ok {
			return nil, fmt.Errorf("binding for %q has no value at %q", binding.FieldName, binding.Path)
		}
		values[binding.FieldName] = value
	}
	return values, nil
}

func recordValue(record map[string]any, location string) (any, bool) {
	pointer, err := jsonpointer.New(location)
	if err != nil {
		return nil, false
	}
	var value any = record
	for _, token := range pointer.DecodedTokens() {
		switch container := value.(type) {
		case map[string]any:
			var found bool
			value, found = container[token]
			if !found {
				return nil, false
			}
		case []any:
			index, err := strconv.Atoi(token)
			if err != nil || index < 0 || index >= len(container) || strconv.Itoa(index) != token {
				return nil, false
			}
			value = container[index]
		default:
			return nil, false
		}
	}
	return value, true
}
