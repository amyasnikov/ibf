package block

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

type blockOption func(*Block)

func newValidBlock(opts ...blockOption) Block {
	b := Block{
		ID:   1,
		Name: "network-prod_1",
		Template: newValidTemplate(withTemplateFields(
			StringField{BaseField: BaseField{Name: "region"}},
		)),
		InitValues: map[string]any{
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

func withBlockInitValues(values map[string]any) blockOption {
	return func(b *Block) {
		b.InitValues = values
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
				StringField{BaseField: BaseField{Name: "region"}},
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
			name:     "missing required field",
			template: newValidTemplate(withTemplateFields(StringField{BaseField: BaseField{Name: "region"}})),
			values:   map[string]any{},
			wantErr:  "Block validation failed. values: invalid schema; $.region: field is required;",
		},
		{
			name:     "unknown field",
			template: newValidTemplate(withTemplateFields(StringField{BaseField: BaseField{Name: "region"}})),
			values: map[string]any{
				"region":  "eu-central-1",
				"unknown": "value",
			},
			wantErr: "Block validation failed. values: invalid schema; $.unknown: field is not allowed;",
		},
		{
			name: "multiple value schema errors",
			template: newValidTemplate(withTemplateFields(
				StringField{BaseField: BaseField{Name: "region"}},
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
			wantErr: "Block validation failed. values: unexpected error during values validation: boom;",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			block := newValidBlock(
				withBlockTemplate(test.template),
				withBlockInitValues(test.values),
			)
			err := block.Validate()
			if test.wantErr == "" {
				assert.NoError(t, err)
				assert.Equal(t, test.wantValues, block.InitValues)
				return
			}
			assert.EqualError(t, err, test.wantErr)
		})
	}
}
