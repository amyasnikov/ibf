package block

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
)

func TestFieldType(t *testing.T) {
	t.Parallel()

	tests := []struct {
		fieldType FieldType
		wantValid bool
		wantText  string
	}{
		{fieldType: FieldTypeString, wantValid: true, wantText: "string"},
		{fieldType: FieldTypeNumber, wantValid: true, wantText: "number"},
		{fieldType: FieldTypeBoolean, wantValid: true, wantText: "boolean"},
		{fieldType: FieldTypeObject, wantValid: true, wantText: "object"},
		{fieldType: FieldTypeArray, wantValid: true, wantText: "array"},
		{fieldType: FieldTypeProvider, wantValid: true, wantText: "provider"},
		{fieldType: FieldTypeBlock, wantValid: true, wantText: "block"},
		{fieldType: FieldTypeContext, wantValid: true, wantText: "context"},
		{fieldType: FieldType("unknown"), wantValid: false, wantText: "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.wantText, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.wantValid, tt.fieldType.IsValid())
			assert.Equal(t, tt.wantText, tt.fieldType.String())
		})
	}
}

func TestParseFieldType(t *testing.T) {
	t.Parallel()

	fieldType, err := ParseFieldType("string")
	assert.NoError(t, err)
	assert.Equal(t, FieldTypeString, fieldType)

	fieldType, err = ParseFieldType("object")
	assert.NoError(t, err)
	assert.Equal(t, FieldTypeObject, fieldType)

	fieldType, err = ParseFieldType("array")
	assert.NoError(t, err)
	assert.Equal(t, FieldTypeArray, fieldType)

	_, err = ParseFieldType("nope")
	assert.ErrorContains(t, err, "invalid field type")
}

func TestFieldMode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		fieldMode FieldMode
		wantValid bool
		wantText  string
	}{
		{fieldMode: FieldModeRequired, wantValid: true, wantText: "required"},
		{fieldMode: FieldModeOptional, wantValid: true, wantText: "optional"},
		{fieldMode: FieldModeInternal, wantValid: true, wantText: "internal"},
		{fieldMode: FieldMode("unknown"), wantValid: false, wantText: "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.wantText, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.wantValid, tt.fieldMode.IsValid())
			assert.Equal(t, tt.wantText, tt.fieldMode.String())
		})
	}
}

func TestParseFieldMode(t *testing.T) {
	t.Parallel()

	fieldMode, err := ParseFieldMode("required")
	assert.NoError(t, err)
	assert.Equal(t, FieldModeRequired, fieldMode)

	_, err = ParseFieldMode("nope")
	assert.ErrorContains(t, err, "invalid field mode")
}

func TestBoundFieldResolvesDefaultOnlyForEffectiveValue(t *testing.T) {
	t.Parallel()

	field := NumberField{
		Name: "replicas", Mode: FieldModeOptional,
		Default: new(float64(2)),
	}
	bound := BoundField[Field]{Field: field, Value: nil}

	assert.True(t, bound.HasValue())
	assert.Equal(t, 2.0, bound.ValueOrDefault())
}

func TestBaseFieldNameAsPath(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		wantValuePath string
		wantFieldPath string
	}{
		{name: "region", wantValuePath: "$.region", wantFieldPath: `$[?(@.name == "region")]`},
		{name: "_region1", wantValuePath: "$._region1", wantFieldPath: `$[?(@.name == "_region1")]`},
		{name: "region name", wantValuePath: `$["region name"]`, wantFieldPath: `$[?(@.name == "region name")]`},
		{name: "region-name", wantValuePath: `$["region-name"]`, wantFieldPath: `$[?(@.name == "region-name")]`},
		{name: "region'name", wantValuePath: `$["region'name"]`, wantFieldPath: `$[?(@.name == "region'name")]`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			field := BaseField{Name: tt.name}
			valueErr := meta.NewSchemaError("msg", field.nameAsValuePath())
			assert.Equal(t, tt.wantValuePath, valueErr.Path())
			fieldErr := meta.NewSchemaError("msg", field.nameAsFieldPath())
			assert.Equal(t, tt.wantFieldPath, fieldErr.Path())
		})
	}
}

func TestBaseFieldValidateName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		field       BaseField
		wantErrText string
	}{
		{
			name:  "valid",
			field: BaseField{Name: "region_1", Mode: FieldModeOptional},
		},
		{
			name:        "empty",
			field:       BaseField{},
			wantErrText: "name is required",
		},
		{
			name:        "starts with digit",
			field:       BaseField{Name: "1region", Mode: FieldModeOptional},
			wantErrText: "name must start with an ASCII letter or underscore",
		},
		{
			name:        "contains hyphen",
			field:       BaseField{Name: "aws-region", Mode: FieldModeOptional},
			wantErrText: "contain only ASCII letters, digits, and underscores",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.field.validateName()
			if tt.wantErrText == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, tt.wantErrText)
		})
	}
}

func TestStringFieldMarshalJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		field StringField
		want  string
	}{
		{
			name: "constraints",
			field: StringField{
				BaseField: BaseField{Name: "size", Mode: FieldModeOptional},
				Default:   new("small"),
				Choices:   []string{"small", "large"},
			},
			want: `{"name":"size","mode":"optional","default":"small","choices":["small","large"],"type":"string"}`,
		},
		{
			name: "regex",
			field: StringField{
				BaseField: BaseField{Name: "region", Mode: FieldModeRequired},
				Regex:     `^[a-z]+-[a-z]+-[0-9]+$`,
				Secret:    true,
			},
			want: `{"name":"region","mode":"required","regex":"^[a-z]+-[a-z]+-[0-9]+$","secret":true,"type":"string"}`,
		},
		{
			name:  "empty options omitted",
			field: StringField{BaseField: BaseField{Name: "region", Mode: FieldModeOptional}},
			want:  `{"name":"region","mode":"optional","type":"string"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			data, err := json.Marshal(tt.field)
			if !assert.NoError(t, err) {
				return
			}
			assert.JSONEq(t, tt.want, string(data))

			var got StringField
			if assert.NoError(t, json.Unmarshal(data, &got)) {
				assert.Equal(t, tt.field, got)
			}
		})
	}
}

func TestFieldValidateMode(t *testing.T) {
	t.Parallel()

	for _, mode := range []FieldMode{"", "mandatory"} {
		for _, field := range []Field{
			StringField{Name: "region", Mode: mode},
			ObjectField{Name: "config", Mode: mode, Schema: []Field{BooleanField{Name: "on", Mode: FieldModeOptional}}},
			ArrayField{Name: "tags", Mode: mode, ItemSchema: StringField{}},
		} {
			err := field.Validate()
			assertSchemaErrorPath(t, err, fmt.Sprintf(`$[?(@.name == %q)]`, field.GetName()))
			assert.ErrorContains(t, err, "mode must be one of: required, optional, internal")
		}
	}

	t.Run("object sub-field without mode", func(t *testing.T) {
		t.Parallel()
		field := ObjectField{Name: "config", Mode: FieldModeOptional, Schema: []Field{BooleanField{Name: "on"}}}
		err := field.Validate()
		assertSchemaErrorPath(t, err, `$[?(@.name == "config")].schema[?(@.name == "on")]`)
		assert.ErrorContains(t, err, "mode must be one of: required, optional, internal")
	})
}

func TestStringFieldValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		field       StringField
		wantErrText string
	}{
		{
			name:  "valid plain string",
			field: StringField{BaseField: BaseField{Name: "region", Mode: FieldModeOptional}},
		},
		{
			name: "valid regex",
			field: StringField{
				BaseField: BaseField{Name: "region", Mode: FieldModeOptional},
				Regex:     "^[a-z]+-[a-z]+-[0-9]+$",
			},
		},
		{
			name:        "name contains hyphen",
			field:       StringField{BaseField: BaseField{Name: "bad-name", Mode: FieldModeOptional}},
			wantErrText: "contain only ASCII letters, digits, and underscores",
		},
		{
			name: "invalid regex",
			field: StringField{
				BaseField: BaseField{Name: "region", Mode: FieldModeOptional},
				Regex:     "[",
			},
			wantErrText: "regex must be a valid regular expression",
		},
		{
			name: "internal with default",
			field: StringField{
				BaseField: BaseField{Name: "token", Mode: FieldModeInternal},
				Default:   new("generated"),
			},
		},
		{
			name: "internal with choices",
			field: StringField{
				BaseField: BaseField{Name: "size", Mode: FieldModeInternal},
				Choices:   []string{"small", "large"},
			},
			wantErrText: "internal field must not set choices",
		},
		{
			name: "internal with regex",
			field: StringField{
				BaseField: BaseField{Name: "region", Mode: FieldModeInternal},
				Regex:     "^[a-z]+-[a-z]+-[0-9]+$",
			},
			wantErrText: "internal field must not set regex",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.field.Validate()
			if tt.wantErrText == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, tt.wantErrText)
		})
	}
}

func TestStringFieldValidateChoices(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		field       StringField
		wantErrText string
	}{
		{
			name: "valid choices",
			field: StringField{
				BaseField: BaseField{Name: "size", Mode: FieldModeOptional},
				Default:   new("small"),
				Choices:   []string{"small", "large"},
			},
		},
		{
			name: "empty choice",
			field: StringField{
				BaseField: BaseField{Name: "size", Mode: FieldModeOptional},
				Choices:   []string{"small", ""},
			},
			wantErrText: "choices must not contain empty strings",
		},
		{
			name: "duplicate choice",
			field: StringField{
				BaseField: BaseField{Name: "size", Mode: FieldModeOptional},
				Choices:   []string{"small", "small"},
			},
			wantErrText: "choices must be unique",
		},
		{
			name: "default outside choices",
			field: StringField{
				BaseField: BaseField{Name: "size", Mode: FieldModeOptional},
				Default:   new("medium"),
				Choices:   []string{"small", "large"},
			},
			wantErrText: "default must be one of choices",
		},
		{
			name: "regex with choices",
			field: StringField{
				BaseField: BaseField{Name: "size", Mode: FieldModeOptional},
				Regex:     "^small$",
				Choices:   []string{"small", "large"},
			},
			wantErrText: "regex and choices cannot be set simultaneously",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.field.Validate()
			if tt.wantErrText == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, tt.wantErrText)
		})
	}
}

func TestStringFieldValidateValueChoices(t *testing.T) {
	t.Parallel()

	field := StringField{
		Name: "size", Mode: FieldModeOptional,
		Choices: []string{"small", "large"},
	}

	value, err := field.ValidateValue("small")
	assert.NoError(t, err)
	assert.Equal(t, "small", value)

	_, err = field.ValidateValue("medium")
	assert.ErrorContains(t, err, "value must be one of choices: small, large")
}

func TestStringFieldValidateValue(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		field       StringField
		value       any
		want        any
		wantErrText string
	}{
		{
			name:        "required nil",
			field:       StringField{BaseField: BaseField{Name: "region", Mode: FieldModeRequired}},
			wantErrText: "field is required",
		},
		{
			name: "optional nil remains nil",
			field: StringField{
				BaseField: BaseField{Name: "region", Mode: FieldModeOptional},
				Default:   new("eu-central-1"),
			},
		},
		{
			name:        "required empty string",
			field:       StringField{BaseField: BaseField{Name: "region", Mode: FieldModeRequired}},
			value:       "",
			wantErrText: "field is required",
		},
		{
			name: "valid string",
			field: StringField{
				BaseField: BaseField{Name: "region", Mode: FieldModeOptional},
				Regex:     "^[a-z]+-[a-z]+-[0-9]+$",
			},
			value: "eu-central-1",
			want:  "eu-central-1",
		},
		{
			name: "regex mismatch",
			field: StringField{
				BaseField: BaseField{Name: "region", Mode: FieldModeOptional},
				Regex:     "^[a-z]+-[a-z]+-[0-9]+$",
			},
			value:       "EU",
			wantErrText: "value does not match the regex: ^[a-z]+-[a-z]+-[0-9]+$",
		},
		{
			name:        "wrong type",
			field:       StringField{BaseField: BaseField{Name: "region", Mode: FieldModeOptional}},
			value:       1,
			wantErrText: "value must be a string",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := tt.field.ValidateValue(tt.value)
			if tt.wantErrText == "" {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
				return
			}
			assert.ErrorContains(t, err, tt.wantErrText)
		})
	}
}

func TestNumberFieldMarshalJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		field NumberField
		want  string
	}{
		{
			name: "constraints",
			field: NumberField{
				BaseField: BaseField{Name: "replicas", Mode: FieldModeOptional},
				Default:   new(float64(2)),
				Min:       new(float64(1)),
				Max:       new(float64(5)),
			},
			want: `{"name":"replicas","mode":"optional","default":2,"min":1,"max":5,"type":"number"}`,
		},
		{
			name: "float",
			field: NumberField{
				BaseField: BaseField{Name: "ratio", Mode: FieldModeOptional},
				Default:   new(0.5),
				Float:     true,
			},
			want: `{"name":"ratio","mode":"optional","default":0.5,"float":true,"type":"number"}`,
		},
		{
			name:  "empty options omitted",
			field: NumberField{BaseField: BaseField{Name: "replicas", Mode: FieldModeOptional}},
			want:  `{"name":"replicas","mode":"optional","type":"number"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			data, err := json.Marshal(tt.field)
			if !assert.NoError(t, err) {
				return
			}
			assert.JSONEq(t, tt.want, string(data))

			var got NumberField
			if assert.NoError(t, json.Unmarshal(data, &got)) {
				assert.Equal(t, tt.field, got)
			}
		})
	}
}

func TestNumberFieldValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		field       NumberField
		wantErrText string
	}{
		{
			name: "valid",
			field: NumberField{
				BaseField: BaseField{Name: "count", Mode: FieldModeOptional},
				Default:   new(float64(2)),
				Min:       new(float64(1)),
				Max:       new(float64(3)),
			},
		},
		{
			name:        "name contains hyphen",
			field:       NumberField{BaseField: BaseField{Name: "bad-name", Mode: FieldModeOptional}},
			wantErrText: "contain only ASCII letters, digits, and underscores",
		},
		{
			name: "min greater than max",
			field: NumberField{
				BaseField: BaseField{Name: "count", Mode: FieldModeOptional},
				Min:       new(float64(3)),
				Max:       new(float64(1)),
			},
			wantErrText: "min must be less than or equal to max",
		},
		{
			name: "default below min",
			field: NumberField{
				BaseField: BaseField{Name: "count", Mode: FieldModeOptional},
				Default:   new(float64(0)),
				Min:       new(float64(1)),
			},
			wantErrText: "default must be greater than or equal to min",
		},
		{
			name: "default above max",
			field: NumberField{
				BaseField: BaseField{Name: "count", Mode: FieldModeOptional},
				Default:   new(float64(4)),
				Max:       new(float64(3)),
			},
			wantErrText: "default must be less than or equal to max",
		},
		{
			name: "internal with default",
			field: NumberField{
				BaseField: BaseField{Name: "count", Mode: FieldModeInternal},
				Default:   new(float64(2)),
			},
		},
		{
			name: "internal with min",
			field: NumberField{
				BaseField: BaseField{Name: "count", Mode: FieldModeInternal},
				Min:       new(float64(1)),
			},
			wantErrText: "internal field must not set min",
		},
		{
			name: "internal with max",
			field: NumberField{
				BaseField: BaseField{Name: "count", Mode: FieldModeInternal},
				Max:       new(float64(3)),
			},
			wantErrText: "internal field must not set max",
		},
		{
			name: "fractional default without float",
			field: NumberField{
				BaseField: BaseField{Name: "count", Mode: FieldModeOptional},
				Default:   new(1.5),
			},
			wantErrText: "default must be an integer unless float is enabled",
		},
		{
			name: "fractional min without float",
			field: NumberField{
				BaseField: BaseField{Name: "count", Mode: FieldModeOptional},
				Min:       new(0.5),
			},
			wantErrText: "min must be an integer unless float is enabled",
		},
		{
			name: "fractional max without float",
			field: NumberField{
				BaseField: BaseField{Name: "count", Mode: FieldModeOptional},
				Max:       new(2.5),
			},
			wantErrText: "max must be an integer unless float is enabled",
		},
		{
			name: "fractional settings with float",
			field: NumberField{
				BaseField: BaseField{Name: "ratio", Mode: FieldModeOptional},
				Default:   new(1.5),
				Min:       new(0.5),
				Max:       new(2.5),
				Float:     true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.field.Validate()
			if tt.wantErrText == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, tt.wantErrText)
		})
	}
}

func TestNumberFieldValidateValue(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		field       NumberField
		value       any
		want        any
		wantErrText string
	}{
		{
			name:        "required nil",
			field:       NumberField{BaseField: BaseField{Name: "count", Mode: FieldModeRequired}},
			wantErrText: "field is required",
		},
		{
			name: "optional nil remains nil",
			field: NumberField{
				BaseField: BaseField{Name: "count", Mode: FieldModeOptional},
				Default:   new(float64(2)),
			},
		},
		{
			name:  "integral float64",
			field: NumberField{BaseField: BaseField{Name: "count", Mode: FieldModeOptional}},
			value: 2.0,
			want:  2.0,
		},
		{
			name:        "fractional float64 without float",
			field:       NumberField{BaseField: BaseField{Name: "count", Mode: FieldModeOptional}},
			value:       2.5,
			wantErrText: "value must be an integer",
		},
		{
			name:  "fractional float64 with float",
			field: NumberField{BaseField: BaseField{Name: "count", Mode: FieldModeOptional}, Float: true},
			value: 2.5,
			want:  2.5,
		},
		{
			name:  "int",
			field: NumberField{BaseField: BaseField{Name: "count", Mode: FieldModeOptional}},
			value: 2,
			want:  2.0,
		},
		{
			name:  "int64",
			field: NumberField{BaseField: BaseField{Name: "count", Mode: FieldModeOptional}},
			value: int64(2),
			want:  2.0,
		},
		{
			name:  "json number",
			field: NumberField{BaseField: BaseField{Name: "count", Mode: FieldModeOptional}, Float: true},
			value: json.Number("2.5"),
			want:  2.5,
		},
		{
			name:        "bad json number",
			field:       NumberField{BaseField: BaseField{Name: "count", Mode: FieldModeOptional}},
			value:       json.Number("wat"),
			wantErrText: "value must be a number",
		},
		{
			name:        "wrong type",
			field:       NumberField{BaseField: BaseField{Name: "count", Mode: FieldModeOptional}},
			value:       "2",
			wantErrText: "value must be a number",
		},
		{
			name: "below min",
			field: NumberField{
				BaseField: BaseField{Name: "count", Mode: FieldModeOptional},
				Min:       new(float64(2)),
			},
			value:       1.0,
			wantErrText: "value must be greater than or equal to 2",
		},
		{
			name: "above max",
			field: NumberField{
				BaseField: BaseField{Name: "count", Mode: FieldModeOptional},
				Max:       new(float64(2)),
			},
			value:       3.0,
			wantErrText: "value must be less than or equal to 2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := tt.field.ValidateValue(tt.value)
			if tt.wantErrText == "" {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
				return
			}
			assert.ErrorContains(t, err, tt.wantErrText)
		})
	}
}

