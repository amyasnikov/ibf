package provider

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"regexp"
	"strconv"
	"strings"

	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/utils"
)

const syncRuleEntity = "Provider sync rule"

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

var (
	recordPointerPattern = regexp.MustCompile(`^(/([^~/]|~[01])*)+$`)
	pointerUnescaper     = strings.NewReplacer("~1", "/", "~0", "~")
)

// Validate checks the parts of a rule that do not depend on the provider schema. A rule that passed them once keeps
// passing them, so a stored rule can always be disabled.
func (r SyncRule) Validate() error {
	if r.Path == "" || len(r.Path) > 255 || path.IsAbs(r.Path) || path.Clean(r.Path) != r.Path ||
		r.Path == "." || r.Path == ".." || strings.HasPrefix(r.Path, "../") {
		return meta.NewEntityValErrorField(syncRuleEntity, "path", "must be a normalized path within the data source")
	}
	if _, ok := recordPointerTokens(r.NamePath); !ok {
		return meta.NewEntityValErrorField(syncRuleEntity, "name_path", "must be a non-root JSON Pointer")
	}
	bound := make(map[string]bool, len(r.Fields))
	for index, binding := range r.Fields {
		field := fmt.Sprintf("fields[%d]", index)
		_, validPath := recordPointerTokens(binding.Path)
		switch {
		case binding.FieldName == "":
			return meta.NewEntityValErrorField(syncRuleEntity, field+".field_name", "must not be empty")
		case bound[binding.FieldName]:
			return meta.NewEntityValErrorField(syncRuleEntity, field+".field_name", "duplicate binding")
		case !validPath:
			return meta.NewEntityValErrorField(syncRuleEntity, field+".path", "must be a non-root JSON Pointer")
		}
		bound[binding.FieldName] = true
	}
	return nil
}

// ValidateSyncRule checks a rule against the provider type's current schema and defaults: every binding targets a
// schema property, and every required property has a binding or a valid default.
func (p ProviderType) ValidateSyncRule(rule SyncRule) error {
	if err := rule.Validate(); err != nil {
		return err
	}
	if p.Schema.IsEmpty() {
		return meta.NewEntityValErrorGeneral(syncRuleEntity, "provider schema is not synchronized")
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
		if schema.Properties[binding.FieldName] == nil {
			field := fmt.Sprintf("fields[%d].field_name", index)
			return meta.NewEntityValErrorField(syncRuleEntity, field, "unknown provider property")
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
		return meta.NewEntityValErrorField(syncRuleEntity, "fields", fmt.Sprintf("%q requires a binding", field))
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

// recordPointerTokens parses a non-root JSON Pointer into its unescaped reference tokens.
func recordPointerTokens(location string) ([]string, bool) {
	if !recordPointerPattern.MatchString(location) {
		return nil, false
	}
	tokens := strings.Split(location[1:], "/")
	for i, token := range tokens {
		tokens[i] = pointerUnescaper.Replace(token)
	}
	return tokens, true
}

// recordValue resolves a pointer within a decoded JSON record. A present null resolves to nil, while a missing
// member resolves to false. The walk is hand-written because go-openapi/jsonpointer panics on a path through null.
func recordValue(record map[string]any, location string) (any, bool) {
	tokens, ok := recordPointerTokens(location)
	if !ok {
		return nil, false
	}
	var value any = record
	for _, token := range tokens {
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
