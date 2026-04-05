package iac

import (
	"encoding/json"
	"testing"

	tfjson "github.com/hashicorp/terraform-json"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zclconf/go-cty/cty"
)

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)
	return string(b)
}

func TestCtyTypeToJSONSchema(t *testing.T) {
	tests := []struct {
		name     string
		ctyType  cty.Type
		expected map[string]any
	}{
		{
			name:     "string",
			ctyType:  cty.String,
			expected: map[string]any{"type": "string"},
		},
		{
			name:     "number",
			ctyType:  cty.Number,
			expected: map[string]any{"type": "number"},
		},
		{
			name:     "bool",
			ctyType:  cty.Bool,
			expected: map[string]any{"type": "boolean"},
		},
		{
			name:    "list of strings",
			ctyType: cty.List(cty.String),
			expected: map[string]any{
				"type":  "array",
				"items": map[string]any{"type": "string"},
			},
		},
		{
			name:    "set of numbers",
			ctyType: cty.Set(cty.Number),
			expected: map[string]any{
				"type":  "array",
				"items": map[string]any{"type": "number"},
			},
		},
		{
			name:    "map of strings",
			ctyType: cty.Map(cty.String),
			expected: map[string]any{
				"type":                 "object",
				"additionalProperties": map[string]any{"type": "string"},
			},
		},
		{
			name: "object",
			ctyType: cty.Object(map[string]cty.Type{
				"name": cty.String,
				"age":  cty.Number,
			}),
			expected: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"name": map[string]any{"type": "string"},
					"age":  map[string]any{"type": "number"},
				},
			},
		},
		{
			name:    "tuple",
			ctyType: cty.Tuple([]cty.Type{cty.String, cty.Number}),
			expected: map[string]any{
				"type": "array",
				"prefixItems": []any{
					map[string]any{"type": "string"},
					map[string]any{"type": "number"},
				},
			},
		},
		{
			name:     "dynamic pseudo type",
			ctyType:  cty.DynamicPseudoType,
			expected: map[string]any{},
		},
		{
			name:     "nil type",
			ctyType:  cty.NilType,
			expected: map[string]any{},
		},
		{
			name:    "nested list of objects",
			ctyType: cty.List(cty.Object(map[string]cty.Type{"id": cty.String})),
			expected: map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"id": map[string]any{"type": "string"},
					},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := ctyTypeToJSONSchema(tc.ctyType)
			assert.Equal(t, mustJSON(t, tc.expected), mustJSON(t, result))
		})
	}
}

