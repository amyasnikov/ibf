package block

import (
	"errors"
	"fmt"
	"maps"
	"regexp"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

var blockNameRegexp = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`)

type Block struct {
	ID          int64
	Name        string
	Template    BlockTemplate
	InitValues  map[string]any
	FinalValues map[string]any
}

func (b *Block) Validate() error {
	errs := meta.NewEntityValidationError("Block")
	errs.AddError(b.validateName())
	errs.AddError(b.validateInitValues())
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

func (b *Block) validateInitValues() error {
	values := make(map[string]any, len(b.InitValues)+len(b.Template.FormFields))
	maps.Copy(values, b.InitValues)

	fieldsByName := make(map[string]Field, len(b.Template.FormFields))
	schemaErrors := []meta.SchemaError{}
	for _, field := range b.Template.FormFields {
		fieldsByName[field.GetName()] = field

		value, err := field.ValidateValue(values[field.GetName()])
		if err == nil {
			values[field.GetName()] = value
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
	b.InitValues = values
	return nil
}

func (b *Block) FillFinalValues(context ValidationContext) error {
	var finalValues map[string]any
	maps.Copy(finalValues, b.InitValues)
	if err := b.Template.ValidateValues(finalValues); err != nil {
		return meta.NewEntityValErrorGeneral("Block", err.Error())
	}
	b.FinalValues = finalValues
	return nil
}
