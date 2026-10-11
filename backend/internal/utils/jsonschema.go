package utils

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"

	jsonschema "github.com/santhosh-tekuri/jsonschema/v5"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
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
	if err := compiled.Validate(doc); err != nil {
		if ve, ok := errors.AsType[*jsonschema.ValidationError](err); ok {
			return flattenValidationErrorLeaves(ve), nil
		}
		return nil, err
	}
	return nil, nil
}

func flattenValidationErrorLeaves(ve *jsonschema.ValidationError) []meta.SchemaError {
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

// instanceLocationSegments converts a JSON pointer instance location
// (e.g. "/properties/name") into SchemaError path segments (e.g. "properties", "name").
func instanceLocationSegments(location string) []string {
	if location == "" {
		return nil
	}
	return strings.Split(strings.TrimPrefix(location, "/"), "/")
}
