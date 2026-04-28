package block

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

var blockNameRegexp = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`)

type Block struct {
	ID       int64
	Name     string
	Template BlockTemplate
	Values   json.RawMessage
}

func (b *Block) Validate() error {
	errs := meta.NewEntityValidationError("Block")
	errs.AddError(b.validateName())
	errs.AddError(b.validateValues())
	return errs.Err()
}

func (b *Block) validateName() error {
	if err := meta.ValidateFieldLength("name", b.Name, 1, 255); err != nil {
		return err
	}
	if !blockNameRegexp.MatchString(b.Name) {
		return meta.NewFieldError(
			"name",
			"must start with a letter or underscore; then letters, digits, underscores or hyphens",
		)
	}
	return nil
}

func (b *Block) validateValues() error {
	values, err := b.decodeValues()
	if err != nil {
		return err
	}

	fieldsByName := make(map[string]Field, len(b.Template.FormFields))
	schemaErrors := []meta.SchemaError{}
	for _, field := range b.Template.FormFields {
		fieldsByName[field.GetName()] = field

		value, err := normalizeValueForField(field, values[field.GetName()])
		if err == nil {
			_, err = field.ValidateValue(value)
		}
		if err == nil {
			continue
		}
		if schemaError, ok := errors.AsType[meta.SchemaError](err); ok {
			schemaErrors = append(schemaErrors, schemaError)
			continue
		}
		return meta.NewFieldError("values", fmt.Sprintf("unexpected error during values validation: %v", err))
	}

	for name := range values {
		if _, ok := fieldsByName[name]; !ok {
			schemaErrors = append(schemaErrors, meta.SchemaError{
				Path:    valuePath(name),
				Message: "field is not allowed",
			})
		}
	}

	if len(schemaErrors) > 0 {
		return meta.NewFieldSchemaError("values", schemaErrors)
	}
	return nil
}

func (b *Block) decodeValues() (map[string]any, error) {
	if len(bytes.TrimSpace(b.Values)) == 0 {
		return nil, meta.NewFieldError("values", "field is required")
	}

	values := map[string]any{}
	dec := json.NewDecoder(bytes.NewReader(b.Values))
	dec.UseNumber()
	if err := dec.Decode(&values); err != nil {
		return nil, meta.NewFieldError("values", "must be a JSON object")
	}
	if values == nil {
		return nil, meta.NewFieldError("values", "must be a JSON object")
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return nil, meta.NewFieldError("values", "must be a single JSON object")
	}
	return values, nil
}

func normalizeValueForField(field Field, value any) (any, error) {
	if value == nil {
		return nil, nil
	}
	if field.GetType() != FieldTypeProvider && field.GetType() != FieldTypeBlock {
		return value, nil
	}

	switch v := value.(type) {
	case json.Number:
		id, err := v.Int64()
		if err == nil {
			return id, nil
		}
		return nil, meta.SchemaError{
			Path:    valuePath(field.GetName()),
			Message: "value must be a positive integer",
		}
	case int64:
		return v, nil
	default:
		return nil, meta.SchemaError{
			Path:    valuePath(field.GetName()),
			Message: "value must be a positive integer",
		}
	}
}

func valuePath(fieldName string) string {
	return fmt.Sprintf("$.%s", fieldName)
}
