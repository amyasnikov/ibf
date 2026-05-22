package block

import (
	"errors"
	"fmt"
	"regexp"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

var blockNameRegexp = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`)

type Block struct {
	ID                 int64
	Name               string
	Template           BlockTemplate
	Values             map[string]any
	RequiresValidation bool
}

func (b *Block) Validate() error {
	errs := meta.NewEntityValidationError("Block")
	errs.AddError(b.validateName())
	errs.AddError(b.validateValuesViaFields())
	return errs.Err()
}

func (b *Block) validateName() error {
	if err := meta.ValidateFieldLength("name", b.Name, 1, 100); err != nil {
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

// we have to validate the values twice so the user can't change variable type or impose unmnetioned variables
// value validation must be moved to the template level

func (b *Block) validateValuesViaFields() error {
	schemaErrors := []meta.SchemaError{}
	validatedValues := make(map[string]any, len(b.Template.FormFields))
	for bf := range b.GetBoundFields() {
		err := bf.Validate()
		validatedValues[bf.Field.GetName()] = bf.Value
		if err == nil {
			continue
		}
		if schemaError, ok := errors.AsType[meta.SchemaError](err); ok {
			schemaErrors = append(schemaErrors, schemaError)
			continue
		}
		return fmt.Errorf("unexpected error during %s field validation: %w", bf.Field.GetName(), err)
	}
	if len(schemaErrors) > 0 {
		return meta.NewFieldSchemaError("values", schemaErrors)
	}
	b.Values = validatedValues
	return nil
}

func (b *Block) ValidateWithContext(context ValidationContext) error {

	if err := b.Template.ValidateValues(b.Values); err != nil {
		return meta.NewEntityValErrorGeneral("Block", err.Error())
	}
	if err := b.validateValuesViaFields(); err != nil {
		e := meta.NewEntityValidationError("Block")
		e.AddError(err)
		return e.Err()
	}
	b.RequiresValidation = false
	return nil
}

func (b Block) GetBoundFields() <-chan BoundField[Field, any] {
	ch := make(chan BoundField[Field, any])
	go func() {
		for _, field := range b.Template.FormFields {
			value := b.Values[field.GetName()]
			bf := BoundField[Field, any]{
				Field: field,
				Value: value,
			}
			ch <- bf
		}
		close(ch)
	}()
	return ch
}

func (b Block) GetBoundRelationFields() <-chan BoundRelationField {
	ch := make(chan BoundRelationField)
	go func() {
		for bf := range b.GetBoundFields() {
			if brf, ok := bf.Field.(RelationField); ok {
				ch <- BoundRelationField{
					Field: brf,
					Value: bf.Value,
				}
			}
		}
		close(ch)
	}()
	return ch
}
