package block

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"reflect"
	"regexp"
	"slices"

	mapset "github.com/deckarep/golang-set/v2"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
)

var blockNameRegexp = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`)

type BlockStatus string

const (
	BlockStatusNew     BlockStatus = "new"
	BlockStatusApplied BlockStatus = "applied"
	BlockStatusChanged BlockStatus = "changed"
)

type Block struct {
	ID           int64
	Name         string
	Template     BlockTemplate
	Scope        ScopeLink
	Values       map[string]any
	Outputs      map[string]any // module outputs from the last successful apply; written by the system only
	Status       BlockStatus
	OwnerManaged bool
}

func (b Block) GetID() int64             { return b.ID }
func (b Block) GetName() string          { return b.Name }
func (b Block) GetType() meta.EntityType { return meta.EntityTypeBlock }

func (b *Block) Validate() error {
	errs := meta.NewEntityValidationError("Block")
	errs.AddError(b.validateName())
	errs.AddError(b.validateValuesViaFields())
	return errs.Err()
}

func (b *Block) ValidateAfter(ctx context.Context) error {
	errs := meta.NewEntityValidationError("Block")
	if err := b.Template.ValidateValues(ctx, b); err != nil {
		errs.AddError(err)
	}
	if err := b.validateValuesViaFields(); err != nil {
		errs.AddError(err)
	}
	return errs.Err()
}

func (b *Block) validateName() error {
	if err := meta.ValidateFieldLength("name", b.Name, 1, 100); err != nil {
		return err
	}
	if !blockNameRegexp.MatchString(b.Name) {
		return meta.NewFieldError(
			"name",
			"must start with a letter or underscore; then letters, digits, underscores or hyphens",
		)
	}
	return nil
}

// TODO: add a note in error when it occurs: before functional validation or after

func (b *Block) validateValuesViaFields() error {
	schemaErrors := []meta.SchemaError{}
	validatedValues := make(map[string]any, len(b.Template.FormFields))
	for bf := range b.GetBoundFields() {
		err := bf.Validate()
		validatedValues[bf.Field.GetName()] = bf.Value
		if err == nil {
			continue
		}
		if schemaError, ok := errors.AsType[meta.SchemaError](err); ok {
			schemaErrors = append(schemaErrors, schemaError)
			continue
		}
		if multiSchemaErr, ok := errors.AsType[multiSchemaError](err); ok {
			schemaErrors = append(schemaErrors, multiSchemaErr.errors...)
			continue
		}
		return fmt.Errorf("unexpected error during %s field validation: %w", bf.Field.GetName(), err)
	}
	if len(schemaErrors) > 0 {
		return meta.NewFieldSchemaError("values", schemaErrors)
	}
	b.Values = validatedValues
	return nil
}

func (b Block) GetBoundFields() iter.Seq[BoundField[Field]] {
	return func(yield func(BoundField[Field]) bool) {
		for _, field := range b.Template.FormFields {
			if field.GetType() == FieldTypeContext {
				continue
			}
			value := b.Values[field.GetName()]
			bf := BoundField[Field]{
				Field: field,
				Value: value,
			}
			if !yield(bf) {
				return
			}
		}
	}
}

// GetModuleFields yields the fields supplied to the IaC module. Unlike GetBoundFields, it includes context fields,
// whose values are computed here and are never stored in block values.
func (b Block) GetModuleFields() iter.Seq[BoundField[Field]] {
	return func(yield func(BoundField[Field]) bool) {
		for _, field := range b.Template.FormFields {
			value := b.Values[field.GetName()]
			if field.GetType() == FieldTypeContext {
				value = ContextValue{BlockName: b.Name, Deduplicator: b.Scope.Deduplicator}
			}
			if !yield(BoundField[Field]{Field: field, Value: value}) {
				return
			}
		}
	}
}

func (b Block) GetBoundRelationFields() iter.Seq[BoundField[RelationField]] {
	return func(yield func(BoundField[RelationField]) bool) {
		for bf := range b.GetBoundFields() {
			if brf, ok := bf.Field.(RelationField); ok {
				if !yield(BoundField[RelationField]{
					Field: brf,
					Value: bf.Value,
				}) {
					return
				}
			}
		}
	}
}

// RelationIDs returns the IDs set in the block's relation fields of the given type.
func (b Block) RelationIDs(fieldType FieldType) mapset.Set[int64] {
	ids := mapset.NewSet[int64]()
	for relation := range b.GetBoundRelationFields() {
		if relation.Value != nil && relation.Field.GetType() == fieldType {
			ids.Add(relation.ValueOrDefaultInt64())
		}
	}
	return ids
}

// ValidateRelations runs check for every relation field that has a value. check returns an error message for an
// invalid relation or an empty string for a valid one. Each message is reported at the path of its field.
func (b Block) ValidateRelations(check func(relation BoundField[RelationField]) string) error {
	schemaErrors := []meta.SchemaError{}
	for relation := range b.GetBoundRelationFields() {
		if relation.Value == nil {
			continue
		}
		if message := check(relation); message != "" {
			schemaErrors = append(schemaErrors, meta.NewSchemaError(message, meta.KeySegment(relation.Field.GetName())))
		}
	}
	if len(schemaErrors) == 0 {
		return nil
	}
	errs := meta.NewEntityValidationError("Block")
	errs.AddError(meta.NewFieldSchemaError("values", schemaErrors))
	return errs.Err()
}

// returns block values with template-marked secrets omitted.
func (b Block) GetSafeValues() map[string]any {
	result := make(map[string]any, len(b.Values))
	for bf := range b.GetBoundFields() {
		if !isSecretField(bf.Field) {
			result[bf.Field.GetName()] = bf.Value
		}
	}
	return result
}

// Snapshot returns the audit representation of the block without template-marked secrets.
func (b Block) Snapshot() (any, error) {
	return struct {
		Name         string         `json:"name"`
		Scope        meta.Link      `json:"scope"`
		Template     meta.Link      `json:"block_template"`
		Values       map[string]any `json:"values"`
		OwnerManaged bool           `json:"owner_managed"`
	}{
		Name:         b.Name,
		Scope:        b.Scope.AsLink(),
		Template:     b.Template.AsLink(),
		Values:       b.GetSafeValues(),
		OwnerManaged: b.OwnerManaged,
	}, nil
}

// SecretValues maps JSON Pointers of non-null template-marked secrets to their values.
func (b Block) SecretValues() (map[string]any, error) {
	result := map[string]any{}
	for bf := range b.GetBoundFields() {
		if isSecretField(bf.Field) && bf.Value != nil {
			result["/values/"+bf.Field.GetName()] = bf.Value
		}
	}
	return result, nil
}

// GetDefinedSecrets returns JSON Pointers to non-null template-marked secrets.
func (b Block) GetDefinedSecrets() []string {
	result := []string{}
	for bf := range b.GetBoundFields() {
		if isSecretField(bf.Field) && bf.Value != nil {
			result = append(result, "/"+bf.Field.GetName())
		}
	}
	slices.Sort(result)
	return result
}

// replaces block values while preserving omitted template-marked secrets.
func (b *Block) UpdateValues(newValues map[string]any) bool {
	changes := false
	result := make(map[string]any, len(b.Values))
	for bf := range b.GetBoundFields() {
		fieldName := bf.Field.GetName()
		newValue, newPresent := newValues[fieldName]
		if isSecretField(bf.Field) && !newPresent {
			result[fieldName] = bf.Value
			continue
		}
		if !reflect.DeepEqual(newValue, bf.Value) {
			changes = true
		}
		result[fieldName] = newValue
	}
	b.Values = result
	return changes
}

func isSecretField(field Field) bool {
	stringField, ok := field.(StringField)
	return ok && stringField.Secret
}
