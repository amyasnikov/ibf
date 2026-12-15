package provider

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

const ProviderTypeValueSource = "provider_type"

type ValueMeta struct {
	Secret bool   `json:"secret,omitempty"`
	Source string `json:"source,omitempty"`
}

// GetSafeValues returns local provider values with schema-marked secrets omitted.
func (p Provider) GetSafeValues() (map[string]any, error) {
	return redactProviderValues(p.Type, p.Values)
}

func (p Provider) GetSafeEffectiveValues() (map[string]any, error) {
	return redactProviderValues(p.Type, p.EffectiveValues())
}

// safeValuesChanged reports whether submitting values changes the provider values: values contain schema-marked
// secrets at any depth (even unchanged ones, clients cannot see them to compare) or non-secret values differ.
func (p Provider) safeValuesChanged(values map[string]any) (bool, error) {
	secrets, err := secretValues(p.Type, values, "")
	if err != nil {
		return false, err
	}
	if len(secrets) > 0 {
		return true, nil
	}
	submitted, err := redactProviderValues(p.Type, values)
	if err != nil {
		return false, err
	}
	current, err := p.GetSafeValues()
	if err != nil {
		return false, err
	}
	return !reflect.DeepEqual(current, submitted), nil
}

func (p ProviderType) GetSafeDefaultValues() (map[string]any, error) {
	return redactProviderValues(p, p.DefaultValues)
}

func redactProviderValues(pt ProviderType, values map[string]any) (map[string]any, error) {
	schema, err := pt.providerSchema()
	if err != nil || schema == nil {
		return cloneValues(values), err
	}
	safe, _ := removeSecrets(schema, cloneValues(values))
	result, _ := safe.(map[string]any)
	if result == nil {
		result = map[string]any{}
	}
	return result, nil
}

// GetDefinedSecrets returns JSON Pointers to non-null local schema-marked secrets.
func (p Provider) GetDefinedSecrets() ([]string, error) {
	schema, err := p.Type.providerSchema()
	if err != nil || schema == nil {
		return []string{}, err
	}
	result := []string{}
	walkSecrets(schema, p.Values, nil, func(pointer string, _ []string, value any) {
		if value != nil {
			result = append(result, pointer)
		}
	})
	slices.Sort(result)
	return result, nil
}

func (p Provider) EffectiveValueMeta() (map[string]ValueMeta, error) {
	schema, err := p.Type.providerSchema()
	if err != nil || schema == nil {
		return map[string]ValueMeta{}, err
	}
	effective := p.EffectiveValues()
	result := map[string]ValueMeta{}
	for key := range p.Type.DefaultValues {
		_, local := p.Values[key]
		childSchema := schemaForObjectKey(schema, key)
		if !local && (childSchema == nil || !isSecret(childSchema)) {
			result[jsonPointer([]string{key})] = ValueMeta{Source: ProviderTypeValueSource}
		}
	}
	walkSecrets(schema, effective, nil, func(pointer string, path []string, value any) {
		if value == nil {
			return
		}
		entry := ValueMeta{Secret: true}
		if inheritedValue(p.Values, p.Type.DefaultValues, path) {
			entry.Source = ProviderTypeValueSource
		}
		result[pointer] = entry
	})
	return result, nil
}

func (p ProviderType) DefaultValueMeta() (map[string]ValueMeta, error) {
	schema, err := p.providerSchema()
	if err != nil || schema == nil {
		return map[string]ValueMeta{}, err
	}
	result := map[string]ValueMeta{}
	walkSecrets(schema, p.DefaultValues, nil, func(pointer string, _ []string, value any) {
		if value != nil {
			result[pointer] = ValueMeta{Secret: true}
		}
	})
	return result, nil
}

func inheritedValue(local, defaults map[string]any, path []string) bool {
	if len(path) == 0 {
		return len(local) == 0 && len(defaults) > 0
	}
	_, localExists := local[path[0]]
	_, defaultExists := defaults[path[0]]
	return !localExists && defaultExists
}

