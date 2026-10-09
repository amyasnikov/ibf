package meta

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFieldError(t *testing.T) {
	t.Parallel()

	err := NewFieldError("name", "is required")
	assert.Equal(t, "name: is required.", err.Error())
	assert.Equal(t, "name", err.FieldName)
	assert.Equal(t, "is required", err.ErrorMessage)
}

func TestFieldErrorWithSchemaErrors(t *testing.T) {
	t.Parallel()

	err := NewFieldSchemaError("values", []SchemaError{
		{Path: "$.region", Message: "field is required"},
		{Path: "$.count", Message: "value must be a number"},
	})
	assert.Equal(
		t,
		"values: invalid schema. "+
			"Schema Errors: $.region: field is required; $.count: value must be a number.",
		err.Error(),
	)
	assert.Equal(t, "values", err.FieldName)
	assert.Equal(t, "invalid schema", err.ErrorMessage)
	assert.Equal(t, []SchemaError{
		{Path: "$.region", Message: "field is required"},
		{Path: "$.count", Message: "value must be a number"},
	}, err.SchemaErrors)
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
			"Entity123 validation failed. name: is required. general error.",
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
	assert.Equal(t, "Data Source already exists", err.Error())
}

func TestEntityLockedError(t *testing.T) {
	t.Parallel()

	err := LockedError(EntityTypeInfraScope, 42, Link{ID: 7, Name: "apply"})

	assert.Equal(t, "infra scope is locked", err.Error())
	assert.Equal(t, ErrorKindEntityLocked, err.ErrorKind())
	assert.Equal(t, EntityTypeInfraScope, err.Entity)
	assert.Equal(t, int64(42), err.EntityID)
	assert.Equal(t, int64(7), err.JobID)
	assert.Equal(t, "apply", err.Reason)
	assert.Equal(t, err, err.ErrorExtra())
}
