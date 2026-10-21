package provider

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// GetSafeValues returns provider values with schema-marked secrets omitted.
func (p Provider) GetSafeValues() (json.RawMessage, error) {
	effective, err := p.Type.EffectiveSchema()
	if err != nil {
		return nil, err
	}
	if effective.IsEmpty() {
		return p.Values, nil
	}
	schema, values, err := decodeSecretDocuments(effective.Provider, p.Values)
	if err != nil {
		return nil, err
	}
	safe, _ := removeSecrets(schema, values)
	return json.Marshal(safe)
}

// GetDefinedSecrets returns JSON Pointers to non-null schema-marked secrets.
func (p Provider) GetDefinedSecrets() ([]string, error) {
	effective, err := p.Type.EffectiveSchema()
	if err != nil {
		return nil, err
	}
	result := []string{}
	if effective.IsEmpty() {
		return result, nil
	}
	schema, values, err := decodeSecretDocuments(effective.Provider, p.Values)
	if err != nil {
		return nil, err
	}
	walkSecrets(schema, values, nil, func(pointer string, value any) {
		if value != nil {
			result = append(result, pointer)
		}
	})
	slices.Sort(result)
	return result, nil
}

// SecretValues maps JSON Pointers of present schema-marked secrets, including null ones, to their values.
func (p Provider) SecretValues() (map[string]any, error) {
	effective, err := p.Type.EffectiveSchema()
	if err != nil {
		return nil, err
	}
	result := map[string]any{}
	if effective.IsEmpty() {
		return result, nil
	}
	schema, values, err := decodeSecretDocuments(effective.Provider, p.Values)
	if err != nil {
		return nil, err
	}
	walkSecrets(schema, values, nil, func(pointer string, value any) {
		result["/values"+pointer] = value
	})
	return result, nil
}

// UpdateValues replaces provider values while preserving omitted schema-marked secrets.
func (p *Provider) UpdateValues(newValues json.RawMessage) error {
	effective, err := p.Type.EffectiveSchema()
	if err != nil {
		return err
	}
	if effective.IsEmpty() {
		if _, err := decodeJSONDocument(newValues); err != nil {
			return fmt.Errorf("decode new provider values: %w", err)
		}
		p.Values = newValues
		return nil
	}
	schema, current, err := decodeSecretDocuments(effective.Provider, p.Values)
	if err != nil {
		return err
	}
	submitted, err := decodeJSONDocument(newValues)
	if err != nil {
		return fmt.Errorf("decode new provider values: %w", err)
	}
	merged := mergeSecrets(schema, current, submitted)
	values, err := json.Marshal(merged)
	if err != nil {
		return err
	}
	p.Values = values
	return nil
}

func decodeSecretDocuments(schemaJSON, valuesJSON json.RawMessage) (map[string]any, any, error) {
	rawSchema, err := decodeJSONDocument(schemaJSON)
	if err != nil {
		return nil, nil, fmt.Errorf("decode provider schema: %w", err)
	}
	schema, ok := rawSchema.(map[string]any)
	if !ok {
		return nil, nil, fmt.Errorf("decode provider schema: expected object")
	}
	values, err := decodeJSONDocument(valuesJSON)
	if err != nil {
		return nil, nil, fmt.Errorf("decode provider values: %w", err)
	}
	return schema, values, nil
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
func walkSecrets(schema map[string]any, value any, path []string, visit func(pointer string, value any)) {
	if isSecret(schema) {
		visit(jsonPointer(path), value)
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
	// all not explicitly listed properties fall under "additionalProperties"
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
