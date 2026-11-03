package block

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amyasnikov/infrabuf/internal/domain/filevalidation"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/ports/api"
)

type blockOption func(*Block)

func newValidBlock(opts ...blockOption) Block {
	b := Block{
		ID:   1,
		Name: "network-prod_1",
		Template: newValidTemplate(withTemplateFields(
			StringField{Name: "region", Mode: FieldModeRequired},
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

func withBlockScope(scope ScopeLink) blockOption {
	return func(b *Block) {
		b.Scope = scope
	}
}

func withBlockValues(values map[string]any) blockOption {
	return func(b *Block) {
		b.Values = values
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

func (f fakeBlockField) GetDefault() any {
	return 0
}

func (f fakeBlockField) Validate() error {
	return nil
}

func (f fakeBlockField) ValidateValue(any) (any, error) {
	return nil, f.err
}

func (f fakeBlockField) validateValueAt(value any, _ []meta.PathSegment) (any, error) {
	return f.ValidateValue(value)
}

func (f fakeBlockField) withNameAndMode(name string, _ FieldMode) Field {
	f.name = name
	return f
}

type fakeBlockValidator struct {
	err    error
	repr   *filevalidation.BlockRepr
	mutate func(*filevalidation.BlockRepr)
	values map[string]any
}

func (v *fakeBlockValidator) ValidateValues(_ context.Context, repr *filevalidation.BlockRepr) error {
	v.repr = repr
	if repr != nil {
		v.values = repr.Values
		if v.mutate != nil {
			v.mutate(repr)
		}
	}
	return v.err
}

func (v *fakeBlockValidator) ValidateCode() error {
	return nil
}

func (v *fakeBlockValidator) GetType() filevalidation.ValidatorType {
	return filevalidation.ValidatorTypeJS
}

func (v *fakeBlockValidator) GetDataSource() meta.Link {
	return meta.Link{}
}

func (v *fakeBlockValidator) GetPath() string {
	return ""
}

func (v *fakeBlockValidator) GetContext() filevalidation.ValidationContext {
	return filevalidation.ValidationContext{}
}

func (v *fakeBlockValidator) Warning() error {
	return nil
}

func (v *fakeBlockValidator) SetAPIClient(api.APIClient) {}

func TestBlockGetSafeValues(t *testing.T) {
	t.Parallel()

	block := newValidBlock(
		withBlockTemplate(newValidTemplate(withTemplateFields(
			StringField{Name: "region", Mode: FieldModeOptional},
			StringField{Name: "token", Mode: FieldModeOptional, Secret: true},
		))),
		withBlockValues(map[string]any{"region": "eu-central-1", "token": "secret"}),
	)

	assert.Equal(t, map[string]any{"region": "eu-central-1"}, block.GetSafeValues())
}

func TestBlockValidateSkipsContextFieldValues(t *testing.T) {
	t.Parallel()

	block := newValidBlock(
		withBlockTemplate(newValidTemplate(withTemplateFields(
			StringField{Name: "region", Mode: FieldModeOptional},
			ContextField{BaseField: BaseField{Name: "ctx"}},
		))),
		withBlockValues(map[string]any{"region": "eu-central-1"}),
	)

	assert.NoError(t, block.Validate())
	assert.Equal(t, map[string]any{"region": "eu-central-1"}, block.Values)
}

func TestBlockGetModuleFieldsComputesContext(t *testing.T) {
	t.Parallel()

	block := newValidBlock(
		withBlockName("database"),
		withBlockScope(ScopeLink{ID: 1, Name: "prod", Deduplicator: "abc"}),
		withBlockTemplate(newValidTemplate(withTemplateFields(
			StringField{Name: "region", Mode: FieldModeOptional},
			ContextField{BaseField: BaseField{Name: "ctx"}},
		))),
		withBlockValues(map[string]any{"region": "eu-central-1"}),
	)

	values := map[string]any{}
	for bf := range block.GetModuleFields() {
		values[bf.Field.GetName()] = bf.Value
	}

	assert.Equal(t, map[string]any{
		"region": "eu-central-1",
		"ctx":    ContextValue{BlockName: "database", Deduplicator: "abc"},
	}, values)
	assert.NotContains(t, block.Values, "ctx")
}

func TestBlockSnapshot(t *testing.T) {
	t.Parallel()

	block := newValidBlock(
		withBlockTemplate(newValidTemplate(withTemplateFields(
			StringField{Name: "region", Mode: FieldModeOptional},
			StringField{Name: "token", Mode: FieldModeOptional, Secret: true},
		))),
		withBlockValues(map[string]any{"region": "eu-central-1", "token": "secret"}),
	)
	block.Scope = ScopeLink{ID: 3, Name: "prod"}
	block.Status = BlockStatusApplied
	block.OwnerManaged = true

	snapshot, err := block.Snapshot()
	assert.NoError(t, err)
	data, err := json.Marshal(snapshot)
	assert.NoError(t, err)
	assert.JSONEq(t, `{
		"name": "network-prod_1",
		"scope": {"id": 3, "name": "prod"},
		"block_template": {"id": 1, "name": "network"},
		"owner_managed": true,
		"values": {"region": "eu-central-1"}
	}`, string(data))
}

func TestBlockGetDefinedSecrets(t *testing.T) {
	t.Parallel()

	block := newValidBlock(
		withBlockTemplate(newValidTemplate(withTemplateFields(
			StringField{Name: "z_secret", Mode: FieldModeOptional, Secret: true},
			StringField{Name: "a_secret", Mode: FieldModeOptional, Secret: true},
			StringField{Name: "unset_secret", Mode: FieldModeOptional, Secret: true},
			StringField{Name: "public", Mode: FieldModeOptional},
		))),
		withBlockValues(map[string]any{
			"z_secret":     "",
			"a_secret":     "defined",
			"unset_secret": nil,
			"public":       "value",
		}),
	)

	assert.Equal(t, []string{"/a_secret", "/z_secret"}, block.GetDefinedSecrets())
}

func TestBlockUpdateValuesPreservesOmittedSecret(t *testing.T) {
	t.Parallel()

	block := newValidBlock(
		withBlockTemplate(newValidTemplate(withTemplateFields(
			StringField{Name: "region", Mode: FieldModeOptional},
			StringField{Name: "token", Mode: FieldModeOptional, Secret: true},
		))),
		withBlockValues(map[string]any{"region": "old", "token": "secret"}),
	)

	changed := block.UpdateValues(map[string]any{"region": "new"})

	assert.True(t, changed)
	assert.Equal(t, map[string]any{"region": "new", "token": "secret"}, block.Values)
}

func TestBlockUpdateValuesAllowsExplicitSecretReplacement(t *testing.T) {
	t.Parallel()

	block := newValidBlock(
		withBlockTemplate(newValidTemplate(withTemplateFields(
			StringField{Name: "token", Mode: FieldModeOptional, Secret: true},
		))),
		withBlockValues(map[string]any{"token": "old"}),
	)

	changed := block.UpdateValues(map[string]any{"token": "new"})

	assert.True(t, changed)
	assert.Equal(t, map[string]any{"token": "new"}, block.Values)
}

func TestBlockUpdateValuesComparesCompositeValues(t *testing.T) {
	t.Parallel()

	block := newValidBlock(
		withBlockTemplate(newValidTemplate(withTemplateFields(
			ObjectField{Name: "config", Mode: FieldModeOptional},
		))),
		withBlockValues(map[string]any{"config": map[string]any{"tags": []any{"a"}}}),
	)

	assert.False(t, block.UpdateValues(map[string]any{"config": map[string]any{"tags": []any{"a"}}}))
	assert.True(t, block.UpdateValues(map[string]any{"config": map[string]any{"tags": []any{"b"}}}))
	assert.Equal(t, map[string]any{"config": map[string]any{"tags": []any{"b"}}}, block.Values)
}

func TestBlockValidateName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		opts        []blockOption
		wantName    string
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
			name: "name is stored as entered within scope",
			opts: []blockOption{
				withBlockName("network"),
				withBlockScope(ScopeLink{ID: 1, Name: "prod"}),
			},
			wantName: "network",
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
				if test.wantName != "" {
					assert.Equal(t, test.wantName, block.Name)
				}
				return
			}
			meta.AssertValidationErrorContains(t, err, test.wantErrText)
		})
	}
}

func TestBlockValidateAfter(t *testing.T) {
	t.Parallel()

	t.Run("runs template validator after initial validation", func(t *testing.T) {
		t.Parallel()

		validator := &fakeBlockValidator{}
		block := newValidBlock(
			withBlockTemplate(newValidTemplate(
				withTemplateFields(
					StringField{Name: "region", Mode: FieldModeRequired},
					NumberField{Name: "count", Mode: FieldModeOptional, Default: new(float64(2))},
				),
				withTemplateValidator(validator),
			)),
			withBlockValues(map[string]any{
				"region": "eu-central-1",
			}),
		)

		err := block.Validate()
		assert.NoError(t, err)
		assert.Nil(t, validator.repr)
		assert.Equal(t, map[string]any{
			"region": "eu-central-1",
			"count":  nil,
		}, block.Values)

		err = block.ValidateAfter(context.Background())
		assert.NoError(t, err)
		if assert.NotNil(t, validator.repr) {
			assert.Equal(t, "network-prod_1", validator.repr.Name)
		}
		assert.Equal(t, map[string]any{
			"region": "eu-central-1",
			"count":  nil,
		}, validator.values)
	})

	t.Run("revalidates validator mutations", func(t *testing.T) {
		t.Parallel()

		block := newValidBlock(
			withBlockTemplate(newValidTemplate(
				withTemplateFields(
					StringField{Name: "region", Mode: FieldModeRequired},
					NumberField{Name: "count", Mode: FieldModeOptional, Min: new(float64(2))},
				),
				withTemplateValidator(&fakeBlockValidator{
					mutate: func(repr *filevalidation.BlockRepr) {
						repr.Values["count"] = 1.0
					},
				}),
			)),
			withBlockValues(map[string]any{
				"region": "eu-central-1",
				"count":  3.0,
			}),
		)

		err := block.Validate()
		assert.NoError(t, err)

		err = block.ValidateAfter(context.Background())
		meta.AssertValidationErrorContains(
			t,
			err,
			"values: invalid schema",
			"$.count: value must be greater than or equal to 2",
		)
	})

	t.Run("validator mutations do not change the source values", func(t *testing.T) {
		t.Parallel()

		source := map[string]any{"region": "eu-central-1", "count": 3.0}
		block := newValidBlock(
			withBlockTemplate(newValidTemplate(
				withTemplateFields(
					StringField{Name: "region", Mode: FieldModeRequired},
					NumberField{Name: "count", Mode: FieldModeOptional},
				),
				withTemplateValidator(&fakeBlockValidator{
					mutate: func(repr *filevalidation.BlockRepr) {
						repr.Values["count"] = 1.0
					},
				}),
			)),
			withBlockValues(source),
		)

		err := block.ValidateAfter(context.Background())

		assert.NoError(t, err)
		assert.Equal(t, 1.0, block.Values["count"])
		assert.Equal(t, 3.0, source["count"])
	})

	t.Run("returns template validator errors", func(t *testing.T) {
		t.Parallel()

		block := newValidBlock(
			withBlockTemplate(newValidTemplate(
				withTemplateFields(StringField{Name: "region", Mode: FieldModeRequired}),
				withTemplateValidator(&fakeBlockValidator{err: errors.New("custom validator rejected block")}),
			)),
		)

		err := block.Validate()
		assert.NoError(t, err)

		err = block.ValidateAfter(context.Background())
		meta.AssertValidationErrorContains(t, err, "custom validator rejected block")
	})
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
			name: "valid values preserve unset fields as nil",
			template: newValidTemplate(withTemplateFields(
				StringField{Name: "region", Mode: FieldModeRequired},
				NumberField{Name: "count", Mode: FieldModeOptional, Default: new(float64(2))},
				BooleanField{Name: "enabled", Mode: FieldModeOptional, Default: new(true)},
			)),
			values: map[string]any{
				"region": "eu-central-1",
				"count":  3,
			},
			wantValues: map[string]any{
				"region":  "eu-central-1",
				"count":   3.0,
				"enabled": nil,
			},
		},
		{
			name: "missing required field",
			template: newValidTemplate(
				withTemplateFields(StringField{Name: "region", Mode: FieldModeRequired}),
			),
			values: map[string]any{},
			wantErr: "Block validation failed. values: invalid schema. " +
				"Schema Errors: $.region: field is required.",
		},
		{
			name: "unknown value is discarded",
			template: newValidTemplate(
				withTemplateFields(StringField{Name: "region", Mode: FieldModeRequired}),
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
				StringField{Name: "region", Mode: FieldModeRequired},
				NumberField{Name: "count", Mode: FieldModeOptional, Min: new(float64(2))},
			)),
			values: map[string]any{
				"region": "",
				"count":  1.0,
			},
			wantErr: "Block validation failed. values: invalid schema. " +
				"Schema Errors: $.region: field is required; $.count: value must be greater than or equal to 2.",
		},
		{
			name: "unexpected value validation error",
			template: newValidTemplate(withTemplateFields(
				fakeBlockField{name: "region", err: errors.New("boom")},
			)),
			values:  map[string]any{"region": "eu-central-1"},
			wantErr: "Block validation failed. unexpected error during region field validation: boom.",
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
			meta.AssertValidationErrorContains(t, err, test.wantErr)
		})
	}

	t.Run("failed validation preserves nested input values", func(t *testing.T) {
		t.Parallel()

		block := newValidBlock(
			withBlockTemplate(newValidTemplate(withTemplateFields(
				objectItemsField(),
				StringField{Name: "region", Mode: FieldModeRequired},
			))),
			withBlockValues(map[string]any{
				"instances": []any{map[string]any{"name": "node-1", "unknown": "preserved"}},
				"region":    "",
			}),
		)

		err := block.Validate()

		assert.Error(t, err)
		assert.Equal(t, map[string]any{
			"instances": []any{map[string]any{"name": "node-1", "unknown": "preserved"}},
			"region":    "",
		}, block.Values)
	})
}