// SecretValues maps JSON Pointers of present local schema-marked secrets, including null ones, to their values.
func (p Provider) SecretValues() (map[string]any, error) {
	return secretValues(p.Type, p.Values, "/values")
}

func (p ProviderType) SecretValues() (map[string]any, error) {
	return secretValues(p, p.DefaultValues, "/default_values")
}

func secretValues(pt ProviderType, values map[string]any, prefix string) (map[string]any, error) {
	schema, err := pt.providerSchema()
	if err != nil || schema == nil {
		return map[string]any{}, err
	}
	result := map[string]any{}
	walkSecrets(schema, values, nil, func(pointer string, _ []string, value any) {
		result[prefix+pointer] = value
	})
	return result, nil
}

// UpdateValues replaces provider values while preserving omitted local schema-marked secrets.
// It returns true if non-secret values changed or newValues contains secrets (even with the same values);
// otherwise the provider is left untouched.
func (p *Provider) UpdateValues(newValues map[string]any) (bool, error) {
	valuesChanged, err := p.safeValuesChanged(newValues)
	if err != nil {
		return false, err
	}
	if !valuesChanged {
		return false, nil
	}
	values, err := mergeUpdatedValues(p.Type, p.Values, newValues)
	if err != nil {
		return false, err
	}
	p.Values = values
	return true, nil
}

func (p *ProviderType) UpdateDefaultValues(newValues map[string]any) error {
	values, err := mergeUpdatedValues(*p, p.DefaultValues, newValues)
	if err != nil {
		return err
	}
	if err := p.Schema.validateDefaults(values); err != nil {
		return err
	}
	p.DefaultValues = values
	return nil
}

func mergeUpdatedValues(pt ProviderType, current, submitted map[string]any) (map[string]any, error) {
	if submitted == nil {
		submitted = map[string]any{}
	}
	schema, err := pt.providerSchema()
	if err != nil || schema == nil {
		return cloneValues(submitted), err
	}
	merged := mergeSecrets(schema, cloneValues(current), submitted)
	result, ok := merged.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("merge provider values: expected object")
	}
	return result, nil
}

func (p ProviderType) providerSchema() (map[string]any, error) {
	effective, err := p.EffectiveSchema()
	if err != nil || effective.IsEmpty() {
		return nil, err
	}
	rawSchema, err := decodeJSONDocument(effective.Provider)
	if err != nil {
		return nil, fmt.Errorf("decode provider schema: %w", err)
	}
	schema, ok := rawSchema.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("decode provider schema: expected object")
	}
	return schema, nil
}

func decodeJSONDocument(raw json.RawMessage) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return nil, errors.New("multiple JSON values")
	}
	return value, nil
}

func cloneValues(values map[string]any) map[string]any {
	result := maps.Clone(values)
	if result == nil {
		return map[string]any{}
	}
	return result
}

func removeSecrets(schema map[string]any, value any) (any, bool) {
	if isSecret(schema) {
		return nil, true
	}
	switch typed := value.(type) {
	case map[string]any:
		return removeObjectSecrets(schema, typed), false
	case []any:
		return removeListSecrets(schema, typed), false
	default:
		return value, false
	}
}

// walkSecrets calls visit with the JSON Pointer and value of every present schema-marked secret.
func walkSecrets(
	schema map[string]any,
	value any,
	path []string,
	visit func(pointer string, path []string, value any),
) {
	if isSecret(schema) {
		if object, ok := value.(map[string]any); ok && object == nil {
			value = nil
		}
		visit(jsonPointer(path), path, value)
		return
	}
	switch typed := value.(type) {
	case map[string]any:
		for key, item := range typed {
			if childSchema := schemaForObjectKey(schema, key); childSchema != nil {
				walkSecrets(childSchema, item, append(path, key), visit)
			}
		}
	case []any:
		for index, item := range typed {
			if childSchema := listValueSchema(schema, index); childSchema != nil {
				walkSecrets(childSchema, item, append(path, strconv.Itoa(index)), visit)
			}
		}
	}
}

