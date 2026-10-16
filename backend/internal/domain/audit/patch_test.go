package audit

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
)

func TestBuildChanges(t *testing.T) {
	for _, tc := range []struct {
		name, before, after, want string
	}{
		{"entity added", "", `{"name":"network","values":{"region":"eu"}}`,
			`[{"op":"add","path":"/block/1","old":null,"value":{"name":"network","values":{"region":"eu"}}}]`},
		{"entity deleted", `{"name":"network","values":{"region":"eu"}}`, "",
			`[{"op":"remove","path":"/block/1","old":{"name":"network","values":{"region":"eu"}},"value":null}]`},
		{"empty entity added", "", `{}`, `[{"op":"add","path":"/block/1","old":null,"value":{}}]`},
		{"empty entity deleted", `{}`, "", `[{"op":"remove","path":"/block/1","old":{},"value":null}]`},
		{"absent entity", "", "", `[]`},
		{"nested", `{"values":{"region":"eu","same":true}}`, `{"values":{"region":"us","same":true}}`,
			`[{"op":"replace","path":"/block/1/values/region","old":"eu","value":"us"}]`},
		{"add null", `{}`, `{"a":null}`, `[{"op":"add","path":"/block/1/a","old":null,"value":null}]`},
		{"remove null", `{"a":null}`, `{}`, `[{"op":"remove","path":"/block/1/a","old":null,"value":null}]`},
		{"replace null", `{"a":null}`, `{"a":false}`, `[{"op":"replace","path":"/block/1/a","old":null,"value":false}]`},
		{"replace with null", `{"a":0}`, `{"a":null}`, `[{"op":"replace","path":"/block/1/a","old":0,"value":null}]`},
		{"empty string", `{"a":false}`, `{"a":""}`, `[{"op":"replace","path":"/block/1/a","old":false,"value":""}]`},
		{"arrays", `{"a":[1,2]}`, `{"a":[1,3,4]}`,
			`[{"op":"replace","path":"/block/1/a/1","old":2,"value":3},{"op":"add","path":"/block/1/a/-","old":null,"value":4}]`},
		{"array removal", `{"a":[1,2,3]}`, `{"a":[1]}`,
			`[{"op":"remove","path":"/block/1/a/1","old":2,"value":null},{"op":"remove","path":"/block/1/a/1","old":3,"value":null}]`},
		{"large integer", `{"id":9223372036854775806}`, `{"id":9223372036854775807}`,
			`[{"op":"replace","path":"/block/1/id","old":9223372036854775806,"value":9223372036854775807}]`},
		{"escaped pointer", `{"a/b~c":1}`, `{}`, `[{"op":"remove","path":"/block/1/a~1b~0c","old":1,"value":null}]`},
		{"unchanged", `{"a":null}`, `{"a":null}`, `[]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			changes, err := BuildChanges(meta.EntityTypeBlock, 1, json.RawMessage(tc.before), json.RawMessage(tc.after))
			require.NoError(t, err)
			data, err := json.Marshal(changes)
			require.NoError(t, err)
			require.JSONEq(t, tc.want, string(data))
			// Compare bytes too: JSONEq decodes integers as float64.
			if tc.name == "large integer" {
				require.Contains(t, string(data), `"old":9223372036854775806`)
				require.Contains(t, string(data), `"value":9223372036854775807`)
			}
			var roundTrip []Change
			require.NoError(t, json.Unmarshal(data, &roundTrip))
			encoded, err := json.Marshal(roundTrip)
			require.NoError(t, err)
			require.Equal(t, string(data), string(encoded))
		})
	}
}

func TestBuildChangesInvalidJSON(t *testing.T) {
	for _, docs := range [][2]string{{`{`, `{}`}, {`{}`, `{`}, {`{`, ""}, {"", `{`}} {
		_, err := BuildChanges(meta.EntityTypeBlock, 1, json.RawMessage(docs[0]), json.RawMessage(docs[1]))
		require.Error(t, err)
	}
}

func TestBuildChangesEntityValuesAreDecoded(t *testing.T) {
	snapshot := json.RawMessage(`{"id":9223372036854775807,"values":[null,false,0,""]}`)
	want := map[string]any{
		"id":     json.Number("9223372036854775807"),
		"values": []any{nil, false, json.Number("0"), ""},
	}
	added, err := BuildChanges(meta.EntityTypeInfraScope, 9223372036854775807, nil, snapshot)
	require.NoError(t, err)
	require.Equal(t, []Change{{Op: "add", Path: "/infra_scope/9223372036854775807", Value: want}}, added)
	removed, err := BuildChanges(meta.EntityTypeInfraScope, 9223372036854775807, snapshot, nil)
	require.NoError(t, err)
	require.Equal(t, []Change{{Op: "remove", Path: "/infra_scope/9223372036854775807", Old: want}}, removed)
}