func TestBooleanFieldValidate(t *testing.T) {
	t.Parallel()

	assert.NoError(t, BooleanField{Name: "enabled", Mode: FieldModeOptional}.Validate())

	err := BooleanField{Name: "bad-name", Mode: FieldModeOptional}.Validate()
	assert.ErrorContains(t, err, "contain only ASCII letters, digits, and underscores")
}

func TestBooleanFieldValidateValue(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		field       BooleanField
		value       any
		want        any
		wantErrText string
	}{
		{
			name:        "required nil",
			field:       BooleanField{BaseField: BaseField{Name: "enabled", Mode: FieldModeRequired}},
			wantErrText: "field is required",
		},
		{
			name: "optional nil remains nil",
			field: BooleanField{
				BaseField: BaseField{Name: "enabled", Mode: FieldModeOptional},
				Default:   new(true),
			},
		},
		{
			name:  "bool",
			field: BooleanField{BaseField: BaseField{Name: "enabled", Mode: FieldModeOptional}},
			value: false,
			want:  false,
		},
		{
			name:        "wrong type",
			field:       BooleanField{BaseField: BaseField{Name: "enabled", Mode: FieldModeOptional}},
			value:       "true",
			wantErrText: "value must be a boolean",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := tt.field.ValidateValue(tt.value)
			if tt.wantErrText == "" {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
				return
			}
			assert.ErrorContains(t, err, tt.wantErrText)
		})
	}
}

func TestProviderFieldValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		field       ProviderField
		wantErrText string
	}{
		{
			name: "valid",
			field: ProviderField{
				BaseField:      BaseField{Name: "provider", Mode: FieldModeOptional},
				ProviderTypeID: 1,
				ProviderAlias:  "aws_default",
			},
		},
		{
			name: "name contains hyphen",
			field: ProviderField{
				BaseField:      BaseField{Name: "bad-name", Mode: FieldModeOptional},
				ProviderTypeID: 1,
				ProviderAlias:  "aws",
			},
			wantErrText: "contain only ASCII letters, digits, and underscores",
		},
		{
			name: "missing provider type",
			field: ProviderField{
				BaseField:     BaseField{Name: "provider", Mode: FieldModeOptional},
				ProviderAlias: "aws",
			},
			wantErrText: "provider_type must be a positive integer",
		},
		{
			name: "empty alias",
			field: ProviderField{
				BaseField:      BaseField{Name: "provider", Mode: FieldModeOptional},
				ProviderTypeID: 1,
			},
		},
		{
			name: "alias contains hyphen",
			field: ProviderField{
				BaseField:      BaseField{Name: "provider", Mode: FieldModeOptional},
				ProviderTypeID: 1,
				ProviderAlias:  "aws-default",
			},
			wantErrText: "contain only ASCII letters, digits, and underscores",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.field.Validate()
			if tt.wantErrText == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, tt.wantErrText)
		})
	}
}

func TestBlockFieldValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		field       BlockField
		wantErrText string
	}{
		{
			name: "valid",
			field: BlockField{
				BaseField:       BaseField{Name: "network", Mode: FieldModeOptional},
				BlockTemplateID: 1,
				BlockAccessor:   "vpc",
			},
		},
		{
			name: "valid dotted accessor",
			field: BlockField{
				BaseField:       BaseField{Name: "network", Mode: FieldModeOptional},
				BlockTemplateID: 1,
				BlockAccessor:   "module.vpc",
			},
		},
		{
			name: "name contains hyphen",
			field: BlockField{
				BaseField:       BaseField{Name: "bad-name", Mode: FieldModeOptional},
				BlockTemplateID: 1,
				BlockAccessor:   "vpc",
			},
			wantErrText: "contain only ASCII letters, digits, and underscores",
		},
		{
			name: "missing template",
			field: BlockField{
				BaseField:     BaseField{Name: "network", Mode: FieldModeOptional},
				BlockAccessor: "vpc",
			},
			wantErrText: "block_template must be a positive integer",
		},
		{
			name: "empty accessor",
			field: BlockField{
				BaseField:       BaseField{Name: "network", Mode: FieldModeOptional},
				BlockTemplateID: 1,
			},
			wantErrText: "block_accessor is required",
		},
		{
			name: "empty accessor segment",
			field: BlockField{
				BaseField:       BaseField{Name: "network", Mode: FieldModeOptional},
				BlockTemplateID: 1,
				BlockAccessor:   "module..vpc",
			},
			wantErrText: "block_accessor must not have empty segments",
		},
		{
			name: "accessor segment contains hyphen",
			field: BlockField{
				BaseField:       BaseField{Name: "network", Mode: FieldModeOptional},
				BlockTemplateID: 1,
				BlockAccessor:   "module.vpc-id",
			},
			wantErrText: "contain only ASCII letters, digits, and underscores",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.field.Validate()
			if tt.wantErrText == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, tt.wantErrText)
		})
	}
}

func TestProviderFieldValidateValue(t *testing.T) {
	t.Parallel()

	field := ProviderField{Name: "provider", Mode: FieldModeOptional}
	value, err := field.ValidateValue(int64(12))
	assert.NoError(t, err)
	assert.Equal(t, int64(12), value)
}

