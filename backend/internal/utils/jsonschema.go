package utils

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	jsonschema "github.com/santhosh-tekuri/jsonschema/v5"

	"github.com/amyasnikov/ibf/internal/domain/meta"
)

func ValidateAgainstSchema(schema, data json.RawMessage) ([]meta.SchemaError, error) {
	c := jsonschema.NewCompiler()
	if err := c.AddResource("schema.json", bytes.NewReader(schema)); err != nil {
		return nil, err
	}
	compiled, err := c.Compile("schema.json")
	if err != nil {
		return nil, err
	}
	var doc any
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&doc); err != nil {
		return nil, err
	}
	var schemaDoc any
	if err := json.Unmarshal(schema, &schemaDoc); err != nil {
		return nil, err
	}
	if err := compiled.Validate(doc); err != nil {
		if ve, ok := errors.AsType[*jsonschema.ValidationError](err); ok {
			return flattenValidationErrorLeaves(ve, schemaDoc, doc), nil
		}
		return nil, err
	}
	return nil, nil
}

func flattenValidationErrorLeaves(
	ve *jsonschema.ValidationError,
	schemaDoc any,
	doc any,
) []meta.SchemaError {
	if ve == nil {
		return nil
	}
	var out []meta.SchemaError
	var walk func(*jsonschema.ValidationError)
	walk = func(v *jsonschema.ValidationError) {
		if v == nil {
			return
		}
		if len(v.Causes) == 0 {
			if v.Message != "" {
				requiredErrors := missingRequiredPropertyErrors(v, schemaDoc, doc)
				if len(requiredErrors) > 0 {
					out = append(out, requiredErrors...)
					return
				}
				out = append(out, meta.NewSchemaError(v.Message, instanceLocationSegments(v.InstanceLocation)...))
			}
			return
		}
		for _, c := range v.Causes {
			walk(c)
		}
	}
	walk(ve)
	return out
}

func missingRequiredPropertyErrors(
	ve *jsonschema.ValidationError,
	schemaDoc any,
	doc any,
) []meta.SchemaError {
	if !strings.HasSuffix(ve.KeywordLocation, "/required") {
		return nil
	}
	keywordLocation := ve.AbsoluteKeywordLocation
	if _, fragment, ok := strings.Cut(keywordLocation, "#"); ok {
		keywordLocation = fragment
	}
	schemaNode, ok := jsonPointerValue(schemaDoc, strings.TrimSuffix(keywordLocation, "/required")).(map[string]any)
	if !ok {
		return nil
	}
	required, ok := schemaNode["required"].([]any)
	if !ok {
		return nil
	}
	instance, ok := jsonPointerValue(doc, ve.InstanceLocation).(map[string]any)
	if !ok {
		return nil
	}
	var out []meta.SchemaError
	for _, item := range required {
		name, ok := item.(string)
		if !ok {
			return nil
		}
		if _, exists := instance[name]; exists {
			continue
		}
		path := append(instanceLocationSegments(ve.InstanceLocation), meta.KeySegment(name))
		out = append(out, meta.NewSchemaError("field is required", path...))
	}
	return out
}

func jsonPointerValue(doc any, pointer string) any {
	if pointer == "" {
		return doc
	}
	current := doc
	for _, raw := range strings.Split(strings.TrimPrefix(pointer, "/"), "/") {
		key := unescapeJSONPointer(raw)
		switch node := current.(type) {
		case map[string]any:
			current = node[key]
		case []any:
			index, err := strconv.Atoi(key)
			if err != nil || index < 0 || index >= len(node) {
				return nil
			}
			current = node[index]
		default:
			return nil
		}
	}
	return current
}

// instanceLocationSegments converts a JSON pointer instance location
// (e.g. "/properties/name") into SchemaError path key segments, unescaping
// JSON pointer escapes (~0 and ~1).
func instanceLocationSegments(location string) []meta.PathSegment {
	if location == "" {
		return nil
	}
	raw := strings.Split(strings.TrimPrefix(location, "/"), "/")
	segments := make([]meta.PathSegment, 0, len(raw))
	for _, s := range raw {
		segments = append(segments, meta.KeySegment(unescapeJSONPointer(s)))
	}
	return segments
}

func unescapeJSONPointer(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "~1", "/"), "~0", "~")
}
