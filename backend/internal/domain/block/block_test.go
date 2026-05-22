package block

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
)

type blockOption func(*Block)

func newValidBlock(opts ...blockOption) Block {
	b := Block{
		ID:   1,
		Name: "network-prod_1",
		Template: newValidTemplate(withTemplateFields(
			StringField{BaseField: BaseField{Name: "region", Mode: FieldModeRequired}},
		)),
		Values: map[string]any{
			"region": "eu-central-1",
		},
	}
	for _, opt := range opts {
		opt(&b)
	}
	return b
}

func withBlockName(name string) blockOption {
	return func(b *Block) {
		b.Name = name
	}
}

func withBlockTemplate(template BlockTemplate) blockOption {
	return func(b *Block) {
		b.Template = template
	}
}

func withBlockValues(values map[string]any) blockOption {
	return func(b *Block) {
		b.Values = values
	}
}

func withBlockRequiresValidation(requiresValidation bool) blockOption {
	return func(b *Block) {
		b.RequiresValidation = requiresValidation
	}
}

type fakeBlockField struct {
	name string
	err  error
}

func (f fakeBlockField) GetName() string {
	return f.name
}

func (f fakeBlockField) GetType() FieldType {
	return FieldTypeString
}

func (f fakeBlockField) GetMode() FieldMode {
	return FieldModeRequired
}

func (f fakeBlockField) Validate() error {
	return nil
}

func (f fakeBlockField) ValidateValue(any) (any, error) {
	return nil, f.err
}

type fakeBlockValidator struct {
	err    error
	values map[string]any
}

func (v *fakeBlockValidator) ValidateValues(values map[string]any) error {
	v.values = values
	return v.err
}

func (v *fakeBlockValidator) ValidateCode() error {
	return nil
}

func (v *fakeBlockValidator) GetType() ValidatorType {
	return ValidatorTypeJS
}

func (v *fakeBlockValidator) GetDataSource() datasource.GenericDataSource {
	return datasource.GenericDataSource{}
}

func (v *fakeBlockValidator) GetPath() string {
	return ""
}

func (v *fakeBlockValidator) GetContext() ValidationContext {
	return ValidationContext{}
}

func (v *fakeBlockValidator) Warning() error {
	return nil
}

func TestBlockValidateName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		opts        []blockOption
		wantErrText string
	}{
		{
			name: "valid",
		},
		{
			name: "name starts with underscore",
			opts: []blockOption{withBlockName("_network")},
		},
		{
			name: "name contains hyphen",
			opts: []blockOption{withBlockName("network-prod")},
		},
		{
			name:        "empty name",
			opts:        []blockOption{withBlockName("")},
			wantErrText: "field is required",
		},
		{
			name:        "name too long",
			opts:        []blockOption{withBlockName(strings.Repeat("n", 101))},
			wantErrText: "field must be less than 100 characters",
		},
		{
			name:        "name starts with digit",
			opts:        []blockOption{withBlockName("1network")},
			wantErrText: "must start with a letter or underscore",
		},
		{
			name:        "name contains space",
			opts:        []blockOption{withBlockName("network prod")},
			wantErrText: "then letters, digits, underscores or hyphens",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			block := newValidBlock(test.opts...)
			err := block.Validate()
			if test.wantErrText == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, test.wantErrText)
		})
	}
}

func TestBlockValidateValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		template   BlockTemplate
		values     map[string]any
		wantValues map[string]any
		wantErr    string
	}{
		{
			name: "valid values are normalized with defaults",
			template: newValidTemplate(withTemplateFields(
				StringField{BaseField: BaseField{Name: "region", Mode: FieldModeRequired}},
				NumberField{BaseField: BaseField{Name: "count", Mode: FieldModeOptional}, Default: float64Ptr(2)},
				BooleanField{BaseField: BaseField{Name: "enabled", Mode: FieldModeOptional}, Default: true},
			)),
			values: map[string]any{
				"region": "eu-central-1",
				"count":  3,
			},
			wantValues: map[string]any{
				"region":  "eu-central-1",
				"count":   3.0,
				"enabled": true,
			},
		},
		{
			name: "missing required field",
			template: newValidTemplate(
				withTemplateFields(StringField{BaseField: BaseField{Name: "region", Mode: FieldModeRequired}}),
			),
			values:  map[string]any{},
			wantErr: "Block validation failed. values: invalid schema; $.region: field is required;",
		},
		{
			name: "unknown value is discarded",
			template: newValidTemplate(
				withTemplateFields(StringField{BaseField: BaseField{Name: "region", Mode: FieldModeRequired}}),
			),
			values: map[string]any{
				"region":  "eu-central-1",
				"unknown": "value",
			},
			wantValues: map[string]any{
				"region": "eu-central-1",
			},
		},
		{
			name: "multiple value schema errors",
			template: newValidTemplate(withTemplateFields(
				StringField{BaseField: BaseField{Name: "region", Mode: FieldModeRequired}},
				NumberField{BaseField: BaseField{Name: "count"}, Min: float64Ptr(2)},
			)),
			values: map[string]any{
				"region": "",
				"count":  1.0,
			},
			wantErr: "Block validation failed. values: invalid schema; " +
				"$.region: field is required; $.count: value must be greater than or equal to min;",
		},
		{
			name: "unexpected value validation error",
			template: newValidTemplate(withTemplateFields(
				fakeBlockField{name: "region", err: errors.New("boom")},
			)),
			values:  map[string]any{"region": "eu-central-1"},
			wantErr: "Block validation failed. unexpected error during region field validation: boom;",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			block := newValidBlock(
				withBlockTemplate(test.template),
				withBlockValues(test.values),
			)
			err := block.Validate()
			if test.wantErr == "" {
				assert.NoError(t, err)
				assert.Equal(t, test.wantValues, block.Values)
				return
			}
			assert.EqualError(t, err, test.wantErr)
		})
	}
}

func TestBlockValidateWithContext(t *testing.T) {
	t.Parallel()

	t.Run("runs template validator and clears validation flag", func(t *testing.T) {
		t.Parallel()

		validator := &fakeBlockValidator{}
		block := newValidBlock(
			withBlockRequiresValidation(true),
			withBlockTemplate(newValidTemplate(
				withTemplateFields(
					StringField{BaseField: BaseField{Name: "region", Mode: FieldModeRequired}},
					NumberField{BaseField: BaseField{Name: "count", Mode: FieldModeOptional}, Default: float64Ptr(2)},
				),
				withTemplateValidator(validator),
			)),
			withBlockValues(map[string]any{
				"region": "eu-central-1",
			}),
		)

		err := block.ValidateWithContext(ValidationContext{})

		assert.NoError(t, err)
		assert.False(t, block.RequiresValidation)
		assert.Equal(t, map[string]any{
			"region": "eu-central-1",
			"count":  2.0,
		}, block.Values)
		assert.Equal(t, map[string]any{
			"region": "eu-central-1",
		}, validator.values)
	})

	t.Run("keeps validation flag when template validator fails", func(t *testing.T) {
		t.Parallel()

		block := newValidBlock(
			withBlockRequiresValidation(true),
			withBlockTemplate(newValidTemplate(
				withTemplateFields(StringField{BaseField: BaseField{Name: "region", Mode: FieldModeRequired}}),
				withTemplateValidator(&fakeBlockValidator{err: errors.New("custom validator rejected values")}),
			)),
		)

		err := block.ValidateWithContext(ValidationContext{})

		assert.EqualError(t, err, "Block validation failed. custom validator rejected values;")
		assert.True(t, block.RequiresValidation)
	})
}

func TestBlockGetBoundRelationFields(t *testing.T) {
	t.Parallel()

	block := newValidBlock(
		withBlockTemplate(newValidTemplate(withTemplateFields(
			StringField{BaseField: BaseField{Name: "region"}},
			ProviderField{
				BaseField:      BaseField{Name: "aws"},
				ProviderTypeID: 5,
				ProviderAlias:  "aws",
			},
			BlockField{
				BaseField:       BaseField{Name: "vpc"},
				BlockTemplateID: 6,
				BlockAccessor:   "outputs.id",
			},
		))),
		withBlockValues(map[string]any{
			"region": "eu-central-1",
			"aws":    int64(7),
			"vpc":    int64(8),
		}),
	)

	var fields []BoundRelationField
	for field := range block.GetBoundRelationFields() {
		fields = append(fields, field)
	}

	if assert.Len(t, fields, 2) {
		assert.Equal(t, FieldTypeProvider, fields[0].Field.GetType())
		assert.Equal(t, int64(7), fields[0].Value)
		assert.Equal(t, FieldTypeBlock, fields[1].Field.GetType())
		assert.Equal(t, int64(8), fields[1].Value)
	}
}
