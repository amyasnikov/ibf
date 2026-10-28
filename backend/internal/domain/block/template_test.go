package block

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/amyasnikov/infrabuf/internal/domain/datasource"
	"github.com/amyasnikov/infrabuf/internal/domain/filevalidation"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/ports/api"

	"github.com/stretchr/testify/assert"
)

type templateOption func(*BlockTemplate)

func newValidTemplate(opts ...templateOption) BlockTemplate {
	t := BlockTemplate{
		ID:   1,
		Name: "network",
		FormFields: []Field{
			StringField{Name: "region", Mode: FieldModeOptional},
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

func (f fakeTemplateField) validateValueAt(value any, _ []meta.PathSegment) (any, error) {
	return f.ValidateValue(value)
}

func (f fakeTemplateField) withNameAndMode(name string, _ FieldMode) Field {
	f.name = name
	return f
}

type fakeTemplateValidator struct {
	err error
}

func (v fakeTemplateValidator) ValidateCode() error {
	return v.err
}

func (v fakeTemplateValidator) ValidateValues(context.Context, *filevalidation.BlockRepr) error {
	return nil
}

func (v fakeTemplateValidator) GetType() filevalidation.ValidatorType {
	return filevalidation.ValidatorTypeJS
}

func (v fakeTemplateValidator) GetDataSource() meta.Link {
	return meta.Link{ID: 2, Name: "validators"}
}

func (v fakeTemplateValidator) GetPath() string {
	return "validate.js"
}

func (v fakeTemplateValidator) GetContext() filevalidation.ValidationContext {
	return filevalidation.ValidationContext{}
}

func (v fakeTemplateValidator) Warning() error {
	return nil
}

func (v fakeTemplateValidator) SetAPIClient(api.APIClient) {}

func newTemplateValidator(err error) Validator {
	return fakeTemplateValidator{err: err}
}

func TestBlockTemplateSnapshot(t *testing.T) {
	t.Parallel()

	tmpl := newValidTemplate(withTemplateValidator(newTemplateValidator(nil)))
	tmpl.Module.Source = datasource.GenericDataSource{ID: 5, Name: "modules"}

	snapshot, err := tmpl.Snapshot()
	assert.NoError(t, err)
	data, err := json.Marshal(snapshot)
	assert.NoError(t, err)
	assert.JSONEq(t, `{
		"name": "network",
		"form_fields": [{"name": "region", "type": "string", "mode": "optional"}],
		"iac": {"data_source": {"id": 5, "name": "modules"}, "path": "modules/network"},
		"validator": {"type": "javascript", "data_source": {"id": 2, "name": "validators"}, "path": "validate.js",
			"user_context": null}
	}`, string(data))
}

func TestBlockTemplateDataSourceRefs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		tmpl BlockTemplate
		want []int64
	}{
		{
			name: "iac module only",
			tmpl: BlockTemplate{
				Module: IaCModule{
					Source: datasource.GenericDataSource{ID: 5},
				},
			},
			want: []int64{5},
		},
		{
			name: "iac and validator",
			tmpl: BlockTemplate{
				Module: IaCModule{
					Source: datasource.GenericDataSource{ID: 5},
				},
				Validator: fakeTemplateValidator{},
			},
			want: []int64{5, 2},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, test.want, test.tmpl.DataSourceRefs())
		})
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
				StringField{Name: "region", Mode: FieldModeOptional},
				NumberField{Name: "count", Mode: FieldModeOptional},
			},
		},
		{
			name:   "empty fields",
			fields: []Field{},
		},
		{
			name:    "nil fields",
			fields:  nil,
			wantErr: "BlockTemplate validation failed. form_fields: must not be null.",
		},
		{
			name:   "field schema error",
			fields: []Field{StringField{Name: "bad-name", Mode: FieldModeOptional}},
			wantErr: "BlockTemplate validation failed. form_fields: invalid schema. " +
				`Schema Errors: $[?(@.name == "bad-name")]: name must start with an ASCII letter or underscore ` +
				"and contain only ASCII letters, digits, and underscores.",
		},
		{
			name: "unexpected field validation error",
			fields: []Field{
				fakeTemplateField{name: "region", err: errors.New("boom")},
			},
			wantErr: "BlockTemplate validation failed. region: unexpected error during " +
				"fields validation: boom.",
		},
		{
			name: "duplicate field names",
			fields: []Field{
				StringField{Name: "region", Mode: FieldModeOptional},
				NumberField{Name: "region", Mode: FieldModeOptional},
			},
			wantErr: "BlockTemplate validation failed. region: duplicate field name.",
		},
		{
			name: "single context field",
			fields: []Field{
				StringField{Name: "region", Mode: FieldModeOptional},
				ContextField{BaseField: BaseField{Name: "ctx"}},
			},
		},
		{
			name: "multiple context fields",
			fields: []Field{
				ContextField{BaseField: BaseField{Name: "ctx"}},
				ContextField{BaseField: BaseField{Name: "module_ctx"}},
			},
			wantErr: "BlockTemplate validation failed. module_ctx: only one context field is allowed per block template.",
		},
		{
			name: "context field with description",
			fields: []Field{
				ContextField{BaseField: BaseField{Name: "ctx", Description: "Passed context"}},
			},
			wantErr: "context field must not set description",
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
		StringField{Name: "region", Mode: FieldModeOptional},
		ProviderField{
			Name: "aws", Mode: FieldModeOptional,
			ProviderTypeID: 5,
			ProviderAlias:  "aws",
		},
		BlockField{
			Name: "vpc", Mode: FieldModeOptional,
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