func TestBlockFieldValidateValue(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		field       BlockField
		value       any
		want        any
		wantErrText string
	}{
		{
			name:        "required nil",
			field:       BlockField{BaseField: BaseField{Name: "network", Mode: FieldModeRequired}},
			wantErrText: "field is required",
		},
		{
			name:  "optional nil",
			field: BlockField{BaseField: BaseField{Name: "network", Mode: FieldModeOptional}},
		},
		{
			name:  "int64",
			field: BlockField{BaseField: BaseField{Name: "network", Mode: FieldModeOptional}},
			value: int64(12),
			want:  int64(12),
		},
		{
			name:  "json number",
			field: BlockField{BaseField: BaseField{Name: "network", Mode: FieldModeOptional}},
			value: json.Number("12"),
			want:  int64(12),
		},
		{
			name:        "zero int64",
			field:       BlockField{BaseField: BaseField{Name: "network", Mode: FieldModeOptional}},
			value:       int64(0),
			wantErrText: "value must be a positive integer",
		},
		{
			name:        "bad json number",
			field:       BlockField{BaseField: BaseField{Name: "network", Mode: FieldModeOptional}},
			value:       json.Number("wat"),
			wantErrText: "value must be a positive integer",
		},
		{
			name:        "wrong type",
			field:       BlockField{BaseField: BaseField{Name: "network", Mode: FieldModeOptional}},
			value:       12,
			wantErrText: "value must be a positive integer",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := tt.field.ValidateValue(tt.value)
			if tt.wantErrText == "" {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
				return
			}
			assert.ErrorContains(t, err, tt.wantErrText)
		})
	}
}

func TestContextFieldMarshalJSON(t *testing.T) {
	t.Parallel()

	data, err := json.Marshal(ContextField{BaseField: BaseField{Name: "ctx"}})

	require.NoError(t, err)
	assert.JSONEq(t, `{"name":"ctx","mode":"internal","type":"context"}`, string(data))
}

func TestContextFieldValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		field       ContextField
		wantErrText string
	}{
		{
			name:  "valid without mode",
			field: ContextField{BaseField: BaseField{Name: "ctx"}},
		},
		{
			name:  "valid with internal mode",
			field: ContextField{BaseField: BaseField{Name: "ctx", Mode: FieldModeInternal}},
		},
		{
			name:  "any valid name",
			field: ContextField{BaseField: BaseField{Name: "module_context"}},
		},
		{
			name:        "invalid name",
			field:       ContextField{BaseField: BaseField{Name: "bad-name"}},
			wantErrText: "contain only ASCII letters, digits, and underscores",
		},
		{
			name:        "required mode",
			field:       ContextField{BaseField: BaseField{Name: "ctx", Mode: FieldModeRequired}},
			wantErrText: "context field mode must be internal",
		},
		{
			name:        "optional mode",
			field:       ContextField{BaseField: BaseField{Name: "ctx", Mode: FieldModeOptional}},
			wantErrText: "context field mode must be internal",
		},
		{
			name:        "verbose name",
			field:       ContextField{BaseField: BaseField{Name: "ctx", VerboseName: "Context"}},
			wantErrText: "context field must not set verbose_name",
		},
		{
			name:        "description",
			field:       ContextField{BaseField: BaseField{Name: "ctx", Description: "Passed context"}},
			wantErrText: "context field must not set description",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.field.Validate()
			if tt.wantErrText == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, tt.wantErrText)
		})
	}
}

func TestContextFieldValidateValue(t *testing.T) {
	t.Parallel()

	field := ContextField{BaseField: BaseField{Name: "ctx"}}

	got, err := field.ValidateValue(nil)
	assert.NoError(t, err)
	assert.Nil(t, got)

	_, err = field.ValidateValue("anything")
	assert.ErrorContains(t, err, "context field does not accept a value")
}

func TestObjectFieldGetTypeAndGetDefault(t *testing.T) {
	t.Parallel()

	field := ObjectField{Name: "config", Mode: FieldModeOptional}
	assert.Equal(t, FieldTypeObject, field.GetType())
	assert.Nil(t, field.GetDefault())
}

func assertSchemaErrorPath(t *testing.T, err error, wantPath string) {
	t.Helper()
	assert.Equal(t, wantPath, requireSchemaError(t, err).Path())
}

// requireSchemaError unwraps a single SchemaError from err, which may be
// either a bare meta.SchemaError or a multiSchemaError with one entry.
func requireSchemaError(t *testing.T, err error) meta.SchemaError {
	t.Helper()
	if schemaErr, ok := errors.AsType[meta.SchemaError](err); ok {
		return schemaErr
	}
	multiErr, ok := errors.AsType[multiSchemaError](err)
	require.True(t, ok, "expected SchemaError or multiSchemaError, got %v", err)
	require.Len(t, multiErr.errors, 1)
	return multiErr.errors[0]
}

