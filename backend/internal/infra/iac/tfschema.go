package iac

import (
	"encoding/json"
	"fmt"
	"sort"

	tfjson "github.com/hashicorp/terraform-json"
	"github.com/zclconf/go-cty/cty"

	"github.com/amyasnikov/iacinator/internal/domain/provider"
)

// ConvertTFSchema translates a single tfjson.Schema (provider config, resource,
// data source, etc.) into a JSON Schema document (draft-07 compatible).
func ConvertTFSchema(s *tfjson.Schema) (json.RawMessage, error) {
	if s == nil || s.Block == nil {
		return json.Marshal(map[string]any{"type": "object"})
	}
	out := blockToJSONSchema(s.Block)
	return json.Marshal(out)
}

func convertProviderSchema(ps *tfjson.ProviderSchema) (provider.ProviderSchema, error) {
	result := provider.ProviderSchema{}

	if ps.ConfigSchema != nil {
		raw, err := ConvertTFSchema(ps.ConfigSchema)
		if err != nil {
			return result, fmt.Errorf("convert provider config schema: %w", err)
		}
		result.Provider = raw
	}

	if len(ps.ResourceSchemas) > 0 {
		result.Resources = make(map[string]json.RawMessage, len(ps.ResourceSchemas))
		for name, s := range ps.ResourceSchemas {
			raw, err := ConvertTFSchema(s)
			if err != nil {
				return result, fmt.Errorf("convert resource %q schema: %w", name, err)
			}
			result.Resources[name] = raw
		}
	}

	return result, nil
}

func blockToJSONSchema(b *tfjson.SchemaBlock) map[string]any {
	if b == nil {
		return map[string]any{"type": "object"}
	}

	properties := make(map[string]any)
	var required []string

	for name, attr := range b.Attributes {
		properties[name] = attributeToJSONSchema(attr)
		if attr.Required {
			required = append(required, name)
		}
	}

	for name, bt := range b.NestedBlocks {
		properties[name] = nestedBlockToJSONSchema(bt)
		if bt.MinItems > 0 {
			required = append(required, name)
		}
	}

	sort.Strings(required)

	out := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
	}
	if len(properties) > 0 {
		out["properties"] = properties
	}
	if len(required) > 0 {
		out["required"] = required
	}
	return out
}

func attributeToJSONSchema(a *tfjson.SchemaAttribute) map[string]any {
	if a == nil {
		return map[string]any{}
	}
	if a.AttributeNestedType != nil {
		return nestedAttributeToJSONSchema(a.AttributeNestedType)
	}
	return ctyTypeToJSONSchema(a.AttributeType)
}

func ctyTypeToJSONSchema(t cty.Type) map[string]any {
	if t == cty.NilType {
		return map[string]any{}
	}

	switch {
	case t.Equals(cty.String):
		return map[string]any{"type": "string"}
	case t.Equals(cty.Number):
		return map[string]any{"type": "number"}
	case t.Equals(cty.Bool):
		return map[string]any{"type": "boolean"}
	case t.Equals(cty.DynamicPseudoType):
		return map[string]any{}

	case t.IsListType():
		return map[string]any{
			"type":  "array",
			"items": ctyTypeToJSONSchema(t.ElementType()),
		}
	case t.IsSetType():
		return map[string]any{
			"type":  "array",
			"items": ctyTypeToJSONSchema(t.ElementType()),
		}
	case t.IsMapType():
		return map[string]any{
			"type":                 "object",
			"additionalProperties": ctyTypeToJSONSchema(t.ElementType()),
		}

	case t.IsObjectType():
		props := make(map[string]any)
		for k, v := range t.AttributeTypes() {
			props[k] = ctyTypeToJSONSchema(v)
		}
		out := map[string]any{"type": "object"}
		if len(props) > 0 {
			out["properties"] = props
		}
		return out

	case t.IsTupleType():
		elems := t.TupleElementTypes()
		items := make([]any, len(elems))
		for i, e := range elems {
			items[i] = ctyTypeToJSONSchema(e)
		}
		out := map[string]any{"type": "array"}
		if len(items) > 0 {
			out["prefixItems"] = items
		}
		return out

	default:
		return map[string]any{}
	}
}

func nestedAttributeToJSONSchema(n *tfjson.SchemaNestedAttributeType) map[string]any {
	if n == nil {
		return map[string]any{}
	}

	inner := nestedAttrsToObject(n.Attributes)

	return applyNestingMode(n.NestingMode, inner)
}

func nestedBlockToJSONSchema(bt *tfjson.SchemaBlockType) map[string]any {
	if bt == nil {
		return map[string]any{"type": "object"}
	}

	inner := blockToJSONSchema(bt.Block)

	return applyNestingMode(bt.NestingMode, inner)
}

func nestedAttrsToObject(attrs map[string]*tfjson.SchemaAttribute) map[string]any {
	properties := make(map[string]any)
	var required []string

	for name, attr := range attrs {
		properties[name] = attributeToJSONSchema(attr)
		if attr.Required {
			required = append(required, name)
		}
	}

	sort.Strings(required)

	out := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
	}
	if len(properties) > 0 {
		out["properties"] = properties
	}
	if len(required) > 0 {
		out["required"] = required
	}
	return out
}

func applyNestingMode(mode tfjson.SchemaNestingMode, inner map[string]any) map[string]any {
	switch mode {
	case tfjson.SchemaNestingModeSingle, tfjson.SchemaNestingModeGroup:
		return inner
	case tfjson.SchemaNestingModeList, tfjson.SchemaNestingModeSet:
		return map[string]any{
			"type":  "array",
			"items": inner,
		}
	case tfjson.SchemaNestingModeMap:
		return map[string]any{
			"type":                 "object",
			"additionalProperties": inner,
		}
	default:
		return inner
	}
}
