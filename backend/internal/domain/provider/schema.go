package provider

import (
	"encoding/json"
	"fmt"

	"github.com/go-openapi/jsonpointer"

	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/utils"
)

var EmptyProviderSchema = ProviderSchema{
	Provider: nil,
}

const SecretSchemaAttribute = "x-secret"

type ProviderSchema struct {
	Provider json.RawMessage `json:"provider,omitempty"`
}

// IsEmpty reports whether the provider config schema payload is unset.
func (s ProviderSchema) IsEmpty() bool {
	return len(s.Provider) == 0
}

func (s ProviderSchema) ValidateProvider(data json.RawMessage) ([]meta.SchemaError, error) {
	return utils.ValidateAgainstSchema(s.Provider, data)
}

func (p ProviderType) RemovedRequiredDefaults(previousDefaults map[string]any) ([]string, error) {
	if p.Schema.IsEmpty() {
		return nil, nil
	}
	var schema struct {
		Required []string `json:"required"`
	}
	if err := json.Unmarshal(p.Schema.Provider, &schema); err != nil {
		return nil, err
	}
	removed := []string{}
	for _, field := range schema.Required {
		_, wasDefault := previousDefaults[field]
		_, remainsDefault := p.DefaultValues[field]
		if wasDefault && !remainsDefault {
			removed = append(removed, field)
		}
	}
	return removed, nil
}

// EffectiveSchema returns a copy of the provider schema with secret overrides applied.
func (p ProviderType) EffectiveSchema() (ProviderSchema, error) {
	if p.effectiveSchema.IsEmpty() {
		schema, err := p.calcEffectiveSchema()
		if err != nil {
			return ProviderSchema{}, nil
		}
		p.effectiveSchema = schema
	}
	return p.effectiveSchema, nil
}

func (p ProviderType) calcEffectiveSchema() (ProviderSchema, error) {
	if p.Schema.IsEmpty() || len(p.SecretOverrides) == 0 {
		return p.Schema, nil
	}
	var root map[string]any
	if err := json.Unmarshal(p.Schema.Provider, &root); err != nil {
		return ProviderSchema{}, fmt.Errorf("decode provider schema: %w", err)
	}
	for _, override := range p.SecretOverrides {
		pointer, err := jsonpointer.New(override)
		if err != nil || pointer.IsEmpty() {
			return ProviderSchema{}, fmt.Errorf("invalid secret override %q", override)
		}
		markSecretOverride(root, pointer.DecodedTokens())
	}
	effective, err := json.Marshal(root)
	if err != nil {
		return ProviderSchema{}, fmt.Errorf("encode provider schema: %w", err)
	}
	return ProviderSchema{Provider: effective}, nil
}

func (s ProviderSchema) validateDefaults(values map[string]any) error {
	if s.IsEmpty() {
		return meta.NewEntityValErrorField("Provider Type", "default_values", "provider schema is not synchronized")
	}
	var schema map[string]json.RawMessage
	if err := json.Unmarshal(s.Provider, &schema); err != nil {
		return err
	}
	// Only top-level keys can be supplied by an individual provider.
	delete(schema, "required")
	partial, err := json.Marshal(schema)
	if err != nil {
		return err
	}
	defaults, err := json.Marshal(values)
	if err != nil {
		return err
	}
	schemaErrors, err := utils.ValidateAgainstSchema(partial, defaults)
	if err != nil {
		return err
	}
	if len(schemaErrors) > 0 {
		return meta.NewFieldSchemaError("default_values", schemaErrors).AsValidationError("Provider Type")
	}
	return nil
}

func markSecretOverride(schema map[string]any, tokens []string) {
	if len(tokens) == 0 {
		schema[SecretSchemaAttribute] = true
		return
	}
	if tokens[0] != "*" {
		properties, _ := schema["properties"].(map[string]any)
		child, _ := properties[tokens[0]].(map[string]any)
		if child != nil {
			markSecretOverride(child, tokens[1:])
		}
		return
	}
	for _, child := range collectionSchemas(schema) {
		markSecretOverride(child, tokens[1:])
	}
}

func collectionSchemas(schema map[string]any) []map[string]any {
	children := make([]map[string]any, 0, 2)
	for _, keyword := range []string{"items", "additionalProperties"} {
		if child, ok := schema[keyword].(map[string]any); ok {
			children = append(children, child)
		}
	}
	if prefixItems, ok := schema["prefixItems"].([]any); ok {
		for _, item := range prefixItems {
			if child, ok := item.(map[string]any); ok {
				children = append(children, child)
			}
		}
	}
	return children
}