func TestObjectFieldValidate(t *testing.T) {
	t.Parallel()

	t.Run("valid", func(t *testing.T) {
		t.Parallel()
		field := ObjectField{
			Name: "config", Mode: FieldModeOptional,
			Schema: []Field{
				StringField{Name: "region", Mode: FieldModeRequired},
				NumberField{Name: "replicas", Mode: FieldModeOptional},
			},
		}
		assert.NoError(t, field.Validate())
	})

	t.Run("empty schema", func(t *testing.T) {
		t.Parallel()
		field := ObjectField{Name: "config", Mode: FieldModeOptional}
		err := field.Validate()
		assert.ErrorContains(t, err, "schema must not be empty")
	})

	t.Run("sub-field of invalid type", func(t *testing.T) {
		t.Parallel()
		field := ObjectField{
			Name: "config", Mode: FieldModeOptional,
			Schema: []Field{
				ProviderField{Name: "cloud", Mode: FieldModeRequired, ProviderTypeID: 1},
			},
		}
		err := field.Validate()
		multiErr, ok := errors.AsType[multiSchemaError](err)
		require.True(t, ok)
		require.Len(t, multiErr.errors, 1)
		assert.Equal(
			t,
			`$[?(@.name == "config")].schema[?(@.name == "cloud")]`,
			multiErr.errors[0].Path(),
		)
		assert.Equal(t, "field of type provider cannot be a part of Object Field", multiErr.errors[0].Message)
	})

	t.Run("internal sub-field", func(t *testing.T) {
		t.Parallel()
		field := ObjectField{
			Name: "config", Mode: FieldModeOptional,
			Schema: []Field{
				StringField{Name: "computed", Mode: FieldModeInternal},
			},
		}
		err := field.Validate()
		multiErr, ok := errors.AsType[multiSchemaError](err)
		require.True(t, ok)
		require.Len(t, multiErr.errors, 1)
		assert.Equal(
			t,
			`$[?(@.name == "config")].schema[?(@.name == "computed")]`,
			multiErr.errors[0].Path(),
		)
		assert.Equal(t, "internal field cannot be a part of Object Field", multiErr.errors[0].Message)
	})

	t.Run("secret sub-field", func(t *testing.T) {
		t.Parallel()
		field := ObjectField{
			Name: "config", Mode: FieldModeOptional,
			Schema: []Field{
				StringField{Name: "token", Mode: FieldModeOptional, Secret: true},
			},
		}
		err := field.Validate()
		multiErr, ok := errors.AsType[multiSchemaError](err)
		require.True(t, ok)
		require.Len(t, multiErr.errors, 1)
		assert.Equal(
			t,
			`$[?(@.name == "config")].schema[?(@.name == "token")]`,
			multiErr.errors[0].Path(),
		)
		assert.Equal(t, "secret field cannot be a part of Object Field", multiErr.errors[0].Message)
	})

	t.Run("duplicate sub-field names", func(t *testing.T) {
		t.Parallel()
		field := ObjectField{
			Name: "config", Mode: FieldModeOptional,
			Schema: []Field{
				StringField{Name: "region", Mode: FieldModeRequired},
				NumberField{Name: "region", Mode: FieldModeOptional},
			},
		}
		err := field.Validate()
		multiErr, ok := errors.AsType[multiSchemaError](err)
		require.True(t, ok)
		require.Len(t, multiErr.errors, 1)
		assert.Equal(
			t,
			`$[?(@.name == "config")].schema[?(@.name == "region")]`,
			multiErr.errors[0].Path(),
		)
		assert.Equal(t, "duplicate field name", multiErr.errors[0].Message)
	})

	t.Run("sub-field with invalid name", func(t *testing.T) {
		t.Parallel()
		field := ObjectField{
			Name: "config", Mode: FieldModeOptional,
			Schema: []Field{
				StringField{Name: "bad-name", Mode: FieldModeOptional},
			},
		}
		err := field.Validate()
		multiErr, ok := errors.AsType[multiSchemaError](err)
		require.True(t, ok)
		require.Len(t, multiErr.errors, 1)
		assert.Equal(
			t,
			`$[?(@.name == "config")].schema[?(@.name == "bad-name")]`,
			multiErr.errors[0].Path(),
		)
	})
}

func TestObjectFieldValidateValue(t *testing.T) {
	t.Parallel()

	field := ObjectField{
		Name: "config", Mode: FieldModeRequired,
		Schema: []Field{
			StringField{Name: "region", Mode: FieldModeRequired},
			NumberField{Name: "replicas", Mode: FieldModeOptional},
		},
	}

	t.Run("valid", func(t *testing.T) {
		t.Parallel()
		got, err := field.ValidateValue(map[string]any{
			"region":   "eu-central-1",
			"replicas": 3,
			"unknown":  "dropped",
		})
		require.NoError(t, err)
		assert.Equal(t, map[string]any{
			"region":   "eu-central-1",
			"replicas": float64(3),
		}, got)
	})

	t.Run("required nil", func(t *testing.T) {
		t.Parallel()
		_, err := field.ValidateValue(nil)
		require.Error(t, err)
		assertSchemaErrorPath(t, err, "$.config")
		assert.ErrorContains(t, err, "field is required")
	})

	t.Run("required empty object", func(t *testing.T) {
		t.Parallel()
		_, err := field.ValidateValue(map[string]any{})
		multiErr, ok := errors.AsType[multiSchemaError](err)
		require.True(t, ok)
		paths := []string{multiErr.errors[0].Path(), multiErr.errors[1].Path()}
		assert.ElementsMatch(t, []string{"$.config", "$.config.region"}, paths)
		assert.ErrorContains(t, err, "the object must not be empty")
	})

	t.Run("optional nil", func(t *testing.T) {
		t.Parallel()
		optionalField := field
		optionalField.Mode = FieldModeOptional
		got, err := optionalField.ValidateValue(nil)
		assert.NoError(t, err)
		assert.Nil(t, got)
	})

	t.Run("optional empty object", func(t *testing.T) {
		t.Parallel()
		optionalField := ObjectField{
			Name: "config", Mode: FieldModeOptional,
			Schema: []Field{
				StringField{Name: "region", Mode: FieldModeOptional},
				NumberField{Name: "replicas", Mode: FieldModeOptional},
			},
		}
		got, err := optionalField.ValidateValue(map[string]any{})
		require.NoError(t, err)
		assert.Equal(t, map[string]any{"region": nil, "replicas": nil}, got)
	})

	t.Run("wrong type", func(t *testing.T) {
		t.Parallel()
		_, err := field.ValidateValue("config")
		require.Error(t, err)
		assertSchemaErrorPath(t, err, "$.config")
		assert.ErrorContains(t, err, "the value must be an object")
	})

	t.Run("sub-field error", func(t *testing.T) {
		t.Parallel()
		_, err := field.ValidateValue(map[string]any{"region": 1})
		require.Error(t, err)
		assertSchemaErrorPath(t, err, "$.config.region")
		assert.ErrorContains(t, err, "value must be a string")
	})

	t.Run("missing required sub-field", func(t *testing.T) {
		t.Parallel()
		_, err := field.ValidateValue(map[string]any{"replicas": 3})
		require.Error(t, err)
		assertSchemaErrorPath(t, err, "$.config.region")
		assert.ErrorContains(t, err, "field is required")
	})

	t.Run("multiple sub-field errors", func(t *testing.T) {
		t.Parallel()
		_, err := field.ValidateValue(map[string]any{"region": 1, "replicas": "x"})
		multiErr, ok := errors.AsType[multiSchemaError](err)
		require.True(t, ok)
		require.Len(t, multiErr.errors, 2)
		paths := []string{multiErr.errors[0].Path(), multiErr.errors[1].Path()}
		assert.ElementsMatch(t, []string{"$.config.region", "$.config.replicas"}, paths)
	})

	t.Run("multi-error from nested field", func(t *testing.T) {
		t.Parallel()
		field := ObjectField{
			Name: "config", Mode: FieldModeRequired,
			Schema: []Field{
				ArrayField{
					Name: "items", Mode: FieldModeRequired,
					ItemSchema: StringField{},
				},
			},
		}
		_, err := field.ValidateValue(map[string]any{"items": []any{1, false}})
		multiErr, ok := errors.AsType[multiSchemaError](err)
		require.True(t, ok)
		require.Len(t, multiErr.errors, 2)
		assert.Equal(t, "$.config.items[0]", multiErr.errors[0].Path())
		assert.Equal(t, "$.config.items[1]", multiErr.errors[1].Path())
	})
}