func TestBlockToJSONSchema(t *testing.T) {
	t.Run("nil block", func(t *testing.T) {
		result := blockToJSONSchema(nil)
		assert.Equal(t, map[string]any{"type": "object"}, result)
	})

	t.Run("empty block", func(t *testing.T) {
		result := blockToJSONSchema(&tfjson.SchemaBlock{})
		expected := map[string]any{
			"type":                 "object",
			"additionalProperties": false,
		}
		assert.Equal(t, mustJSON(t, expected), mustJSON(t, result))
	})

	t.Run("attributes with required and optional", func(t *testing.T) {
		block := &tfjson.SchemaBlock{
			Attributes: map[string]*tfjson.SchemaAttribute{
				"name": {
					AttributeType: cty.String,
					Required:      true,
				},
				"description": {
					AttributeType: cty.String,
					Optional:      true,
				},
				"id": {
					AttributeType: cty.String,
					Computed:      true,
				},
			},
		}
		result := blockToJSONSchema(block)
		resultJSON := mustJSON(t, result)

		var parsed map[string]any
		require.NoError(t, json.Unmarshal([]byte(resultJSON), &parsed))

		assert.Equal(t, "object", parsed["type"])
		assert.Equal(t, false, parsed["additionalProperties"])

		props := parsed["properties"].(map[string]any)
		assert.Contains(t, props, "name")
		assert.Contains(t, props, "description")
		assert.Contains(t, props, "id")

		req := parsed["required"].([]any)
		assert.Equal(t, []any{"name"}, req)
	})

	t.Run("nested blocks", func(t *testing.T) {
		block := &tfjson.SchemaBlock{
			NestedBlocks: map[string]*tfjson.SchemaBlockType{
				"network": {
					NestingMode: tfjson.SchemaNestingModeSingle,
					Block: &tfjson.SchemaBlock{
						Attributes: map[string]*tfjson.SchemaAttribute{
							"cidr": {
								AttributeType: cty.String,
								Required:      true,
							},
						},
					},
				},
				"tags": {
					NestingMode: tfjson.SchemaNestingModeList,
					Block: &tfjson.SchemaBlock{
						Attributes: map[string]*tfjson.SchemaAttribute{
							"key": {
								AttributeType: cty.String,
								Required:      true,
							},
							"value": {
								AttributeType: cty.String,
								Optional:      true,
							},
						},
					},
				},
			},
		}
		result := blockToJSONSchema(block)
		resultJSON := mustJSON(t, result)

		var parsed map[string]any
		require.NoError(t, json.Unmarshal([]byte(resultJSON), &parsed))

		props := parsed["properties"].(map[string]any)

		network := props["network"].(map[string]any)
		assert.Equal(t, "object", network["type"])
		networkProps := network["properties"].(map[string]any)
		assert.Contains(t, networkProps, "cidr")

		tags := props["tags"].(map[string]any)
		assert.Equal(t, "array", tags["type"])
		tagsItems := tags["items"].(map[string]any)
		assert.Equal(t, "object", tagsItems["type"])
	})
}

func TestNestedBlockToJSONSchema(t *testing.T) {
	innerBlock := &tfjson.SchemaBlock{
		Attributes: map[string]*tfjson.SchemaAttribute{
			"port": {AttributeType: cty.Number, Required: true},
		},
	}

	tests := []struct {
		name        string
		blockType   *tfjson.SchemaBlockType
		checkResult func(t *testing.T, result map[string]any)
	}{
		{
			name:      "single nesting",
			blockType: &tfjson.SchemaBlockType{NestingMode: tfjson.SchemaNestingModeSingle, Block: innerBlock},
			checkResult: func(t *testing.T, result map[string]any) {
				assert.Equal(t, "object", result["type"])
				props := result["properties"].(map[string]any)
				assert.Contains(t, props, "port")
			},
		},
		{
			name:      "group nesting",
			blockType: &tfjson.SchemaBlockType{NestingMode: tfjson.SchemaNestingModeGroup, Block: innerBlock},
			checkResult: func(t *testing.T, result map[string]any) {
				assert.Equal(t, "object", result["type"])
			},
		},
		{
			name:      "list nesting",
			blockType: &tfjson.SchemaBlockType{NestingMode: tfjson.SchemaNestingModeList, Block: innerBlock},
			checkResult: func(t *testing.T, result map[string]any) {
				assert.Equal(t, "array", result["type"])
				items := result["items"].(map[string]any)
				assert.Equal(t, "object", items["type"])
			},
		},
		{
			name:      "set nesting",
			blockType: &tfjson.SchemaBlockType{NestingMode: tfjson.SchemaNestingModeSet, Block: innerBlock},
			checkResult: func(t *testing.T, result map[string]any) {
				assert.Equal(t, "array", result["type"])
			},
		},
		{
			name:      "map nesting",
			blockType: &tfjson.SchemaBlockType{NestingMode: tfjson.SchemaNestingModeMap, Block: innerBlock},
			checkResult: func(t *testing.T, result map[string]any) {
				assert.Equal(t, "object", result["type"])
				addl := result["additionalProperties"].(map[string]any)
				assert.Equal(t, "object", addl["type"])
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := nestedBlockToJSONSchema(tc.blockType)
			var parsed map[string]any
			require.NoError(t, json.Unmarshal([]byte(mustJSON(t, result)), &parsed))
			tc.checkResult(t, parsed)
		})
	}
}

