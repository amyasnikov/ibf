package block

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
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
		{fieldType: FieldTypeProvider, wantValid: true, wantText: "provider"},
		{fieldType: FieldTypeBlock, wantValid: true, wantText: "block"},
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
		BaseField: BaseField{Name: "replicas", Mode: FieldModeOptional},
		Default:   new(float64(2)),
	}
	bound := BoundField[Field]{Field: field, Value: nil, ValueFilled: true}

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
		{name: "region", wantValuePath: "$.region", wantFieldPath: "$.[?(@.name == 'region')]"},
		{name: "_region1", wantValuePath: "$._region1", wantFieldPath: "$.[?(@.name == '_region1')]"},
		{name: "region name", wantValuePath: `$["region name"]`, wantFieldPath: "$.[?(@.name == 'region name')]"},
		{name: "region-name", wantValuePath: `$["region-name"]`, wantFieldPath: "$.[?(@.name == 'region-name')]"},
		{name: `region"name`, wantValuePath: `$["region\"name"]`, wantFieldPath: `$.[?(@.name == 'region"name')]`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			field := BaseField{Name: tt.name}
			assert.Equal(t, tt.wantValuePath, valuePath(tt.name))
			assert.Equal(t, tt.wantValuePath, field.nameAsValuePath())
			assert.Equal(t, tt.wantFieldPath, field.nameAsFieldPath())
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
			field: BaseField{Name: "region_1"},
		},
		{
			name:        "empty",
			field:       BaseField{},
			wantErrText: "name is required",
		},
		{
			name:        "starts with digit",
			field:       BaseField{Name: "1region"},
			wantErrText: "name must start with an ASCII letter or underscore",
		},
		{
			name:        "contains hyphen",
			field:       BaseField{Name: "aws-region"},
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
			field: StringField{BaseField: BaseField{Name: "region"}},
			want:  `{"name":"region","mode":"","type":"string"}`,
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

func TestStringFieldValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		field       StringField
		wantErrText string
	}{
		{
			name:  "valid plain string",
			field: StringField{BaseField: BaseField{Name: "region"}},
		},
		{
			name: "valid regex",
			field: StringField{
				BaseField: BaseField{Name: "region"},
				Regex:     "^[a-z]+-[a-z]+-[0-9]+$",
			},
		},
		{
			name:        "name contains hyphen",
			field:       StringField{BaseField: BaseField{Name: "bad-name"}},
			wantErrText: "contain only ASCII letters, digits, and underscores",
		},
		{
			name: "invalid regex",
			field: StringField{
				BaseField: BaseField{Name: "region"},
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
				BaseField: BaseField{Name: "size"},
				Default:   new("small"),
				Choices:   []string{"small", "large"},
			},
		},
		{
			name: "empty choice",
			field: StringField{
				BaseField: BaseField{Name: "size"},
				Choices:   []string{"small", ""},
			},
			wantErrText: "choices must not contain empty strings",
		},
		{
			name: "duplicate choice",
			field: StringField{
				BaseField: BaseField{Name: "size"},
				Choices:   []string{"small", "small"},
			},
			wantErrText: "choices must be unique",
		},
		{
			name: "default outside choices",
			field: StringField{
				BaseField: BaseField{Name: "size"},
				Default:   new("medium"),
				Choices:   []string{"small", "large"},
			},
			wantErrText: "default must be one of choices",
		},
		{
			name: "regex with choices",
			field: StringField{
				BaseField: BaseField{Name: "size"},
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
		BaseField: BaseField{Name: "size"},
		Choices:   []string{"small", "large"},
	}

	value, err := field.ValidateValue("small")
	assert.NoError(t, err)
	assert.Equal(t, "small", value)

	_, err = field.ValidateValue("medium")
	assert.ErrorContains(t, err, "value must be one of choices")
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
				BaseField: BaseField{Name: "region"},
				Regex:     "^[a-z]+-[a-z]+-[0-9]+$",
			},
			value: "eu-central-1",
			want:  "eu-central-1",
		},
		{
			name: "regex mismatch",
			field: StringField{
				BaseField: BaseField{Name: "region"},
				Regex:     "^[a-z]+-[a-z]+-[0-9]+$",
			},
			value:       "EU",
			wantErrText: "value does not match regex",
		},
		{
			name:        "wrong type",
			field:       StringField{BaseField: BaseField{Name: "region"}},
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
			name:  "empty options omitted",
			field: NumberField{BaseField: BaseField{Name: "replicas"}},
			want:  `{"name":"replicas","mode":"","type":"number"}`,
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
				BaseField: BaseField{Name: "count"},
				Default:   new(float64(2)),
				Min:       new(float64(1)),
				Max:       new(float64(3)),
			},
		},
		{
			name:        "name contains hyphen",
			field:       NumberField{BaseField: BaseField{Name: "bad-name"}},
			wantErrText: "contain only ASCII letters, digits, and underscores",
		},
		{
			name: "min greater than max",
			field: NumberField{
				BaseField: BaseField{Name: "count"},
				Min:       new(float64(3)),
				Max:       new(float64(1)),
			},
			wantErrText: "min must be less than or equal to max",
		},
		{
			name: "default below min",
			field: NumberField{
				BaseField: BaseField{Name: "count"},
				Default:   new(float64(0)),
				Min:       new(float64(1)),
			},
			wantErrText: "default must be greater than or equal to min",
		},
		{
			name: "default above max",
			field: NumberField{
				BaseField: BaseField{Name: "count"},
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
			name:  "float64",
			field: NumberField{BaseField: BaseField{Name: "count"}},
			value: 2.5,
			want:  2.5,
		},
		{
			name:  "int",
			field: NumberField{BaseField: BaseField{Name: "count"}},
			value: 2,
			want:  2.0,
		},
		{
			name:  "int64",
			field: NumberField{BaseField: BaseField{Name: "count"}},
			value: int64(2),
			want:  2.0,
		},
		{
			name:  "json number",
			field: NumberField{BaseField: BaseField{Name: "count"}},
			value: json.Number("2.5"),
			want:  2.5,
		},
		{
			name:        "bad json number",
			field:       NumberField{BaseField: BaseField{Name: "count"}},
			value:       json.Number("wat"),
			wantErrText: "value must be a number",
		},
		{
			name:        "wrong type",
			field:       NumberField{BaseField: BaseField{Name: "count"}},
			value:       "2",
			wantErrText: "value must be a number",
		},
		{
			name: "below min",
			field: NumberField{
				BaseField: BaseField{Name: "count"},
				Min:       new(float64(2)),
			},
			value:       1.0,
			wantErrText: "value must be greater than or equal to min",
		},
		{
			name: "above max",
			field: NumberField{
				BaseField: BaseField{Name: "count"},
				Max:       new(float64(2)),
			},
			value:       3.0,
			wantErrText: "value must be less than or equal to max",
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

	assert.NoError(t, BooleanField{BaseField: BaseField{Name: "enabled"}}.Validate())

	err := BooleanField{BaseField: BaseField{Name: "bad-name"}}.Validate()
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
			field: BooleanField{BaseField: BaseField{Name: "enabled"}},
			value: false,
			want:  false,
		},
		{
			name:        "wrong type",
			field:       BooleanField{BaseField: BaseField{Name: "enabled"}},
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
				BaseField:      BaseField{Name: "provider"},
				ProviderTypeID: 1,
				ProviderAlias:  "aws_default",
			},
		},
		{
			name: "name contains hyphen",
			field: ProviderField{
				BaseField:      BaseField{Name: "bad-name"},
				ProviderTypeID: 1,
				ProviderAlias:  "aws",
			},
			wantErrText: "contain only ASCII letters, digits, and underscores",
		},
		{
			name: "missing provider type",
			field: ProviderField{
				BaseField:     BaseField{Name: "provider"},
				ProviderAlias: "aws",
			},
			wantErrText: "provider_type must be a positive integer",
		},
		{
			name: "empty alias",
			field: ProviderField{
				BaseField:      BaseField{Name: "provider"},
				ProviderTypeID: 1,
			},
		},
		{
			name: "alias contains hyphen",
			field: ProviderField{
				BaseField:      BaseField{Name: "provider"},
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
				BaseField:       BaseField{Name: "network"},
				BlockTemplateID: 1,
				BlockAccessor:   "vpc",
			},
		},
		{
			name: "valid dotted accessor",
			field: BlockField{
				BaseField:       BaseField{Name: "network"},
				BlockTemplateID: 1,
				BlockAccessor:   "module.vpc",
			},
		},
		{
			name: "name contains hyphen",
			field: BlockField{
				BaseField:       BaseField{Name: "bad-name"},
				BlockTemplateID: 1,
				BlockAccessor:   "vpc",
			},
			wantErrText: "contain only ASCII letters, digits, and underscores",
		},
		{
			name: "missing template",
			field: BlockField{
				BaseField:     BaseField{Name: "network"},
				BlockAccessor: "vpc",
			},
			wantErrText: "block_template must be a positive integer",
		},
		{
			name: "empty accessor",
			field: BlockField{
				BaseField:       BaseField{Name: "network"},
				BlockTemplateID: 1,
			},
			wantErrText: "block_accessor is required",
		},
		{
			name: "empty accessor segment",
			field: BlockField{
				BaseField:       BaseField{Name: "network"},
				BlockTemplateID: 1,
				BlockAccessor:   "module..vpc",
			},
			wantErrText: "block_accessor must not have empty segments",
		},
		{
			name: "accessor segment contains hyphen",
			field: BlockField{
				BaseField:       BaseField{Name: "network"},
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

	field := ProviderField{BaseField: BaseField{Name: "provider"}}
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
			field: BlockField{BaseField: BaseField{Name: "network"}},
			value: int64(12),
			want:  int64(12),
		},
		{
			name:  "json number",
			field: BlockField{BaseField: BaseField{Name: "network"}},
			value: json.Number("12"),
			want:  int64(12),
		},
		{
			name:        "zero int64",
			field:       BlockField{BaseField: BaseField{Name: "network"}},
			value:       int64(0),
			wantErrText: "value must be a positive integer",
		},
		{
			name:        "bad json number",
			field:       BlockField{BaseField: BaseField{Name: "network"}},
			value:       json.Number("wat"),
			wantErrText: "value must be a positive integer",
		},
		{
			name:        "wrong type",
			field:       BlockField{BaseField: BaseField{Name: "network"}},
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
