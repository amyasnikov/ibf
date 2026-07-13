package block

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/amyasnikov/iacinator/internal/domain/meta"

	"github.com/stretchr/testify/assert"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
)

type templateOption func(*BlockTemplate)

func newValidTemplate(opts ...templateOption) BlockTemplate {
	t := BlockTemplate{
		ID:   1,
		Name: "network",
		FormFields: []Field{
			StringField{BaseField: BaseField{Name: "region"}},
		},
		Module: IaCModule{Path: "modules/network"},
	}
	for _, opt := range opts {
		opt(&t)
	}
	return t
}

func withTemplateName(name string) templateOption {
	return func(t *BlockTemplate) {
		t.Name = name
	}
}

func withTemplateFields(fields ...Field) templateOption {
	return func(t *BlockTemplate) {
		t.FormFields = fields
	}
}

func withTemplateValidator(validator Validator) templateOption {
	return func(t *BlockTemplate) {
		t.Validator = validator
	}
}

func withTemplateModulePath(path string) templateOption {
	return func(t *BlockTemplate) {
		t.Module.Path = path
	}
}

type fakeTemplateField struct {
	name string
	err  error
}

func (f fakeTemplateField) GetName() string {
	return f.name
}

func (f fakeTemplateField) GetType() FieldType {
	return FieldTypeString
}

func (f fakeTemplateField) GetMode() FieldMode {
	return FieldModeRequired
}

func (f fakeTemplateField) GetDefault() any {
	return ""
}

func (f fakeTemplateField) Validate() error {
	return f.err
}

func (f fakeTemplateField) ValidateValue(value any) (any, error) {
	return value, nil
}

type fakeValidationBackend struct {
	err error
}

func (b fakeValidationBackend) Validate(string) error {
	return b.err
}

func (b fakeValidationBackend) ValidateValues(
	ctx context.Context,
	code string,
	validationContext ValidationContext,
	blk *BlockRepr,
) error {
	return nil
}

func newTemplateValidator(err error) Validator {
	return &FileValidator{
		vType: ValidatorTypeJS,
		dataSource: datasource.GenericDataSource{
			ID:   2,
			Name: "validators",
		},
		file: datasource.DataFile{
			Path: "validate.js",
			Data: []byte("function validate() { return true }"),
		},
		backend: fakeValidationBackend{err: err},
	}
}

func TestBlockTemplateValidateName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		opts        []templateOption
		wantErrText string
	}{
		{
			name: "valid",
		},
		{
			name:        "empty",
			opts:        []templateOption{withTemplateName("")},
			wantErrText: "field is required",
		},
		{
			name:        "starts with digit",
			opts:        []templateOption{withTemplateName("1network")},
			wantErrText: "must start with a letter or underscore",
		},
		{
			name:        "contains hyphen",
			opts:        []templateOption{withTemplateName("core-network")},
			wantErrText: "then letters, digits or underscores",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			template := newValidTemplate(test.opts...)
			err := template.Validate()
			if test.wantErrText == "" {
				assert.NoError(t, err)
				return
			}
			meta.AssertValidationErrorContains(t, err, test.wantErrText)
		})
	}
}