func jsonPointer(tokens []string) string {
	if len(tokens) == 0 {
		return ""
	}
	escaped := make([]string, len(tokens))
	for index, token := range tokens {
		escaped[index] = strings.ReplaceAll(strings.ReplaceAll(token, "~", "~0"), "/", "~1")
	}
	return "/" + strings.Join(escaped, "/")
}

func removeObjectSecrets(schema, value map[string]any) map[string]any {
	result := make(map[string]any, len(value))
	for key, item := range value {
		childSchema := schemaForObjectKey(schema, key)
		if childSchema == nil {
			result[key] = item
			continue
		}
		if safe, omit := removeSecrets(childSchema, item); !omit {
			result[key] = safe
		}
	}
	return result
}

func removeListSecrets(schema map[string]any, value []any) []any {
	result := make([]any, len(value))
	for index, item := range value {
		childSchema := listValueSchema(schema, index)
		if childSchema == nil {
			result[index] = item
			continue
		}
		result[index], _ = removeSecrets(childSchema, item)
	}
	return result
}

func mergeSecrets(schema map[string]any, current, submitted any) any {
	switch newValue := submitted.(type) {
	case map[string]any:
		oldValue, ok := current.(map[string]any)
		if !ok {
			return submitted
		}
		return mergeObjectSecrets(schema, oldValue, newValue)
	case []any:
		oldValue, ok := current.([]any)
		if !ok || len(oldValue) != len(newValue) {
			return submitted
		}
		return mergeListSecrets(schema, oldValue, newValue)
	default:
		return submitted
	}
}

func mergeObjectSecrets(schema, current, submitted map[string]any) map[string]any {
	result := maps.Clone(submitted)
	for key, childSchema := range schemaProperties(schema) {
		oldValue, oldExists := current[key]
		newValue, newExists := submitted[key]
		if isSecret(childSchema) {
			mergeSecretProperty(result, key, oldValue, oldExists, newValue, newExists)
		} else if oldExists && newExists {
			result[key] = mergeSecrets(childSchema, oldValue, newValue)
		}
	}
	mergeMapSecrets(schema, current, submitted, result)
	return result
}

func mergeSecretProperty(
	result map[string]any,
	key string,
	oldValue any,
	oldExists bool,
	newValue any,
	newExists bool,
) {
	if !newExists && oldExists {
		result[key] = oldValue
	} else if newExists && newValue == nil {
		delete(result, key)
	}
}

func mergeMapSecrets(schema, current, submitted, result map[string]any) {
	additional, ok := schema["additionalProperties"].(map[string]any)
	if !ok {
		return
	}
	properties := schemaProperties(schema)
	for key, newValue := range submitted {
		if _, declared := properties[key]; declared {
			continue
		}
		if oldValue, exists := current[key]; exists {
			result[key] = mergeSecrets(additional, oldValue, newValue)
		}
	}
}

func mergeListSecrets(schema map[string]any, current, submitted []any) []any {
	result := make([]any, len(submitted))
	for index, newValue := range submitted {
		childSchema := listValueSchema(schema, index)
		if childSchema == nil {
			result[index] = newValue
		} else {
			result[index] = mergeSecrets(childSchema, current[index], newValue)
		}
	}
	return result
}

func isSecret(schema map[string]any) bool {
	secret, _ := schema[SecretSchemaAttribute].(bool)
	return secret
}

func schemaProperties(schema map[string]any) map[string]map[string]any {
	result := map[string]map[string]any{}
	properties, _ := schema["properties"].(map[string]any)
	for key, value := range properties {
		if property, ok := value.(map[string]any); ok {
			result[key] = property
		}
	}
	return result
}

func schemaForObjectKey(schema map[string]any, key string) map[string]any {
	if property := schemaProperties(schema)[key]; property != nil {
		return property
	}
	additional, _ := schema["additionalProperties"].(map[string]any)
	return additional
}

func listValueSchema(schema map[string]any, index int) map[string]any {
	if items, ok := schema["items"].(map[string]any); ok {
		return items
	}
	prefixItems, _ := schema["prefixItems"].([]any)
	if index < len(prefixItems) {
		item, _ := prefixItems[index].(map[string]any)
		return item
	}
	return nil
}