func TestBlockGetBoundRelationFields(t *testing.T) {
	t.Parallel()

	block := newValidBlock(
		withBlockTemplate(newValidTemplate(withTemplateFields(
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
		))),
		withBlockValues(map[string]any{
			"region": "eu-central-1",
			"aws":    int64(7),
			"vpc":    int64(8),
		}),
	)

	var fields []BoundField[RelationField]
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

func newRelationBlock(values map[string]any) Block {
	return newValidBlock(
		withBlockTemplate(newValidTemplate(withTemplateFields(
			StringField{Name: "region", Mode: FieldModeOptional},
			ProviderField{Name: "aws", Mode: FieldModeOptional, ProviderTypeID: 5},
			BlockField{Name: "vpc", Mode: FieldModeOptional, BlockTemplateID: 6, BlockAccessor: "id"},
			BlockField{Name: "subnet", Mode: FieldModeOptional, BlockTemplateID: 6, BlockAccessor: "id"},
		))),
		withBlockValues(values),
	)
}

func TestBlockRelationIDs(t *testing.T) {
	t.Parallel()

	block := newRelationBlock(map[string]any{
		"region": "eu-central-1",
		"aws":    int64(7),
		"vpc":    int64(8),
		"subnet": nil,
	})

	assert.ElementsMatch(t, []int64{8}, block.RelationIDs(FieldTypeBlock).ToSlice())
	assert.ElementsMatch(t, []int64{7}, block.RelationIDs(FieldTypeProvider).ToSlice())
}

func TestBlockValidateRelations(t *testing.T) {
	t.Parallel()

	block := newRelationBlock(map[string]any{
		"aws":    int64(7),
		"vpc":    int64(8),
		"subnet": nil,
	})
	var checked []string

	err := block.ValidateRelations(func(relation BoundField[RelationField]) string {
		checked = append(checked, relation.Field.GetName())
		if relation.ValueOrDefaultInt64() == 8 {
			return "bad block"
		}
		return ""
	})

	assert.Equal(t, []string{"aws", "vpc"}, checked)
	meta.AssertValidationErrorContains(t, err, "Block validation failed.", "values: invalid schema", "$.vpc: bad block")
	assert.NotContains(t, err.Error(), "$.aws")
}

func TestBlockValidateRelationsReturnsNilWhenValid(t *testing.T) {
	t.Parallel()

	block := newRelationBlock(map[string]any{"aws": int64(7)})

	assert.NoError(t, block.ValidateRelations(func(BoundField[RelationField]) string { return "" }))
}
