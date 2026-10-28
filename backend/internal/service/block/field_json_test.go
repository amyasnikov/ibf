package block

import (
	"encoding/json"
	"testing"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainblock "github.com/amyasnikov/infrabuf/internal/domain/block"
)

func TestUnmarshalFields(t *testing.T) {
	t.Parallel()

	fields, err := UnmarshalFields([]byte(`[
		{"name":"region","type":"string","mode":"required","default":"us-east-1","secret":true},
		{"name":"replicas","type":"number","mode":"optional","default":2,"min":1,"max":5},
		{"name":"enabled","type":"boolean","mode":"internal","default":true},
		{"name":"aws","type":"provider","provider_type":7,"provider_alias":"aws"},
		{"name":"network","type":"block","block_template":9,"block_accessor":"outputs.id"}
	]`))

	require.NoError(t, err)
	require.Len(t, fields, 5)
	assert.IsType(t, domainblock.StringField{}, fields[0])
	assert.IsType(t, domainblock.NumberField{}, fields[1])
	assert.IsType(t, domainblock.BooleanField{}, fields[2])
	assert.IsType(t, domainblock.ProviderField{}, fields[3])
	assert.IsType(t, domainblock.BlockField{}, fields[4])
	assert.True(t, fields[0].(domainblock.StringField).Secret)
	assert.Equal(t, int64(7), fields[3].(domainblock.ProviderField).ProviderTypeID)
	assert.Equal(t, int64(9), fields[4].(domainblock.BlockField).BlockTemplateID)
}

func TestUnmarshalFieldsContextField(t *testing.T) {
	t.Parallel()

	fields, err := UnmarshalFields([]byte(`[{"name":"ctx","type":"context"}]`))

	require.NoError(t, err)
	require.Len(t, fields, 1)
	assert.IsType(t, domainblock.ContextField{}, fields[0])
}

func TestUnmarshalFieldsIgnoresSecretForNonStringFields(t *testing.T) {
	t.Parallel()

	fields, err := UnmarshalFields([]byte(`[{"name":"replicas","type":"number","secret":true}]`))

	require.NoError(t, err)
	require.Len(t, fields, 1)
	data, err := json.Marshal(fields[0])
	require.NoError(t, err)
	assert.NotContains(t, string(data), `"secret"`)
}

func TestUnmarshalFieldsAllowsEmptyArray(t *testing.T) {
	t.Parallel()

	fields, err := UnmarshalFields([]byte(`[]`))

	require.NoError(t, err)
	assert.Empty(t, fields)
	assert.NotNil(t, fields)
}

func TestUnmarshalFieldsRejectsNullAndEmptyInput(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		data []byte
	}{
		{name: "null", data: []byte(`null`)},
		{name: "empty", data: []byte(``)},
		{name: "empty string", data: []byte(`""`)},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			_, err := UnmarshalFields(test.data)

			require.Error(t, err)
			meta.AssertValidationErrorContains(
				t,
				err,
				"form_fields: invalid schema",
				"$: must be a JSON array",
			)
		})
	}
}

func TestUnmarshalFieldsContainerTypes(t *testing.T) {
	t.Parallel()

	fields, err := UnmarshalFields([]byte(`[
		{"name":"config","mode":"optional","type":"object","schema":[{"name":"region","type":"string","mode":"required"}]},
		{"name":"tags","mode":"required","type":"array","item_schema":{"type":"string","regex":"^[a-z]+$"}},
		{"name":"instances","mode":"optional","type":"array","item_schema":{"type":"object","schema":[{"name":"name","type":"string","mode":"required"}]}}
	]`))
	require.NoError(t, err)
	require.Len(t, fields, 3)
	assert.IsType(t, domainblock.ObjectField{}, fields[0])
	assert.IsType(t, domainblock.ArrayField{}, fields[1])
	assert.IsType(t, domainblock.ArrayField{}, fields[2])

	objectField, ok := fields[0].(domainblock.ObjectField)
	require.True(t, ok)
	require.Len(t, objectField.Schema, 1)
	assert.Equal(t, "region", objectField.Schema[0].GetName())

	stringArrayField, ok := fields[1].(domainblock.ArrayField)
	require.True(t, ok)
	assert.Equal(t, domainblock.StringField{Regex: "^[a-z]+$"}, stringArrayField.ItemSchema)

	objectArrayField, ok := fields[2].(domainblock.ArrayField)
	require.True(t, ok)
	itemSchema, ok := objectArrayField.ItemSchema.(domainblock.ObjectField)
	require.True(t, ok)
	require.Len(t, itemSchema.Schema, 1)
	assert.Equal(t, "name", itemSchema.Schema[0].GetName())
}

func TestUnmarshalFieldsArrayItemSchemaError(t *testing.T) {
	t.Parallel()

	_, err := UnmarshalFields(
		[]byte(`[{"name":"tags","mode":"required","type":"array","item_schema":{"type":"nope"}}]`),
	)

	require.Error(t, err)
	meta.AssertValidationErrorContains(
		t,
		err,
		"form_fields: invalid schema",
		"$[0].item_schema.type: invalid field type",
	)
}

func TestMarshalArrayFieldOmitsItemNameAndMode(t *testing.T) {
	t.Parallel()

	data, err := json.Marshal(domainblock.ArrayField{
		Name: "tags", Mode: domainblock.FieldModeRequired,
		ItemSchema: domainblock.StringField{Regex: "^[a-z]+$"},
	})

	require.NoError(t, err)
	assert.JSONEq(
		t,
		`{"name":"tags","mode":"required","type":"array","item_schema":{"type":"string","regex":"^[a-z]+$"}}`,
		string(data),
	)
}

func TestUnmarshalFieldsInvalidType(t *testing.T) {
	t.Parallel()

	_, err := UnmarshalFields([]byte(`[{"name":"region","type":"nope"}]`))

	require.Error(t, err)
	meta.AssertValidationErrorContains(
		t,
		err,
		"form_fields: invalid schema",
		"$[0].type: invalid field type",
	)
}

func TestUnmarshalFieldsMissingType(t *testing.T) {
	t.Parallel()

	_, err := UnmarshalFields([]byte(`[{"name":"region"}]`))

	require.Error(t, err)
	meta.AssertValidationErrorContains(
		t,
		err,
		"form_fields: invalid schema",
		"$[0].type: type is required for a field",
	)
}