func TestArrayFieldGetTypeAndGetDefault(t *testing.T) {
	t.Parallel()

	field := ArrayField{Name: "tags", Mode: FieldModeOptional}
	assert.Equal(t, FieldTypeArray, field.GetType())
	assert.Nil(t, field.GetDefault())
}

func TestArrayFieldValidate(t *testing.T) {
	t.Parallel()

	t.Run("valid scalar items", func(t *testing.T) {
		t.Parallel()
		for _, schema := range []Field{StringField{}, NumberField{}, BooleanField{}} {
			field := ArrayField{Name: "items", Mode: FieldModeOptional, ItemSchema: schema}
			assert.NoError(t, field.Validate())
		}
	})

	t.Run("valid constrained items", func(t *testing.T) {
		t.Parallel()
		field := ArrayField{
			Name:       "ports",
			Mode:       FieldModeOptional,
			ItemSchema: NumberField{Min: new(float64(1)), Max: new(float64(65535))},
		}
		assert.NoError(t, field.Validate())
	})

	t.Run("valid object items", func(t *testing.T) {
		t.Parallel()
		assert.NoError(t, objectItemsField().Validate())
	})

	t.Run("missing schema", func(t *testing.T) {
		t.Parallel()
		field := ArrayField{Name: "tags", Mode: FieldModeOptional}
		err := field.Validate()
		assertSchemaErrorPath(t, err, `$[?(@.name == "tags")]`)
		assert.ErrorContains(t, err, "schema is required")
	})

	t.Run("unsupported item type", func(t *testing.T) {
		t.Parallel()
		for _, schema := range []Field{
			ArrayField{ItemSchema: StringField{}},
			BlockField{BlockTemplateID: 1, BlockAccessor: "vpc"},
			ContextField{},
		} {
			field := ArrayField{Name: "tags", Mode: FieldModeOptional, ItemSchema: schema}
			err := field.Validate()
			assertSchemaErrorPath(t, err, `$[?(@.name == "tags")].item_schema`)
			assert.ErrorContains(
				t,
				err,
				fmt.Sprintf("field of type %s cannot be a part of Array Field", schema.GetType()),
			)
		}
	})

	t.Run("item schema with name", func(t *testing.T) {
		t.Parallel()
		field := ArrayField{
			Name:       "tags",
			Mode:       FieldModeOptional,
			ItemSchema: StringField{Name: "tag", Mode: FieldModeOptional},
		}
		err := field.Validate()
		assertSchemaErrorPath(t, err, `$[?(@.name == "tags")].item_schema`)
		assert.ErrorContains(t, err, "array item schema must not set name")
	})

	t.Run("item schema with mode", func(t *testing.T) {
		t.Parallel()
		field := ArrayField{Name: "tags", Mode: FieldModeOptional, ItemSchema: StringField{Mode: FieldModeOptional}}
		err := field.Validate()
		assertSchemaErrorPath(t, err, `$[?(@.name == "tags")].item_schema`)
		assert.ErrorContains(t, err, "array item schema must not set mode")
	})

	t.Run("item schema with default", func(t *testing.T) {
		t.Parallel()
		field := ArrayField{Name: "tags", Mode: FieldModeOptional, ItemSchema: StringField{Default: new("a")}}
		err := field.Validate()
		assertSchemaErrorPath(t, err, `$[?(@.name == "tags")].item_schema`)
		assert.ErrorContains(t, err, "array item schema must not set default")
	})

	t.Run("invalid item constraints", func(t *testing.T) {
		t.Parallel()
		field := ArrayField{
			Name:       "ports",
			Mode:       FieldModeOptional,
			ItemSchema: NumberField{Min: new(float64(2)), Max: new(float64(1))},
		}
		err := field.Validate()
		assertSchemaErrorPath(t, err, `$[?(@.name == "ports")].item_schema`)
		assert.ErrorContains(t, err, "min must be less than or equal to max")
	})

	t.Run("secret item", func(t *testing.T) {
		t.Parallel()
		field := ArrayField{Name: "tokens", Mode: FieldModeOptional, ItemSchema: StringField{Secret: true}}
		err := field.Validate()
		assertSchemaErrorPath(t, err, `$[?(@.name == "tokens")].item_schema`)
		assert.ErrorContains(t, err, "secret field cannot be a part of Array Field")
	})

	t.Run("object items without object schema", func(t *testing.T) {
		t.Parallel()
		field := ArrayField{Name: "instances", Mode: FieldModeOptional, ItemSchema: ObjectField{}}
		err := field.Validate()
		assertSchemaErrorPath(t, err, `$[?(@.name == "instances")].item_schema`)
		assert.ErrorContains(t, err, "schema must not be empty")
	})

	t.Run("invalid sub-fields of object items", func(t *testing.T) {
		t.Parallel()
		field := ArrayField{
			Name: "instances", Mode: FieldModeOptional,
			ItemSchema: ObjectField{Schema: []Field{
				NumberField{Name: "computed", Mode: FieldModeInternal},
				StringField{Name: "name", Mode: FieldModeRequired},
				BooleanField{Name: "name", Mode: FieldModeOptional},
				StringField{Name: "token", Mode: FieldModeOptional, Secret: true},
			}},
		}
		err := field.Validate()
		multiErr, ok := errors.AsType[multiSchemaError](err)
		require.True(t, ok)
		require.Len(t, multiErr.errors, 3)
		prefix := `$[?(@.name == "instances")].item_schema.schema`
		assert.Equal(t, prefix+`[?(@.name == "computed")]`, multiErr.errors[0].Path())
		assert.Equal(t, "internal field cannot be a part of Object Field", multiErr.errors[0].Message)
		assert.Equal(t, prefix+`[?(@.name == "name")]`, multiErr.errors[1].Path())
		assert.Equal(t, "duplicate field name", multiErr.errors[1].Message)
		assert.Equal(t, prefix+`[?(@.name == "token")]`, multiErr.errors[2].Path())
		assert.Equal(t, "secret field cannot be a part of Object Field", multiErr.errors[2].Message)
	})
}

