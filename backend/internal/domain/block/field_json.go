package block

import (
	"encoding/json"
	"fmt"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
)

// UnmarshalField parses a single form_field JSON object into a concrete Field.
func UnmarshalField(data []byte) (Field, error) {
	fieldType, err := unmarshalFieldType(data)
	if err != nil {
		return nil, err
	}
	return unmarshalFieldByType(fieldType, data)
}

func unmarshalFieldType(data []byte) (FieldType, error) {
	var header struct {
		Type FieldType `json:"type"`
	}
	if err := json.Unmarshal(data, &header); err != nil {
		return "", err
	}
	if header.Type == "" {
		return "", meta.NewSchemaError("type is required for a field", "type")
	}
	if !header.Type.IsValid() {
		return "", meta.NewSchemaError("invalid field type", "type")
	}
	return header.Type, nil
}

func unmarshalFieldByType(fieldType FieldType, data []byte) (Field, error) {
	switch fieldType {
	case FieldTypeString:
		return unmarshalConcreteField[StringField](data)
	case FieldTypeNumber:
		return unmarshalConcreteField[NumberField](data)
	case FieldTypeBoolean:
		return unmarshalConcreteField[BooleanField](data)
	case FieldTypeProvider:
		return unmarshalConcreteField[ProviderField](data)
	case FieldTypeBlock:
		return unmarshalConcreteField[BlockField](data)
	case FieldTypeArray:
		return unmarshalConcreteField[ArrayField](data)
	case FieldTypeObject:
		return unmarshalConcreteField[ObjectField](data)
	default:
		panic(fmt.Sprintf("unsupported field type: %s", fieldType))
	}
}

func unmarshalConcreteField[T Field](data []byte) (Field, error) {
	var field T
	if err := json.Unmarshal(data, &field); err != nil {
		return nil, err
	}
	return field, nil
}
