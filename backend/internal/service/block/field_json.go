package block

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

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
		{
			Path:    "$",
			Message: "must be a JSON array",
		},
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
		return "", meta.SchemaError{
			Path:    "$.type",
			Message: "type is required for a field",
		}
	}
	if !header.Type.IsValid() {
		return "", meta.SchemaError{
			Path:    "$.type",
			Message: "invalid field type",
		}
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
	case domainblock.FieldTypeArray:
		return unmarshalConcreteField[domainblock.ArrayField](data)
	case domainblock.FieldTypeObject:
		return unmarshalConcreteField[domainblock.ObjectField](data)
	default:
		panic(fmt.Sprintf("unsupported field type: %s", fieldType))
	}
}

func unmarshalConcreteField[T domainblock.Field](data []byte) (domainblock.Field, error) {
	var field T
	if err := json.Unmarshal(data, &field); err != nil {
		return nil, err
	}
	return field, nil
}

func indexedFieldSchemaError(index int, schemaError meta.SchemaError) meta.SchemaError {
	if strings.HasPrefix(schemaError.Path, "$[") {
		return schemaError
	}
	schemaError.Path = fmt.Sprintf("$[%d]%s", index, strings.TrimPrefix(schemaError.Path, "$"))
	return schemaError
}
