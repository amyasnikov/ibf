package provider

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"regexp"
	"strings"

	mapset "github.com/deckarep/golang-set/v2"
	"github.com/go-openapi/jsonpointer"

	"github.com/amyasnikov/ibf/internal/domain/meta"
)

const syncRuleEntity = "Provider sync rule"

type SyncRule struct {
	Enabled  bool           `json:"enabled"`
	File     string         `json:"file"`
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
	if r.File == "" || len(r.File) > 255 || path.IsAbs(r.File) || path.Clean(r.File) != r.File ||
		r.File == "." || r.File == ".." || strings.HasPrefix(r.File, "../") {
		return meta.NewEntityValErrorField(syncRuleEntity, "file", "must be a normalized path within the data source")
	}
	if _, ok := recordPointerTokens(r.NamePath); !ok {
		return meta.NewEntityValErrorField(syncRuleEntity, "name_path", "must be a non-root JSON Pointer")
	}
	bound := mapset.NewSet[string]()
	for index, binding := range r.Fields {
		field := fmt.Sprintf("fields[%d]", index)
		_, validPath := recordPointerTokens(binding.Path)
		switch {
		case binding.FieldName == "":
			return meta.NewEntityValErrorField(syncRuleEntity, field+".field_name", "must not be empty")
		case bound.Contains(binding.FieldName):
			return meta.NewEntityValErrorField(syncRuleEntity, field+".field_name", "duplicate binding")
		case !validPath:
			return meta.NewEntityValErrorField(syncRuleEntity, field+".path", "must be a non-root JSON Pointer")
		}
		bound.Add(binding.FieldName)
	}
	return nil
}

// ValidateSyncRule checks a rule against the provider type's current schema and defaults: every binding targets a
// schema property, and every required property has a binding or a default.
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
	bound := mapset.NewSet[string]()
	for index, binding := range rule.Fields {
		if schema.Properties[binding.FieldName] == nil {
			field := fmt.Sprintf("fields[%d].field_name", index)
			return meta.NewEntityValErrorField(syncRuleEntity, field, "unknown provider property")
		}
		bound.Add(binding.FieldName)
	}
	return validateRequiredBindings(schema.Required, p.DefaultValues, bound)
}

func validateRequiredBindings(required []string, defaults map[string]any, bound mapset.Set[string]) error {
	for _, field := range required {
		if bound.Contains(field) {
			continue
		}
		if _, ok := defaults[field]; !ok {
			return meta.NewEntityValErrorField(syncRuleEntity, "fields", fmt.Sprintf("%q requires a binding", field))
		}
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

func (r SyncRule) RecordValues(record map[string]any) map[string]any {
	values := make(map[string]any, len(r.Fields))
	for _, binding := range r.Fields {
		value, ok := recordValue(record, binding.Path)
		if ok {
			values[binding.FieldName] = value
		}
	}
	return values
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
// member resolves to false.
func recordValue(record map[string]any, location string) (any, bool) {
	pointer, err := jsonpointer.New(location)
	if err != nil {
		return nil, false
	}
	value, _, err := pointer.Get(record)
	return value, err == nil
}
