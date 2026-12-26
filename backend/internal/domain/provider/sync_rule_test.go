package provider

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSyncRuleRequiresBindingsOnlyForValuesWithoutDefaults(t *testing.T) {
	t.Parallel()
	pt := ProviderType{Schema: ProviderSchema{Provider: json.RawMessage(`{
		"type":"object","properties":{"port":{"type":"number"},"host":{"type":"string"}},"required":["port","host"]
	}`)}, DefaultValues: map[string]any{"port": 443}}
	rule := SyncRule{File: "devices.json", NamePath: "/name", Fields: []FieldBinding{{FieldName: "host", Path: "/ip"}}}
	require.NoError(t, pt.ValidateSyncRule(rule))
	rule.Fields = append(rule.Fields, rule.Fields[0])
	require.ErrorContains(t, pt.ValidateSyncRule(rule), "duplicate binding")
	rule.Fields = rule.Fields[:1]
	pt.DefaultValues["port"] = "443"
	require.NoError(t, pt.ValidateSyncRule(rule))
	delete(pt.DefaultValues, "port")
	require.ErrorContains(t, pt.ValidateSyncRule(rule), `"port" requires a binding`)
	rule.NamePath = "/name~2"
	require.ErrorContains(t, pt.ValidateSyncRule(rule), "JSON Pointer")
}

func TestSyncRuleCopiesNestedValuesAndDistinguishesNullFromMissing(t *testing.T) {
	t.Parallel()
	rule := SyncRule{
		NamePath: "/asset~1name",
		Fields: []FieldBinding{
			{FieldName: "size", Path: "/interfaces/0/speed"},
			{FieldName: "address", Path: "/address"},
		},
	}
	record := map[string]any{
		"asset/name": "switch",
		"interfaces": []any{map[string]any{"speed": json.Number("9007199254740993")}},
		"address":    nil,
	}
	name, err := rule.RecordName(record)
	require.NoError(t, err)
	require.Equal(t, "switch", name)
	values := rule.RecordValues(record)
	require.Equal(t, map[string]any{"size": json.Number("9007199254740993"), "address": nil}, values)
	rule.Fields[1].Path = "/address/ip"
	values = rule.RecordValues(record)
	require.Equal(t, map[string]any{"size": json.Number("9007199254740993")}, values)
}

func TestSyncRuleStructureIsValidatedWithoutSchema(t *testing.T) {
	t.Parallel()
	rule := SyncRule{File: "devices.json", NamePath: "/name", Fields: []FieldBinding{{FieldName: "gone", Path: "/ip"}}}
	require.NoError(t, rule.Validate(), "a disabled rule keeps validating after its property leaves the schema")
	pt := ProviderType{Schema: ProviderSchema{Provider: json.RawMessage(`{"type":"object","properties":{}}`)}}
	require.ErrorContains(t, pt.ValidateSyncRule(rule), "unknown provider property")
	require.ErrorContains(t, ProviderType{}.ValidateSyncRule(rule), "schema is not synchronized")

	for _, invalid := range []SyncRule{
		{File: "../devices.json", NamePath: "/name"},
		{File: "devices.json", NamePath: ""},
		{File: "devices.json", NamePath: "/name", Fields: []FieldBinding{{Path: "/ip"}}},
		{File: "devices.json", NamePath: "/name", Fields: []FieldBinding{{FieldName: "host", Path: "ip"}}},
	} {
		require.Error(t, invalid.Validate(), "%+v", invalid)
	}
}

func TestSyncRuleUnescapesPointerTokensInOrder(t *testing.T) {
	t.Parallel()
	rule := SyncRule{NamePath: "/a~01b"}
	name, err := rule.RecordName(map[string]any{"a~1b": "switch", "a/b": "wrong"})
	require.NoError(t, err)
	require.Equal(t, "switch", name)
}