func TestNestedAttributeToJSONSchema(t *testing.T) {
	t.Run("single nesting with attributes", func(t *testing.T) {
		nested := &tfjson.SchemaNestedAttributeType{
			NestingMode: tfjson.SchemaNestingModeSingle,
			Attributes: map[string]*tfjson.SchemaAttribute{
				"host": {AttributeType: cty.String, Required: true},
				"port": {AttributeType: cty.Number, Optional: true},
			},
		}
		result := nestedAttributeToJSONSchema(nested)
		resultJSON := mustJSON(t, result)

		var parsed map[string]any
		require.NoError(t, json.Unmarshal([]byte(resultJSON), &parsed))

		assert.Equal(t, "object", parsed["type"])
		props := parsed["properties"].(map[string]any)
		assert.Contains(t, props, "host")
		assert.Contains(t, props, "port")
		req := parsed["required"].([]any)
		assert.Equal(t, []any{"host"}, req)
	})

	t.Run("list nesting", func(t *testing.T) {
		nested := &tfjson.SchemaNestedAttributeType{
			NestingMode: tfjson.SchemaNestingModeList,
			Attributes: map[string]*tfjson.SchemaAttribute{
				"name": {AttributeType: cty.String, Required: true},
			},
		}
		result := nestedAttributeToJSONSchema(nested)
		resultJSON := mustJSON(t, result)

		var parsed map[string]any
		require.NoError(t, json.Unmarshal([]byte(resultJSON), &parsed))

		assert.Equal(t, "array", parsed["type"])
		items := parsed["items"].(map[string]any)
		assert.Equal(t, "object", items["type"])
	})

	t.Run("nil nested type", func(t *testing.T) {
		result := nestedAttributeToJSONSchema(nil)
		assert.Equal(t, map[string]any{}, result)
	})
}

func TestConvertTFSchema(t *testing.T) {
	t.Run("nil schema", func(t *testing.T) {
		raw, err := ConvertTFSchema(nil)
		require.NoError(t, err)

		var parsed map[string]any
		require.NoError(t, json.Unmarshal(raw, &parsed))
		assert.Equal(t, "object", parsed["type"])
	})

	t.Run("schema with nil block", func(t *testing.T) {
		raw, err := ConvertTFSchema(&tfjson.Schema{})
		require.NoError(t, err)

		var parsed map[string]any
		require.NoError(t, json.Unmarshal(raw, &parsed))
		assert.Equal(t, "object", parsed["type"])
	})

	t.Run("full schema with mixed attributes and blocks", func(t *testing.T) {
		schema := &tfjson.Schema{
			Block: &tfjson.SchemaBlock{
				Attributes: map[string]*tfjson.SchemaAttribute{
					"region": {
						AttributeType: cty.String,
						Required:      true,
					},
					"tags": {
						AttributeType: cty.Map(cty.String),
						Optional:      true,
					},
					"instance_id": {
						AttributeType: cty.String,
						Computed:      true,
					},
				},
				NestedBlocks: map[string]*tfjson.SchemaBlockType{
					"network_config": {
						NestingMode: tfjson.SchemaNestingModeSingle,
						Block: &tfjson.SchemaBlock{
							Attributes: map[string]*tfjson.SchemaAttribute{
								"vpc_id": {
									AttributeType: cty.String,
									Required:      true,
								},
								"subnet_ids": {
									AttributeType: cty.List(cty.String),
									Optional:      true,
								},
							},
						},
					},
					"ingress": {
						NestingMode: tfjson.SchemaNestingModeList,
						MinItems:    1,
						Block: &tfjson.SchemaBlock{
							Attributes: map[string]*tfjson.SchemaAttribute{
								"from_port": {AttributeType: cty.Number, Required: true},
								"to_port":   {AttributeType: cty.Number, Required: true},
								"protocol":  {AttributeType: cty.String, Required: true},
							},
						},
					},
				},
			},
		}

		raw, err := ConvertTFSchema(schema)
		require.NoError(t, err)

		var parsed map[string]any
		require.NoError(t, json.Unmarshal(raw, &parsed))

		assert.Equal(t, "object", parsed["type"])
		assert.Equal(t, false, parsed["additionalProperties"])

		props := parsed["properties"].(map[string]any)
		assert.Contains(t, props, "region")
		assert.Contains(t, props, "tags")
		assert.Contains(t, props, "instance_id")
		assert.Contains(t, props, "network_config")
		assert.Contains(t, props, "ingress")

		regionProp := props["region"].(map[string]any)
		assert.Equal(t, "string", regionProp["type"])

		tagsProp := props["tags"].(map[string]any)
		assert.Equal(t, "object", tagsProp["type"])

		networkConfig := props["network_config"].(map[string]any)
		assert.Equal(t, "object", networkConfig["type"])
		ncProps := networkConfig["properties"].(map[string]any)
		assert.Contains(t, ncProps, "vpc_id")
		assert.Contains(t, ncProps, "subnet_ids")

		ingress := props["ingress"].(map[string]any)
		assert.Equal(t, "array", ingress["type"])
		ingressItems := ingress["items"].(map[string]any)
		assert.Equal(t, "object", ingressItems["type"])

		req := parsed["required"].([]any)
		assert.Contains(t, req, "region")
		assert.Contains(t, req, "ingress")
		assert.NotContains(t, req, "tags")
		assert.NotContains(t, req, "instance_id")
	})
}

