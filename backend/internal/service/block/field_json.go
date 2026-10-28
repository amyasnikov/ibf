package block

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

	domainblock "github.com/amyasnikov/infrabuf/internal/domain/block"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
)

func UnmarshalFields(data []byte) ([]domainblock.Field, error) {
	rawFields, err := rawFieldPayloads(data)
	if err != nil {
		return nil, err
	}

	fields, schemaErrors, err := unmarshalFieldPayloads(rawFields)
	if err != nil {
		return nil, err
	}
	if len(schemaErrors) > 0 {
		return nil, meta.NewFieldSchemaError("form_fields", schemaErrors).AsValidationError("BlockTemplate")
	}
	return fields, nil
}

func rawFieldPayloads(data []byte) ([]json.RawMessage, error) {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		return nil, formFieldsArrayError()
	}

	var rawFields []json.RawMessage
	if err := json.Unmarshal(data, &rawFields); err != nil {
		if _, ok := errors.AsType[*json.UnmarshalTypeError](err); ok {
			return nil, formFieldsArrayError()
		}
		return nil, err
	}
	if rawFields == nil {
		return nil, formFieldsArrayError()
	}
	return rawFields, nil
}

func formFieldsArrayError() error {
	return meta.NewFieldSchemaError("form_fields", []meta.SchemaError{
		meta.NewSchemaError("must be a JSON array"),
	}).AsValidationError("BlockTemplate")
}

func unmarshalFieldPayloads(rawFields []json.RawMessage) ([]domainblock.Field, []meta.SchemaError, error) {
	fields := make([]domainblock.Field, 0, len(rawFields))
	schemaErrors := []meta.SchemaError{}
	for i, rawField := range rawFields {
		field, err := UnmarshalField(rawField)
		if err != nil {
			schemaError, ok := errors.AsType[meta.SchemaError](err)
			if !ok {
				return nil, nil, err
			}
			schemaErrors = append(schemaErrors, indexedFieldSchemaError(i, schemaError))
			continue
		}
		fields = append(fields, field)
	}
	return fields, schemaErrors, nil
}

func UnmarshalField(data []byte) (domainblock.Field, error) {
	fieldType, err := unmarshalFieldType(data)
	if err != nil {
		return nil, err
	}
	return unmarshalFieldByType(fieldType, data)
}

func unmarshalFieldType(data []byte) (domainblock.FieldType, error) {
	var header struct {
		Type domainblock.FieldType `json:"type"`
	}
	if err := json.Unmarshal(data, &header); err != nil {
		return "", err
	}
	if header.Type == "" {
		return "", meta.NewSchemaError("type is required for a field", meta.KeySegment("type"))
	}
	if !header.Type.IsValid() {
		return "", meta.NewSchemaError("invalid field type", meta.KeySegment("type"))
	}
	return header.Type, nil
}

func unmarshalFieldByType(fieldType domainblock.FieldType, data []byte) (domainblock.Field, error) {
	switch fieldType {
	case domainblock.FieldTypeString:
		return unmarshalConcreteField[domainblock.StringField](data)
	case domainblock.FieldTypeNumber:
		return unmarshalConcreteField[domainblock.NumberField](data)
	case domainblock.FieldTypeBoolean:
		return unmarshalConcreteField[domainblock.BooleanField](data)
	case domainblock.FieldTypeProvider:
		return unmarshalConcreteField[domainblock.ProviderField](data)
	case domainblock.FieldTypeBlock:
		return unmarshalConcreteField[domainblock.BlockField](data)
	case domainblock.FieldTypeContext:
		return unmarshalConcreteField[domainblock.ContextField](data)
	case domainblock.FieldTypeArray:
		return unmarshalArrayField(data)
	case domainblock.FieldTypeObject:
		return unmarshalObjectField(data)
	default:
		panic(fmt.Sprintf("unsupported field type: %s", fieldType))
	}
}

func unmarshalObjectField(data []byte) (domainblock.Field, error) {
	var raw struct {
		domainblock.BaseField
		Schema []json.RawMessage `json:"schema"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	schema, err := unmarshalFieldSchema(raw.Schema)
	if err != nil {
		return nil, err
	}
	return domainblock.ObjectField{BaseField: raw.BaseField, Schema: schema}, nil
}

func unmarshalArrayField(data []byte) (domainblock.Field, error) {
	var raw struct {
		domainblock.BaseField
		ItemSchema json.RawMessage `json:"item_schema"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	field := domainblock.ArrayField{BaseField: raw.BaseField}
	if len(raw.ItemSchema) == 0 || bytes.Equal(raw.ItemSchema, []byte("null")) {
		return field, nil
	}
	schema, err := UnmarshalField(raw.ItemSchema)
	if err != nil {
		schemaErr, ok := errors.AsType[meta.SchemaError](err)
		if !ok {
			return nil, err
		}
		schemaErr.PrependPath(meta.KeySegment("item_schema"))
		return nil, schemaErr
	}
	field.ItemSchema = schema
	return field, nil
}

func unmarshalFieldSchema(rawSchema []json.RawMessage) ([]domainblock.Field, error) {
	if rawSchema == nil {
		return nil, nil
	}

	schema := make([]domainblock.Field, 0, len(rawSchema))
	for _, rawField := range rawSchema {
		field, err := UnmarshalField(rawField)
		if err != nil {
			return nil, err
		}
		schema = append(schema, field)
	}
	return schema, nil
}

func unmarshalConcreteField[T domainblock.Field](data []byte) (domainblock.Field, error) {
	var field T
	if err := json.Unmarshal(data, &field); err != nil {
		return nil, err
	}
	return field, nil
}

func indexedFieldSchemaError(index int, schemaError meta.SchemaError) meta.SchemaError {
	schemaError.PrependPath(meta.IndexSegment(index))
	return schemaError
}
