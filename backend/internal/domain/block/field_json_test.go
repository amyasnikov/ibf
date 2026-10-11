package block

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnmarshalField(t *testing.T) {
	t.Parallel()

	t.Run("object", func(t *testing.T) {
		t.Parallel()
		data := []byte(
			`{"name":"config","mode":"optional","type":"object","schema":[{"name":"region","type":"string","mode":"required"}]}`,
		)
		field, err := UnmarshalField(data)
		require.NoError(t, err)
		objectField, ok := field.(ObjectField)
		require.True(t, ok)
		assert.Equal(t, "config", objectField.GetName())
		assert.Equal(t, FieldModeOptional, objectField.GetMode())
		require.Len(t, objectField.Schema, 1)
		assert.Equal(t, FieldTypeString, objectField.Schema[0].GetType())
		assert.Equal(t, "region", objectField.Schema[0].GetName())
	})

	t.Run("array of strings", func(t *testing.T) {
		t.Parallel()
		data := []byte(`{"name":"tags","mode":"optional","type":"array","item_type":"string"}`)
		field, err := UnmarshalField(data)
		require.NoError(t, err)
		arrayField, ok := field.(ArrayField)
		require.True(t, ok)
		assert.Equal(t, "tags", arrayField.GetName())
		assert.Equal(t, FieldTypeString, arrayField.ItemType)
		assert.Nil(t, arrayField.ItemObjectShema)
	})

	t.Run("array of objects", func(t *testing.T) {
		t.Parallel()
		data := []byte(
			`{"name":"instances","mode":"required","type":"array","item_type":"object","object_schema":[{"name":"name","type":"string","mode":"required"}]}`,
		)
		field, err := UnmarshalField(data)
		require.NoError(t, err)
		arrayField, ok := field.(ArrayField)
		require.True(t, ok)
		assert.Equal(t, FieldTypeObject, arrayField.ItemType)
		require.Len(t, arrayField.ItemObjectShema, 1)
		assert.Equal(t, FieldTypeString, arrayField.ItemObjectShema[0].GetType())
	})

	t.Run("missing type", func(t *testing.T) {
		t.Parallel()
		_, err := UnmarshalField([]byte(`{"name":"region"}`))
		require.Error(t, err)
		assert.ErrorContains(t, err, "type is required for a field")
	})

	t.Run("invalid type", func(t *testing.T) {
		t.Parallel()
		_, err := UnmarshalField([]byte(`{"name":"region","type":"nope"}`))
		require.Error(t, err)
		assert.ErrorContains(t, err, "invalid field type")
	})

	t.Run("invalid sub-field type", func(t *testing.T) {
		t.Parallel()
		data := []byte(`{"name":"config","type":"object","schema":[{"name":"region","type":"nope"}]}`)
		_, err := UnmarshalField(data)
		require.Error(t, err)
		assert.ErrorContains(t, err, "invalid field type")
	})
}

func TestContainerFieldsJSONRoundTrip(t *testing.T) {
	t.Parallel()

	objectField := ObjectField{
		BaseField: BaseField{Name: "config", Mode: FieldModeOptional},
		Schema: []Field{
			StringField{BaseField: BaseField{Name: "region", Mode: FieldModeRequired}},
		},
	}
	data, err := json.Marshal(objectField)
	require.NoError(t, err)
	assert.JSONEq(
		t,
		`{"name":"config","mode":"optional","schema":[{"name":"region","mode":"required","type":"string"}],"type":"object"}`,
		string(data),
	)
	var gotObject ObjectField
	require.NoError(t, json.Unmarshal(data, &gotObject))
	assert.Equal(t, objectField, gotObject)

	arrayField := ArrayField{
		BaseField: BaseField{Name: "tags", Mode: FieldModeRequired},
		ItemType:  FieldTypeString,
	}
	data, err = json.Marshal(arrayField)
	require.NoError(t, err)
	assert.JSONEq(
		t,
		`{"name":"tags","mode":"required","item_type":"string","type":"array"}`,
		string(data),
	)
	var gotArray ArrayField
	require.NoError(t, json.Unmarshal(data, &gotArray))
	assert.Equal(t, arrayField, gotArray)

	objectArrayField := ArrayField{
		BaseField: BaseField{Name: "instances", Mode: FieldModeOptional},
		ItemType:  FieldTypeObject,
		ItemObjectShema: []Field{
			StringField{BaseField: BaseField{Name: "name", Mode: FieldModeRequired}},
		},
	}
	data, err = json.Marshal(objectArrayField)
	require.NoError(t, err)
	assert.JSONEq(
		t,
		`{"name":"instances","mode":"optional","item_type":"object","object_schema":[{"name":"name","mode":"required","type":"string"}],"type":"array"}`,
		string(data),
	)
	var gotObjectArray ArrayField
	require.NoError(t, json.Unmarshal(data, &gotObjectArray))
	assert.Equal(t, objectArrayField, gotObjectArray)
}
