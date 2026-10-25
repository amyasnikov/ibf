package block

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"path/filepath"
	"regexp"

	"github.com/amyasnikov/infrabuf/internal/domain/datasource"
	"github.com/amyasnikov/infrabuf/internal/domain/filevalidation"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/ports/api"
)

var templateNameRegexp = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

type IaCModule struct {
	Path   string
	Source datasource.GenericDataSource
}

type BlockTemplate struct {
	ID         int64
	Name       string
	FormFields []Field
	Module     IaCModule
	Validator  Validator
}

func (b BlockTemplate) GetID() int64             { return b.ID }
func (b BlockTemplate) GetName() string          { return b.Name }
func (b BlockTemplate) GetType() meta.EntityType { return meta.EntityTypeBlockTemplate }

func (b BlockTemplate) AsLink() meta.Link {
	if b.ID == 0 {
		return meta.EmptyLink
	}
	return meta.Link{ID: b.ID, Name: b.Name}
}

type validatorSnapshot struct {
	Type        filevalidation.ValidatorType `json:"type"`
	DataSource  meta.Link                    `json:"data_source"`
	Path        string                       `json:"path"`
	UserContext map[string]any               `json:"user_context"`
}

// Snapshot returns the audit representation of the template without runtime validator state.
func (b BlockTemplate) Snapshot() (any, error) {
	type iacSnapshot struct {
		DataSource meta.Link `json:"data_source"`
		Path       string    `json:"path"`
	}
	return struct {
		Name       string             `json:"name"`
		FormFields []Field            `json:"form_fields"`
		IaC        iacSnapshot        `json:"iac"`
		Validator  *validatorSnapshot `json:"validator"`
	}{
		Name:       b.Name,
		FormFields: b.FormFields,
		IaC:        iacSnapshot{DataSource: b.Module.Source.AsLink(), Path: b.Module.Path},
		Validator:  b.validatorSnapshot(),
	}, nil
}

func (b BlockTemplate) validatorSnapshot() *validatorSnapshot {
	if b.Validator == nil {
		return nil
	}
	return &validatorSnapshot{
		Type:        b.Validator.GetType(),
		DataSource:  b.Validator.GetDataSource(),
		Path:        b.Validator.GetPath(),
		UserContext: b.Validator.GetContext().UserContext,
	}
}

func (b *BlockTemplate) validateName() error {
	if err := meta.ValidateFieldLength("name", b.Name, 1, 100); err != nil {
		return err
	}
	if !templateNameRegexp.MatchString(b.Name) {
		return meta.NewFieldError(
			"name",
			"name must start with a letter or underscore; then letters, digits or underscores",
		)
	}
	return nil
}

func (b *BlockTemplate) validateFields() error {
	if b.FormFields == nil {
		return meta.NewFieldError("form_fields", "must not be null")
	}
	schemaErrors := []meta.SchemaError{}
	for _, field := range b.FormFields {
		if err := field.Validate(); err != nil {
			if se, ok := errors.AsType[meta.SchemaError](err); ok {
				schemaErrors = append(schemaErrors, se)
				continue
			}
			if mse, ok := errors.AsType[multiSchemaError](err); ok {
				schemaErrors = append(schemaErrors, mse.errors...)
				continue
			}
			return meta.NewFieldError(
				field.GetName(),
				fmt.Sprintf("unexpected error during fields validation: %v", err),
			)
		}
	}
	if len(schemaErrors) > 0 {
		return meta.NewFieldSchemaError("form_fields", schemaErrors)
	}
	seen := make(map[string]struct{}, len(b.FormFields))
	for _, f := range b.FormFields {
		name := f.GetName()
		if _, ok := seen[name]; ok {
			return meta.NewFieldError(name, "duplicate field name")
		}
		seen[name] = struct{}{}
	}
	return nil
}

func (b *BlockTemplate) validateContextFields() error {
	seen := false
	for _, field := range b.FormFields {
		if field.GetType() != FieldTypeContext {
			continue
		}
		if seen {
			return meta.NewFieldError(field.GetName(), "only one context field is allowed per block template")
		}
		seen = true
	}
	return nil
}

func (b *BlockTemplate) validateValidator() error {
	if b.Validator == nil {
		return nil
	}
	if err := b.Validator.ValidateCode(); err != nil {
		return meta.NewFieldError("validator", fmt.Sprintf("custom validation failed: %v", err))
	}
	return nil
}

func (b *BlockTemplate) validateModulePath() error {
	if err := meta.ValidateFieldLength("iac.path", b.Module.Path, 1, 255); err != nil {
		return err
	}
	path := filepath.Clean(b.Module.Path)
	if !filepath.IsLocal(path) {
		return meta.NewFieldError("iac.path", "path must be relative and stay within the data source")
	}
	return nil
}

func (b *BlockTemplate) Validate() error {
	errs := meta.NewEntityValidationError("BlockTemplate")
	errs.AddError(b.validateName())
	errs.AddError(b.validateFields())
	errs.AddError(b.validateContextFields())
	errs.AddError(b.validateModulePath())
	errs.AddError(b.validateValidator())
	return errs.Err()
}

func (b BlockTemplate) ValidateValues(ctx context.Context, blk *Block) error {
	if b.Validator == nil {
		return nil
	}
	repr := newBlockRepr(*blk)
	if err := b.Validator.ValidateValues(ctx, &repr); err != nil {
		return err
	}
	blk.Name = repr.Name
	blk.Values = repr.Values
	return nil
}

func (b BlockTemplate) GetRelationFields() iter.Seq[RelationField] {
	return func(yield func(RelationField) bool) {
		for _, f := range b.FormFields {
			if f.GetType() == FieldTypeProvider || f.GetType() == FieldTypeBlock {
				if !yield(f.(RelationField)) {
					return
				}
			}
		}
	}
}

func (b BlockTemplate) DataSourceRefs() []int64 {
	refs := []int64{b.Module.Source.ID}
	if b.Validator != nil {
		refs = append(refs, b.Validator.GetDataSource().ID)
	}
	return refs
}

func (b *BlockTemplate) SetValidationAPIClient(client api.APIClient) {
	if b.Validator == nil {
		return
	}
	b.Validator.SetAPIClient(client)
}
