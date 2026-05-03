package meta

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFieldError(t *testing.T) {
	t.Parallel()

	err := NewFieldError("name", "is required")
	assert.Equal(t, "name: is required", err.Error())
}

func TestFieldErrorWithSchemaErrors(t *testing.T) {
	t.Parallel()

	err := NewFieldSchemaError("values", []SchemaError{
		{Path: "$.region", Message: "field is required"},
		{Path: "$.count", Message: "value must be a number"},
	})
	assert.Equal(
		t,
		"values: invalid schema; $.region: field is required; $.count: value must be a number",
		err.Error(),
	)
}

func TestEntityValidationErrorAddError(t *testing.T) {
	t.Parallel()

	validationErr := NewEntityValidationError("Entity123")
	assert.NoError(t, validationErr.Err())

	validationErr.AddError(NewFieldError("name", "is required"))
	validationErr.AddError(errors.New("general error"))

	finalErr := validationErr.Err()
	if assert.Error(t, finalErr) {
		assert.Equal(
			t,
			"Entity123 validation failed. name: is required; general error;",
			finalErr.Error(),
		)
	}
}

func TestEntityValidationErrorAddNil(t *testing.T) {
	t.Parallel()

	validationErr := NewEntityValidationError("Entity")
	validationErr.AddError(nil)
	assert.NoError(t, validationErr.Err())
}

func TestDuplicateFieldError(t *testing.T) {
	t.Parallel()

	err := NewDuplicateFieldError("Data Source", map[string]string{
		"name": "main",
	})
	assert.Equal(t, "Data Source with the following field already exists: name=main", err.Error())
}
