package audit

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
)

type rawSubject string

func (s rawSubject) GetID() int64             { return 1 }
func (s rawSubject) GetName() string          { return "raw" }
func (s rawSubject) GetType() meta.EntityType { return meta.EntityTypeBlock }
func (s rawSubject) Snapshot() (any, error)   { return json.RawMessage(s), nil }

type secretSubject struct {
	rawSubject
	secrets map[string]any
}

func (s secretSubject) SecretValues() (map[string]any, error) { return s.secrets, nil }

// subjectOf maps an empty document to an absent entity.
func subjectOf(document string) Subject {
	if document == "" {
		return nil
	}
	return rawSubject(document)
}

func TestNewDiffChanges(t *testing.T) {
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
			diff, err := NewDiff(subjectOf(tc.before), subjectOf(tc.after))
			require.NoError(t, err)
			require.Equal(t, []string{}, diff.SecretChanges)
			data, err := json.Marshal(diff.Changes)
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

func TestNewDiffInvalidJSON(t *testing.T) {
	for _, docs := range [][2]string{{`{`, `{}`}, {`{}`, `{`}} {
		_, err := NewDiff(rawSubject(docs[0]), rawSubject(docs[1]))
		require.Error(t, err)
	}
}

func TestNewDiffAddAndRemoveKeepSnapshotValue(t *testing.T) {
	subject := rawSubject(`{"id":1}`)
	added, err := NewDiff(nil, subject)
	require.NoError(t, err)
	require.Equal(t, []Change{{Op: "add", Path: "/block/1", Value: json.RawMessage(subject)}}, added.Changes)
	removed, err := NewDiff(subject, nil)
	require.NoError(t, err)
	require.Equal(t, []Change{{Op: "remove", Path: "/block/1", Old: json.RawMessage(subject)}}, removed.Changes)
}

func TestNewDiffSecretChanges(t *testing.T) {
	withSecrets := func(secrets map[string]any) Subject {
		return secretSubject{rawSubject: `{}`, secrets: secrets}
	}
	for _, tc := range []struct {
		name          string
		before, after Subject
		want          []string
	}{
		{"created", nil, withSecrets(map[string]any{"/b": "x", "/a": nil}), []string{"/block/1/a", "/block/1/b"}},
		{"deleted", withSecrets(map[string]any{"/a": "x"}), nil, []string{"/block/1/a"}},
		{"unchanged", withSecrets(map[string]any{"/a": "x"}), withSecrets(map[string]any{"/a": "x"}), []string{}},
		{"changed", withSecrets(map[string]any{"/a": "x"}), withSecrets(map[string]any{"/a": "y"}), []string{"/block/1/a"}},
		{"set to null", withSecrets(map[string]any{"/a": "x"}), withSecrets(map[string]any{"/a": nil}),
			[]string{"/block/1/a"}},
		{"null added", withSecrets(map[string]any{}), withSecrets(map[string]any{"/a": nil}), []string{"/block/1/a"}},
		{"no secrets", rawSubject(`{}`), rawSubject(`{}`), []string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			diff, err := NewDiff(tc.before, tc.after)
			require.NoError(t, err)
			require.Equal(t, tc.want, diff.SecretChanges)
		})
	}
}

func TestChangesFromDeletePreview(t *testing.T) {
	preview := meta.NewDeletePreview(
		meta.DeletePreviewTarget{Entity: meta.EntityTypeBlock, ID: 1, Name: "target"},
		meta.NewDeletePreviewImpact(
			[]meta.DeletePreviewEntity{{Entity: meta.EntityTypeBlock, Items: []meta.Link{{ID: 2, Name: "blocker"}}}},
			[]meta.DeletePreviewEntity{
				{Entity: meta.EntityTypeBlock, Items: []meta.Link{{ID: 3, Name: "child"}, {ID: 4, Name: "grandchild"}}},
				{Entity: meta.EntityTypeJob, Items: []meta.Link{{ID: 3, Name: "apply"}}},
			},
		),
	)
	require.Equal(t, []Change{
		{Op: "remove", Path: "/block/3", Old: meta.EntityLink{EntityType: meta.EntityTypeBlock, ID: 3, Name: "child"}},
		{
			Op:   "remove",
			Path: "/block/4",
			Old:  meta.EntityLink{EntityType: meta.EntityTypeBlock, ID: 4, Name: "grandchild"},
		},
		{Op: "remove", Path: "/job/3", Old: meta.EntityLink{EntityType: meta.EntityTypeJob, ID: 3, Name: "apply"}},
	}, ChangesFromDeletePreview(preview))
	require.Equal(t, []Change{}, ChangesFromDeletePreview(meta.DeletePreview{}))
}
