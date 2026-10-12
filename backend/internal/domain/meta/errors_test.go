package meta

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSchemaErrorPath(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  SchemaError
		want string
	}{
		{name: "no path", err: NewSchemaError("msg"), want: "$"},
		{name: "single key", err: NewSchemaError("msg", KeySegment("region")), want: "$.region"},
		{
			name: "multiple keys",
			err:  NewSchemaError("msg", KeySegment("config"), KeySegment("region")),
			want: "$.config.region",
		},
		{
			name: "index",
			err:  NewSchemaError("msg", KeySegment("tags"), IndexSegment(1)),
			want: "$.tags[1]",
		},
		{
			name: "key requiring quotes",
			err:  NewSchemaError("msg", KeySegment("region name")),
			want: `$["region name"]`,
		},
		{
			name: "filter",
			err:  NewSchemaError("msg", FilterSegment("[?(@.name == 'region')]")),
			want: "$.[?(@.name == 'region')]",
		},
		{
			name: "property",
			err:  NewSchemaError("msg", PropertySegment("name", "region")),
			want: "$.[?(@.name == 'region')]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, tt.err.Path())
			assert.Equal(t, tt.want+": msg", tt.err.Error())
		})
	}
}

func TestSchemaErrorPrependPath(t *testing.T) {
	t.Parallel()

	err := NewSchemaError("msg", KeySegment("region"))
	err.PrependPath(KeySegment("config"), IndexSegment(0))
	assert.Equal(t, "$.config[0].region", err.Path())

	err = NewSchemaError("msg")
	err.PrependPath(KeySegment("config"))
	assert.Equal(t, "$.config", err.Path())
}

func TestSchemaErrorDropFirstPathSegment(t *testing.T) {
	t.Parallel()

	err := NewSchemaError("msg", KeySegment("item"), KeySegment("region"))
	err.DropFirstPathSegment()
	assert.Equal(t, "$.region", err.Path())

	err = NewSchemaError("msg", KeySegment("item"))
	err.DropFirstPathSegment()
	assert.Equal(t, "$", err.Path())

	err = NewSchemaError("msg")
	err.DropFirstPathSegment()
	assert.Equal(t, "$", err.Path())
}

func TestSchemaErrorMarshalJSON(t *testing.T) {
	t.Parallel()

	data, err := json.Marshal(NewSchemaError("value must be a string", KeySegment("region")))
	require.NoError(t, err)
	assert.JSONEq(t, `{"message":"value must be a string","path":"$.region"}`, string(data))
}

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
		NewSchemaError("field is required", KeySegment("region")),
		NewSchemaError("value must be a number", KeySegment("count")),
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
		NewSchemaError("field is required", KeySegment("region")),
		NewSchemaError("value must be a number", KeySegment("count")),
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