func TestConvertProviderSchema(t *testing.T) {
	t.Run("provider config and resources", func(t *testing.T) {
		ps := &tfjson.ProviderSchema{
			ConfigSchema: &tfjson.Schema{
				Block: &tfjson.SchemaBlock{
					Attributes: map[string]*tfjson.SchemaAttribute{
						"token": {AttributeType: cty.String, Required: true},
					},
				},
			},
			ResourceSchemas: map[string]*tfjson.Schema{
				"example_thing": {
					Block: &tfjson.SchemaBlock{
						Attributes: map[string]*tfjson.SchemaAttribute{
							"name": {AttributeType: cty.String, Required: true},
							"size": {AttributeType: cty.Number, Optional: true},
						},
					},
				},
			},
		}

		result, err := convertProviderSchema(ps)
		require.NoError(t, err)

		assert.NotNil(t, result.Provider)
		assert.Len(t, result.Resources, 1)
		assert.Contains(t, result.Resources, "example_thing")

		var provParsed map[string]any
		require.NoError(t, json.Unmarshal(result.Provider, &provParsed))
		provProps := provParsed["properties"].(map[string]any)
		assert.Contains(t, provProps, "token")

		var resParsed map[string]any
		require.NoError(t, json.Unmarshal(result.Resources["example_thing"], &resParsed))
		resProps := resParsed["properties"].(map[string]any)
		assert.Contains(t, resProps, "name")
		assert.Contains(t, resProps, "size")
	})

	t.Run("nil config schema", func(t *testing.T) {
		ps := &tfjson.ProviderSchema{
			ResourceSchemas: map[string]*tfjson.Schema{
				"example_res": {
					Block: &tfjson.SchemaBlock{
						Attributes: map[string]*tfjson.SchemaAttribute{
							"id": {AttributeType: cty.String, Computed: true},
						},
					},
				},
			},
		}

		result, err := convertProviderSchema(ps)
		require.NoError(t, err)
		assert.Nil(t, result.Provider)
		assert.Len(t, result.Resources, 1)
	})

	t.Run("no resources", func(t *testing.T) {
		ps := &tfjson.ProviderSchema{
			ConfigSchema: &tfjson.Schema{
				Block: &tfjson.SchemaBlock{
					Attributes: map[string]*tfjson.SchemaAttribute{
						"key": {AttributeType: cty.String, Required: true},
					},
				},
			},
		}

		result, err := convertProviderSchema(ps)
		require.NoError(t, err)
		assert.NotNil(t, result.Provider)
		assert.Nil(t, result.Resources)
	})
}