func TestArrayFieldValidateValue(t *testing.T) {
	t.Parallel()

	stringField := ArrayField{
		Name: "tags", Mode: FieldModeRequired,
		ItemSchema: StringField{},
	}

	t.Run("valid string items", func(t *testing.T) {
		t.Parallel()
		got, err := stringField.ValidateValue([]any{"a", "b"})
		require.NoError(t, err)
		assert.Equal(t, []any{"a", "b"}, got)
	})

	t.Run("required nil", func(t *testing.T) {
		t.Parallel()
		_, err := stringField.ValidateValue(nil)
		require.Error(t, err)
		assertSchemaErrorPath(t, err, "$.tags")
		assert.ErrorContains(t, err, "field is required")
	})

	t.Run("required empty array", func(t *testing.T) {
		t.Parallel()
		_, err := stringField.ValidateValue([]any{})
		require.Error(t, err)
		assertSchemaErrorPath(t, err, "$.tags")
		assert.ErrorContains(t, err, "the array must not be empty")
	})

	t.Run("optional nil", func(t *testing.T) {
		t.Parallel()
		optionalField := stringField
		optionalField.Mode = FieldModeOptional
		got, err := optionalField.ValidateValue(nil)
		assert.NoError(t, err)
		assert.Nil(t, got)
	})

	t.Run("optional empty array", func(t *testing.T) {
		t.Parallel()
		optionalField := stringField
		optionalField.Mode = FieldModeOptional
		got, err := optionalField.ValidateValue([]any{})
		require.NoError(t, err)
		assert.Equal(t, []any{}, got)
	})

	t.Run("wrong type", func(t *testing.T) {
		t.Parallel()
		_, err := stringField.ValidateValue("tags")
		require.Error(t, err)
		assertSchemaErrorPath(t, err, "$.tags")
		assert.ErrorContains(t, err, "the value must be an array")
	})

	t.Run("wrong item type", func(t *testing.T) {
		t.Parallel()
		_, err := stringField.ValidateValue([]any{"a", 1})
		require.Error(t, err)
		assertSchemaErrorPath(t, err, "$.tags[1]")
		assert.ErrorContains(t, err, "value must be a string")
	})

	t.Run("multiple item errors", func(t *testing.T) {
		t.Parallel()
		_, err := stringField.ValidateValue([]any{"", 1})
		multiErr, ok := errors.AsType[multiSchemaError](err)
		require.True(t, ok)
		require.Len(t, multiErr.errors, 2)
		assert.Equal(t, "$.tags[0]", multiErr.errors[0].Path())
		assert.Equal(t, "$.tags[1]", multiErr.errors[1].Path())
	})

	t.Run("valid number items", func(t *testing.T) {
		t.Parallel()
		field := ArrayField{
			Name: "replicas", Mode: FieldModeRequired,
			ItemSchema: NumberField{Float: true},
		}
		input := []any{1, 2.5}
		got, err := field.ValidateValue(input)
		require.NoError(t, err)
		assert.Equal(t, []any{float64(1), 2.5}, got)
		assert.Equal(t, []any{1, 2.5}, input)
	})

	t.Run("valid boolean items", func(t *testing.T) {
		t.Parallel()
		field := ArrayField{
			Name: "flags", Mode: FieldModeRequired,
			ItemSchema: BooleanField{},
		}
		got, err := field.ValidateValue([]any{true, false})
		require.NoError(t, err)
		assert.Equal(t, []any{true, false}, got)
	})

	t.Run("failed validation does not mutate input", func(t *testing.T) {
		t.Parallel()
		field := ArrayField{
			Name: "replicas", Mode: FieldModeRequired,
			ItemSchema: NumberField{},
		}
		input := []any{1, "invalid"}

		_, err := field.ValidateValue(input)

		require.Error(t, err)
		assert.Equal(t, []any{1, "invalid"}, input)
	})

	t.Run("valid object items", func(t *testing.T) {
		t.Parallel()
		field := objectItemsField()
		got, err := field.ValidateValue([]any{
			map[string]any{"name": "a"},
			map[string]any{"name": "b", "unknown": "dropped"},
		})
		require.NoError(t, err)
		assert.Equal(t, []any{
			map[string]any{"name": "a"},
			map[string]any{"name": "b"},
		}, got)
	})

	t.Run("object item sub-field error", func(t *testing.T) {
		t.Parallel()
		field := objectItemsField()
		_, err := field.ValidateValue([]any{map[string]any{"name": 1}})
		require.Error(t, err)
		assertSchemaErrorPath(t, err, "$.instances[0].name")
		assert.ErrorContains(t, err, "value must be a string")
	})

	t.Run("object item missing required sub-field", func(t *testing.T) {
		t.Parallel()
		field := objectItemsField()
		_, err := field.ValidateValue([]any{map[string]any{"name": "a"}, map[string]any{}})
		multiErr, ok := errors.AsType[multiSchemaError](err)
		require.True(t, ok)
		paths := []string{multiErr.errors[0].Path(), multiErr.errors[1].Path()}
		assert.ElementsMatch(t, []string{"$.instances[1]", "$.instances[1].name"}, paths)
		assert.ErrorContains(t, err, "the object must not be empty")
		assert.ErrorContains(t, err, "field is required")
	})

	t.Run("multiple object item errors", func(t *testing.T) {
		t.Parallel()
		field := ArrayField{
			Name: "instances", Mode: FieldModeRequired,
			ItemSchema: ObjectField{Schema: []Field{
				StringField{Name: "name", Mode: FieldModeRequired},
				NumberField{Name: "replicas", Mode: FieldModeRequired},
			}},
		}
		_, err := field.ValidateValue([]any{map[string]any{"name": 1, "replicas": "many"}})
		multiErr, ok := errors.AsType[multiSchemaError](err)
		require.True(t, ok)
		require.Len(t, multiErr.errors, 2)
		assert.ElementsMatch(t, []string{
			"$.instances[0].name",
			"$.instances[0].replicas",
		}, []string{multiErr.errors[0].Path(), multiErr.errors[1].Path()})
	})
}

func objectItemsField() ArrayField {
	return ArrayField{
		Name: "instances", Mode: FieldModeRequired,
		ItemSchema: ObjectField{Schema: []Field{
			StringField{Name: "name", Mode: FieldModeRequired},
		}},
	}
}