func TestBlockTemplateValidateFields(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		fields  []Field
		wantErr string
	}{
		{
			name: "valid fields",
			fields: []Field{
				StringField{BaseField: BaseField{Name: "region"}},
				NumberField{BaseField: BaseField{Name: "count"}},
			},
		},
		{
			name:   "empty fields",
			fields: []Field{},
		},
		{
			name:    "nil fields",
			fields:  nil,
			wantErr: "BlockTemplate validation failed. form_fields: must not be null;",
		},
		{
			name:   "field schema error",
			fields: []Field{StringField{BaseField: BaseField{Name: "bad-name"}}},
			wantErr: "BlockTemplate validation failed. form_fields: invalid schema; " +
				"$.[?(@.name == 'bad-name')]: name must start with an ASCII letter or underscore " +
				"and contain only ASCII letters, digits, and underscores;",
		},
		{
			name: "unexpected field validation error",
			fields: []Field{
				fakeTemplateField{name: "region", err: errors.New("boom")},
			},
			wantErr: "BlockTemplate validation failed. region: unexpected error during fields validation: boom;",
		},
		{
			name: "duplicate field names",
			fields: []Field{
				StringField{BaseField: BaseField{Name: "region"}},
				NumberField{BaseField: BaseField{Name: "region"}},
			},
			wantErr: "BlockTemplate validation failed. region: duplicate field name;",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			template := newValidTemplate(withTemplateFields(test.fields...))
			err := template.Validate()
			if test.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			meta.AssertValidationErrorContains(t, err, test.wantErr)
		})
	}
}

func TestBlockTemplateValidateModulePath(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		path        string
		wantErrText string
	}{
		{
			name: "nested directory",
			path: filepath.Join("modules", "network"),
		},
		{
			name: "data source root",
			path: ".",
		},
		{
			name: "path requiring cleanup",
			path: "modules//network/../database/",
		},
		{
			name: "maximum length",
			path: strings.Repeat("a", 255),
		},
		{
			name:        "empty path",
			path:        "",
			wantErrText: "iac.path: field is required",
		},
		{
			name:        "path too long",
			path:        strings.Repeat("a", 256),
			wantErrText: "iac.path: field must be less than 255 characters",
		},
		{
			name:        "absolute path",
			path:        filepath.Join(string(filepath.Separator), "tmp", "module"),
			wantErrText: "iac.path: path must be relative",
		},
		{
			name:        "escaping path",
			path:        filepath.Join("..", "module"),
			wantErrText: "iac.path: path must be relative and stay within the data source",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			template := newValidTemplate(withTemplateModulePath(test.path))
			err := template.Validate()
			if test.wantErrText == "" {
				assert.NoError(t, err)
				return
			}
			meta.AssertValidationErrorContains(t, err, test.wantErrText)
		})
	}
}

func TestBlockTemplateGetRelationFields(t *testing.T) {
	t.Parallel()

	template := newValidTemplate(withTemplateFields(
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
	))

	var fields []RelationField
	for field := range template.GetRelationFields() {
		fields = append(fields, field)
	}

	if assert.Len(t, fields, 2) {
		assert.Equal(t, FieldTypeProvider, fields[0].GetType())
		assert.Equal(t, int64(5), fields[0].GetRelationID())
		assert.Equal(t, FieldTypeBlock, fields[1].GetType())
		assert.Equal(t, int64(6), fields[1].GetRelationID())
	}
}

func TestBlockTemplateValidateValidator(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		validator   Validator
		wantErrText string
	}{
		{
			name: "nil validator",
		},
		{
			name:      "valid validator",
			validator: newTemplateValidator(nil),
		},
		{
			name:        "invalid validator",
			validator:   newTemplateValidator(errors.New("bad validator")),
			wantErrText: "validator: custom validation failed: bad validator",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			template := newValidTemplate(withTemplateValidator(test.validator))
			err := template.Validate()
			if test.wantErrText == "" {
				assert.NoError(t, err)
				return
			}
			meta.AssertValidationErrorContains(t, err, test.wantErrText)
		})
	}
}

func TestMissingFileValidator(t *testing.T) {
	t.Parallel()

	validator, err := NewMissingFileValidator(
		ValidatorTypeJS,
		datasource.GenericDataSource{ID: 2, Name: "validators"},
		"validate.js",
		ValidationContext{},
	)
	assert.NoError(t, err)

	template := newValidTemplate(withTemplateValidator(validator))

	assert.NoError(t, template.Validate())
	assert.ErrorContains(t, template.ValidateValues(context.Background(), &Block{}), "does not have validator file")
	assert.ErrorContains(t, validator.Warning(), "does not have validator file")
}
