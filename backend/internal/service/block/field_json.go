package block

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"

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
		field, err := domainblock.UnmarshalField(rawField)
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

func indexedFieldSchemaError(index int, schemaError meta.SchemaError) meta.SchemaError {
	schemaError.PrependPath(strconv.Itoa(index))
	return schemaError
}
