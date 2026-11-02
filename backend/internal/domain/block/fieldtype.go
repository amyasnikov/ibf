package block

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"

	mapset "github.com/deckarep/golang-set/v2"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
)

// ASCII identifier: first character [A-Za-z_], then [A-Za-z0-9_]*.
var fieldNameRegexp = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// enum for field types

type FieldType string

const (
	FieldTypeString   FieldType = "string"
	FieldTypeNumber   FieldType = "number"
	FieldTypeBoolean  FieldType = "boolean"
	FieldTypeObject   FieldType = "object"
	FieldTypeArray    FieldType = "array"
	FieldTypeProvider FieldType = "provider"
	FieldTypeBlock    FieldType = "block"
	FieldTypeContext  FieldType = "context"
)

func (t FieldType) IsValid() bool {
	switch t {
	case FieldTypeString,
		FieldTypeNumber,
		FieldTypeBoolean,
		FieldTypeObject,
		FieldTypeArray,
		FieldTypeProvider,
		FieldTypeBlock,
		FieldTypeContext:
		return true
	default:
		return false
	}
}

func (t FieldType) IsValidObjSubtype() bool {
	switch t {
	case FieldTypeString, FieldTypeNumber, FieldTypeBoolean:
		return true
	default:
		return false
	}
}

func (t FieldType) IsValidArraySubtype() bool {
	switch t {
	case FieldTypeString, FieldTypeNumber, FieldTypeBoolean, FieldTypeObject:
		return true
	default:
		return false
	}
}

func (t FieldType) String() string { return string(t) }

func ParseFieldType(s string) (FieldType, error) {
	t := FieldType(s)
	if !t.IsValid() {
		return "", errors.New("invalid field type")
	}
	return t, nil
}

// enum for field modes

type FieldMode string

const (
	FieldModeRequired FieldMode = "required"
	FieldModeOptional FieldMode = "optional"
	FieldModeInternal FieldMode = "internal"
)

func (m FieldMode) IsValid() bool {
	switch m {
	case FieldModeRequired, FieldModeOptional, FieldModeInternal:
		return true
	default:
		return false
	}
}

func (m FieldMode) String() string { return string(m) }

func ParseFieldMode(s string) (FieldMode, error) {
	m := FieldMode(s)
	if !m.IsValid() {
		return "", errors.New("invalid field mode")
	}
	return m, nil
}

// Fields

type Field interface {
	GetName() string
	GetType() FieldType
	GetMode() FieldMode
	GetDefault() any
	Validate() error
	ValidateValue(value any) (any, error)
	validateValueAt(value any, path []meta.PathSegment) (any, error)
	// withNameAndMode returns a copy of the field with the given name and mode.
	withNameAndMode(name string, mode FieldMode) Field
}

type RelationField interface {
	Field
	GetRelationID() int64
}

type BoundField[F Field] struct {
	Field F
	Value any
}

func (f *BoundField[F]) Validate() error {
	val, err := f.Field.ValidateValue(f.Value)
	if err != nil {
		return err
	}
	f.Value = val
	return nil
}

func (f BoundField[F]) HasValue() bool {
	return f.Value != nil || f.Field.GetDefault() != nil
}

func (f BoundField[F]) ValueOrDefault() any {
	if f.Value != nil {
		return f.Value
	}
	return f.Field.GetDefault()
}

func (f BoundField[F]) ValueOrDefaultInt64() int64 {
	switch v := f.ValueOrDefault().(type) {
	case int64:
		return v
	case float64:
		return int64(v)
	case json.Number:
		intVal, err := v.Int64()
		if err != nil {
			return 0
		}
		return intVal
	default:
		return 0
	}
}

type BaseField struct {
	Name        string    `json:"name,omitempty"`
	Mode        FieldMode `json:"mode,omitempty"`
	VerboseName string    `json:"verbose_name,omitempty"`
	Description string    `json:"description,omitempty"`
}

func (f BaseField) GetName() string {
	return f.Name
}

func (f BaseField) GetMode() FieldMode {
	return f.Mode
}

func (f BaseField) IsRequired() bool {
	return f.Mode == FieldModeRequired
}

func (f BaseField) IsInternal() bool {
	return f.Mode == FieldModeInternal
}

func (f BaseField) nameAsValuePath() meta.PathSegment {
	return meta.KeySegment(f.Name)
}

func (f BaseField) nameAsFieldPath() meta.PathSegment {
	return meta.PropertySegment("name", f.Name)
}

func (f BaseField) withNameAndMode(name string, mode FieldMode) BaseField {
	f.Name = name
	f.Mode = mode
	return f
}

func (f BaseField) validateNameAndMode() error {
	if err := f.validateName(); err != nil {
		return err
	}
	if !f.Mode.IsValid() {
		return f.schemaFieldError("mode must be one of: required, optional, internal")
	}
	return nil
}

func (f BaseField) validateName() error {
	if f.Name == "" {
		return meta.NewSchemaError("name is required for a field")
	}
	if !fieldNameRegexp.MatchString(f.Name) {
		return meta.NewSchemaError(
			"name must start with an ASCII letter or underscore and contain only ASCII letters, digits, and underscores",
			f.nameAsFieldPath(),
		)
	}
	return nil
}

func (f BaseField) schemaValueErrorAt(message string, path []meta.PathSegment) meta.SchemaError {
	return meta.NewSchemaError(message, path...)
}

func (f BaseField) schemaFieldError(message string) meta.SchemaError {
	return meta.NewSchemaError(message, f.nameAsFieldPath())
}

func (f BaseField) schemaPathPrefix(schemaField string) []meta.PathSegment {
	return []meta.PathSegment{
		f.nameAsFieldPath(),
		meta.KeySegment(schemaField),
	}
}

// String field

type StringField struct {
	BaseField
	Default *string  `json:"default,omitempty"`
	Regex   string   `json:"regex,omitempty"`
	Choices []string `json:"choices,omitempty"`
	Secret  bool     `json:"secret,omitempty"`
}

func (f StringField) withNameAndMode(name string, mode FieldMode) Field {
	f.BaseField = f.BaseField.withNameAndMode(name, mode)
	return f
}

func (f StringField) GetType() FieldType {
	return FieldTypeString
}

func (f StringField) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		BaseField
		Default *string   `json:"default,omitempty"`
		Regex   string    `json:"regex,omitempty"`
		Choices []string  `json:"choices,omitempty"`
		Secret  bool      `json:"secret,omitempty"`
		Type    FieldType `json:"type"`
	}{
		BaseField: f.BaseField,
		Default:   f.Default,
		Regex:     f.Regex,
		Choices:   f.Choices,
		Secret:    f.Secret,
		Type:      f.GetType(),
	})
}

func (f StringField) Validate() error {
	if err := f.validateNameAndMode(); err != nil {
		return err
	}
	if err := f.validateInternal(); err != nil {
		return err
	}
	if err := f.validateChoices(); err != nil {
		return err
	}
	return f.validateRegex()
}

func (f StringField) validateInternal() error {
	if !f.IsInternal() {
		return nil
	}
	if len(f.Choices) > 0 {
		return f.schemaFieldError("internal field must not set choices")
	}
	if f.Regex != "" {
		return f.schemaFieldError("internal field must not set regex")
	}
	return nil
}

func (f StringField) validateChoices() error {
	if len(f.Choices) == 0 {
		return nil
	}
	if f.Regex != "" {
		return f.schemaFieldError("regex and choices cannot be set simultaneously")
	}

	choices, err := f.validatedChoiceSet()
	if err != nil {
		return err
	}
	if f.Default == nil {
		return nil
	}
	if _, ok := choices[*f.Default]; ok {
		return nil
	}
	return f.schemaFieldError("default must be one of choices")
}

func (f StringField) validatedChoiceSet() (map[string]struct{}, error) {
	choices := make(map[string]struct{}, len(f.Choices))
	for _, choice := range f.Choices {
		if choice == "" {
			return nil, f.schemaFieldError("choices must not contain empty strings")
		}
		if _, ok := choices[choice]; ok {
			return nil, f.schemaFieldError("choices must be unique")
		}
		choices[choice] = struct{}{}
	}
	return choices, nil
}

func (f StringField) validateRegex() error {
	if f.Regex == "" {
		return nil
	}
	if _, err := regexp.Compile(f.Regex); err != nil {
		return f.schemaFieldError(fmt.Sprintf("regex must be a valid regular expression: %v", err))
	}
	return nil
}

func (f StringField) ValidateValue(value any) (any, error) {
	return f.validateValueAt(value, []meta.PathSegment{f.nameAsValuePath()})
}

func (f StringField) validateValueAt(value any, path []meta.PathSegment) (any, error) {
	switch v := value.(type) {
	case nil:
		if f.IsRequired() {
			return nil, f.schemaValueErrorAt("field is required", path)
		}
		return nil, nil
	case string:
		if f.IsRequired() && v == "" {
			return nil, f.schemaValueErrorAt("field is required", path)
		}
		if len(f.Choices) > 0 && !slices.Contains(f.Choices, v) {
			return nil, f.schemaValueErrorAt("value must be one of choices: "+strings.Join(f.Choices, ", "), path)
		}
		if f.Regex != "" && !regexp.MustCompile(f.Regex).MatchString(v) {
			return nil, f.schemaValueErrorAt(fmt.Sprintf("value does not match the regex: %s", f.Regex), path)
		}
		return value, nil
	default:
		return nil, f.schemaValueErrorAt("value must be a string", path)
	}
}

func (f StringField) GetDefault() any {
	if f.Default == nil {
		return nil
	}
	return *f.Default
}

// Number field

type NumberField struct {
	BaseField
	Default *float64 `json:"default,omitempty"`
	Min     *float64 `json:"min,omitempty"`
	Max     *float64 `json:"max,omitempty"`
	Float   bool     `json:"float,omitempty"`
}

func (f NumberField) withNameAndMode(name string, mode FieldMode) Field {
	f.BaseField = f.BaseField.withNameAndMode(name, mode)
	return f
}

func (f NumberField) GetType() FieldType {
	return FieldTypeNumber
}

func (f NumberField) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		BaseField
		Default *float64  `json:"default,omitempty"`
		Min     *float64  `json:"min,omitempty"`
		Max     *float64  `json:"max,omitempty"`
		Float   bool      `json:"float,omitempty"`
		Type    FieldType `json:"type"`
	}{
		BaseField: f.BaseField,
		Default:   f.Default,
		Min:       f.Min,
		Max:       f.Max,
		Float:     f.Float,
		Type:      f.GetType(),
	})
}

func (f NumberField) Validate() error {
	if err := f.validateNameAndMode(); err != nil {
		return err
	}
	if err := f.validateInternal(); err != nil {
		return err
	}
	if err := f.validateIntegerSettings(); err != nil {
		return err
	}
	if f.Min != nil && f.Max != nil && *f.Min > *f.Max {
		return f.schemaFieldError("min must be less than or equal to max")
	}
	if f.Min != nil && f.Default != nil && *f.Default < *f.Min {
		return f.schemaFieldError("default must be greater than or equal to min")
	}
	if f.Max != nil && f.Default != nil && *f.Default > *f.Max {
		return f.schemaFieldError("default must be less than or equal to max")
	}
	return nil
}

func (f NumberField) validateInternal() error {
	if !f.IsInternal() {
		return nil
	}
	if f.Min != nil {
		return f.schemaFieldError("internal field must not set min")
	}
	if f.Max != nil {
		return f.schemaFieldError("internal field must not set max")
	}
	return nil
}

func (f NumberField) validateIntegerSettings() error {
	if f.Float {
		return nil
	}
	settings := []struct {
		name  string
		value *float64
	}{{"default", f.Default}, {"min", f.Min}, {"max", f.Max}}
	for _, setting := range settings {
		if setting.value != nil && !isInteger(*setting.value) {
			return f.schemaFieldError(setting.name + " must be an integer unless float is enabled")
		}
	}
	return nil
}

func isInteger(n float64) bool {
	return n == math.Trunc(n) && !math.IsInf(n, 0)
}

func (f NumberField) ValidateValue(value any) (any, error) {
	return f.validateValueAt(value, []meta.PathSegment{f.nameAsValuePath()})
}

func (f NumberField) validateValueAt(value any, path []meta.PathSegment) (any, error) {
	var n float64
	switch v := value.(type) {
	case nil:
		if f.IsRequired() {
			return nil, f.schemaValueErrorAt("field is required", path)
		}
		return nil, nil
	case float64:
		n = v
	case int:
		n = float64(v)
	case int64:
		n = float64(v)
	case json.Number:
		var err error
		n, err = v.Float64()
		if err != nil {
			return nil, f.schemaValueErrorAt("value must be a number", path)
		}
	default:
		return nil, f.schemaValueErrorAt("value must be a number", path)
	}
	if !f.Float && !isInteger(n) {
		return nil, f.schemaValueErrorAt("value must be an integer", path)
	}
	if f.Min != nil && n < *f.Min {
		return nil, f.schemaValueErrorAt(fmt.Sprintf("value must be greater than or equal to %g", *f.Min), path)
	}
	if f.Max != nil && n > *f.Max {
		return nil, f.schemaValueErrorAt(fmt.Sprintf("value must be less than or equal to %g", *f.Max), path)
	}
	return n, nil
}

func (f NumberField) GetDefault() any {
	if f.Default == nil {
		return nil
	}
	return *f.Default
}

// Boolean field

type BooleanField struct {
	BaseField
	Default *bool `json:"default,omitempty"`
}

func (f BooleanField) withNameAndMode(name string, mode FieldMode) Field {
	f.BaseField = f.BaseField.withNameAndMode(name, mode)
	return f
}

func (f BooleanField) GetType() FieldType {
	return FieldTypeBoolean
}

func (f BooleanField) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		BaseField
		Default *bool     `json:"default,omitempty"`
		Type    FieldType `json:"type"`
	}{
		BaseField: f.BaseField,
		Default:   f.Default,
		Type:      f.GetType(),
	})
}

func (f BooleanField) Validate() error {
	return f.validateNameAndMode()
}

func (f BooleanField) ValidateValue(value any) (any, error) {
	return f.validateValueAt(value, []meta.PathSegment{f.nameAsValuePath()})
}

func (f BooleanField) validateValueAt(value any, path []meta.PathSegment) (any, error) {
	switch value.(type) {
	case nil:
		if f.IsRequired() {
			return nil, f.schemaValueErrorAt("field is required", path)
		}
		return nil, nil
	case bool:
		return value, nil
	default:
		return nil, f.schemaValueErrorAt("value must be a boolean", path)
	}
}

func (f BooleanField) GetDefault() any {
	if f.Default == nil {
		return nil
	}
	return *f.Default
}

// Provider field

type ProviderField struct {
	BaseField
	ProviderTypeID int64  `json:"provider_type"`
	ProviderAlias  string `json:"provider_alias"`
}

func (f ProviderField) withNameAndMode(name string, mode FieldMode) Field {
	f.BaseField = f.BaseField.withNameAndMode(name, mode)
	return f
}

func (f ProviderField) GetType() FieldType {
	return FieldTypeProvider
}

func (f ProviderField) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		BaseField
		ProviderTypeID int64     `json:"provider_type"`
		ProviderAlias  string    `json:"provider_alias"`
		Type           FieldType `json:"type"`
	}{
		BaseField:      f.BaseField,
		ProviderTypeID: f.ProviderTypeID,
		ProviderAlias:  f.ProviderAlias,
		Type:           f.GetType(),
	})
}

func (f ProviderField) validateProviderAlias() error {
	if f.ProviderAlias == "" {
		return nil
	}
	if !fieldNameRegexp.MatchString(f.ProviderAlias) {
		return f.schemaFieldError(
			"provider_alias must start with an ASCII letter or underscore and contain only ASCII letters, digits, and underscores",
		)
	}
	return nil
}

func (f ProviderField) Validate() error {
	if err := f.validateNameAndMode(); err != nil {
		return err
	}
	if f.ProviderTypeID <= 0 {
		return f.schemaFieldError("provider_type must be a positive integer")
	}
	return f.validateProviderAlias()
}

func (f ProviderField) ValidateValue(value any) (any, error) {
	return f.validateValueAt(value, []meta.PathSegment{f.nameAsValuePath()})
}

func (f ProviderField) validateValueAt(value any, path []meta.PathSegment) (any, error) {
	return validateForeignKey(f.BaseField, value, path)
}

func (f ProviderField) GetRelationID() int64 {
	return f.ProviderTypeID
}

func (f ProviderField) GetDefault() any {
	return nil
}

// Block field

type BlockField struct {
	BaseField
	BlockTemplateID int64  `json:"block_template"`
	BlockAccessor   string `json:"block_accessor"`
}

func (f BlockField) withNameAndMode(name string, mode FieldMode) Field {
	f.BaseField = f.BaseField.withNameAndMode(name, mode)
	return f
}

func (f BlockField) GetType() FieldType {
	return FieldTypeBlock
}

func (f BlockField) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		BaseField
		BlockTemplateID int64     `json:"block_template"`
		BlockAccessor   string    `json:"block_accessor,omitempty"`
		Type            FieldType `json:"type"`
	}{
		BaseField:       f.BaseField,
		BlockTemplateID: f.BlockTemplateID,
		BlockAccessor:   f.BlockAccessor,
		Type:            f.GetType(),
	})
}

func (f BlockField) validateBlockAccessor() error {
	if f.BlockAccessor == "" {
		return f.schemaFieldError("block_accessor is required")
	}
	for part := range strings.SplitSeq(f.BlockAccessor, ".") {
		if part == "" {
			return f.schemaFieldError(
				"block_accessor must not have empty segments (no leading, trailing, or consecutive dots)",
			)
		}
		if !fieldNameRegexp.MatchString(part) {
			return f.schemaFieldError(
				"each block_accessor segment must start with an ASCII letter or underscore and contain only ASCII letters, digits, and underscores",
			)
		}
	}
	return nil
}

func (f BlockField) Validate() error {
	if err := f.validateNameAndMode(); err != nil {
		return err
	}
	if f.BlockTemplateID <= 0 {
		return f.schemaFieldError("block_template must be a positive integer")
	}
	return f.validateBlockAccessor()
}

func (f BlockField) GetRelationID() int64 {
	return f.BlockTemplateID
}

func (f BlockField) ValidateValue(value any) (any, error) {
	return f.validateValueAt(value, []meta.PathSegment{f.nameAsValuePath()})
}

func (f BlockField) validateValueAt(value any, path []meta.PathSegment) (any, error) {
	return validateForeignKey(f.BaseField, value, path)
}

func validateForeignKey(field BaseField, value any, path []meta.PathSegment) (any, error) {
	switch v := value.(type) {
	case nil:
		if field.IsRequired() {
			return nil, field.schemaValueErrorAt("field is required", path)
		}
		return nil, nil
	case int64:
		if v <= 0 {
			return nil, field.schemaValueErrorAt("value must be a positive integer", path)
		}
		return value, nil
	case json.Number:
		id, err := v.Int64()
		if err != nil || id <= 0 {
			return nil, field.schemaValueErrorAt("value must be a positive integer", path)
		}
		return id, nil
	default:
		return nil, field.schemaValueErrorAt("value must be a positive integer", path)
	}
}

func (f BlockField) GetDefault() any {
	return nil
}

// Context field

// ContextField carries no user value. Its value is computed from the block and its scope when the module is rendered.
type ContextField struct {
	BaseField
}

// ContextValue is the value supplied to the IaC module for a context field.
type ContextValue struct {
	BlockName    string `json:"block_name"`
	Deduplicator string `json:"deduplicator"`
}

func (f ContextField) withNameAndMode(name string, mode FieldMode) Field {
	f.BaseField = f.BaseField.withNameAndMode(name, mode)
	return f
}

func (f ContextField) GetType() FieldType {
	return FieldTypeContext
}

func (f ContextField) GetMode() FieldMode {
	return FieldModeInternal
}

func (f ContextField) GetDefault() any {
	return nil
}

func (f ContextField) MarshalJSON() ([]byte, error) {
	base := f.BaseField
	base.Mode = FieldModeInternal
	return json.Marshal(struct {
		BaseField
		Type FieldType `json:"type"`
	}{
		BaseField: base,
		Type:      f.GetType(),
	})
}

func (f ContextField) Validate() error {
	if err := f.validateName(); err != nil {
		return err
	}
	if f.Mode != "" && f.Mode != FieldModeInternal {
		return f.schemaFieldError("context field mode must be internal")
	}
	if f.VerboseName != "" {
		return f.schemaFieldError("context field must not set verbose_name")
	}
	if f.Description != "" {
		return f.schemaFieldError("context field must not set description")
	}
	return nil
}

func (f ContextField) ValidateValue(value any) (any, error) {
	return f.validateValueAt(value, []meta.PathSegment{f.nameAsValuePath()})
}

func (f ContextField) validateValueAt(value any, path []meta.PathSegment) (any, error) {
	if value != nil {
		return nil, f.schemaValueErrorAt("context field does not accept a value", path)
	}
	return nil, nil
}

// Object field

type ObjectField struct {
	BaseField
	Schema []Field `json:"schema"`
}

func (f ObjectField) withNameAndMode(name string, mode FieldMode) Field {
	f.BaseField = f.BaseField.withNameAndMode(name, mode)
	return f
}

func (f ObjectField) GetType() FieldType {
	return FieldTypeObject
}

func (f ObjectField) GetDefault() any {
	return nil
}

func (f ObjectField) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		BaseField
		Schema []Field   `json:"schema"`
		Type   FieldType `json:"type"`
	}{
		BaseField: f.BaseField,
		Schema:    f.Schema,
		Type:      f.GetType(),
	})
}

func (f ObjectField) Validate() error {
	if err := f.validateNameAndMode(); err != nil {
		return err
	}
	if len(f.Schema) == 0 {
		return f.schemaFieldError("schema must not be empty")
	}
	return validateSchema(f.Schema, f.schemaPathPrefix("schema"), "Object Field")
}

func (f ObjectField) ValidateValue(value any) (any, error) {
	return f.validateValueAt(value, []meta.PathSegment{f.nameAsValuePath()})
}

func (f ObjectField) validateValueAt(value any, path []meta.PathSegment) (any, error) {
	if value == nil {
		if f.IsRequired() {
			return nil, f.schemaValueErrorAt("field is required", path)
		}
		return nil, nil
	}
	val, ok := value.(map[string]any)
	if !ok {
		return value, f.schemaValueErrorAt("the value must be an object", path)
	}
	errs := []meta.SchemaError{}
	if f.IsRequired() && len(val) == 0 {
		errs = append(errs, f.schemaValueErrorAt("the object must not be empty", path))
	}
	validatedValues := make(map[string]any, len(f.Schema))
	for _, field := range f.Schema {
		path = append(path, meta.KeySegment(field.GetName()))
		fieldValue, err := field.validateValueAt(val[field.GetName()], path)
		path = path[:len(path)-1]
		if err != nil {
			if schemaErrs, ok := asSchemaErrors(err); ok {
				errs = append(errs, schemaErrs...)
				continue
			}
			return nil, err
		}
		validatedValues[field.GetName()] = fieldValue
	}
	if len(errs) > 0 {
		return nil, multiSchemaError{errors: errs}
	}
	return validatedValues, nil
}

// Array Field

// ArrayField holds a list of values described by ItemSchema. The item schema has
// no name or mode of its own: items take the array's name and are always required.
type ArrayField struct {
	BaseField
	ItemSchema Field `json:"item_schema"`
}

func (f ArrayField) withNameAndMode(name string, mode FieldMode) Field {
	f.BaseField = f.BaseField.withNameAndMode(name, mode)
	return f
}

func (f ArrayField) GetType() FieldType {
	return FieldTypeArray
}

func (f ArrayField) GetDefault() any {
	return nil
}

func (f ArrayField) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		BaseField
		ItemSchema Field     `json:"item_schema"`
		Type       FieldType `json:"type"`
	}{
		BaseField:  f.BaseField,
		ItemSchema: f.ItemSchema,
		Type:       f.GetType(),
	})
}

func (f ArrayField) Validate() error {
	if err := f.validateNameAndMode(); err != nil {
		return err
	}
	if f.ItemSchema == nil {
		return f.schemaFieldError("item_schema is required")
	}
	if err := f.validateItemSchema(); err != nil {
		return err
	}
	return f.rerootItemSchemaErrors(validateSubField(f.itemField(), "Array Field"))
}

func (f ArrayField) validateItemSchema() error {
	path := f.schemaPathPrefix("item_schema")
	if !f.ItemSchema.GetType().IsValidArraySubtype() {
		msg := fmt.Sprintf("field of type %s cannot be a part of Array Field", f.ItemSchema.GetType())
		return meta.NewSchemaError(msg, path...)
	}
	if f.ItemSchema.GetName() != "" {
		return meta.NewSchemaError("array item schema must not set name", path...)
	}
	if f.ItemSchema.GetMode() != "" {
		return meta.NewSchemaError("array item schema must not set mode", path...)
	}
	if f.ItemSchema.GetDefault() != nil {
		return meta.NewSchemaError("array item schema must not set default", path...)
	}
	return nil
}

// rerootItemSchemaErrors moves errors of the item field, rooted at the item's
// own (borrowed) name, under the array's schema property.
func (f ArrayField) rerootItemSchemaErrors(err error) error {
	if err == nil {
		return nil
	}
	schemaErrs, ok := asSchemaErrors(err)
	if !ok {
		return err
	}
	rerooted := make([]meta.SchemaError, 0, len(schemaErrs))
	for _, schemaErr := range schemaErrs {
		schemaErr.DropFirstPathSegment()
		schemaErr.PrependPath(f.schemaPathPrefix("item_schema")...)
		rerooted = append(rerooted, schemaErr)
	}
	return multiSchemaError{errors: rerooted}
}

// itemField is the item schema bound to the array's name; every item is required.
func (f ArrayField) itemField() Field {
	return f.ItemSchema.withNameAndMode(f.Name, FieldModeRequired)
}

func (f ArrayField) ValidateValue(value any) (any, error) {
	return f.validateValueAt(value, []meta.PathSegment{f.nameAsValuePath()})
}

func (f ArrayField) validateValueAt(value any, path []meta.PathSegment) (any, error) {
	if value == nil {
		if f.IsRequired() {
			return nil, f.schemaValueErrorAt("field is required", path)
		}
		return nil, nil
	}
	val, ok := value.([]any)
	if !ok {
		return value, f.schemaValueErrorAt("the value must be an array", path)
	}
	errs := []meta.SchemaError{}
	if f.IsRequired() && len(val) == 0 {
		errs = append(errs, f.schemaValueErrorAt("the array must not be empty", path))
	}
	field := f.itemField()
	validatedValues := slices.Clone(val)
	for i, itemVal := range val {
		path = append(path, meta.IndexSegment(i))
		itemVal, err := field.validateValueAt(itemVal, path)
		path = path[:len(path)-1]
		if err == nil {
			validatedValues[i] = itemVal
			continue
		}
		if schemaErrs, ok := asSchemaErrors(err); ok {
			errs = append(errs, schemaErrs...)
			continue
		}
		return nil, err
	}
	if len(errs) > 0 {
		return nil, multiSchemaError{errors: errs}
	}
	return validatedValues, nil
}

func validateSchema(schema []Field, parentPath []meta.PathSegment, containerName string) error {
	errs := []meta.SchemaError{}
	seen := mapset.NewSet[string]()
	for _, field := range schema {
		name := field.GetName()
		err := validateObjectSubField(field, containerName)
		if err == nil && seen.Contains(name) {
			err = meta.NewSchemaError("duplicate field name", meta.PropertySegment("name", name))
		}
		seen.Add(name)
		if err == nil {
			continue
		}
		if schemaErr, ok := errors.AsType[meta.SchemaError](err); ok {
			schemaErr.PrependPath(parentPath...)
			errs = append(errs, schemaErr)
			continue
		}
		return err
	}
	if len(errs) > 0 {
		return multiSchemaError{
			errors: errs,
		}
	}
	return nil
}

func validateObjectSubField(field Field, containerName string) error {
	if !field.GetType().IsValidObjSubtype() {
		msg := fmt.Sprintf("field of type %s cannot be a part of %s", field.GetType(), containerName)
		return meta.NewSchemaError(msg, meta.PropertySegment("name", field.GetName()))
	}
	return validateSubField(field, containerName)
}

// validateSubField checks that a field is allowed inside a container field's
// schema. Sub-fields support neither internal mode (locked/computed values are
// a top-level concept) nor secrets (masking is implemented for top-level
// fields only).
func validateSubField(field Field, containerName string) error {
	if field.GetMode() == FieldModeInternal {
		return meta.NewSchemaError(
			fmt.Sprintf("internal field cannot be a part of %s", containerName),
			meta.PropertySegment("name", field.GetName()),
		)
	}
	if stringField, ok := field.(StringField); ok && stringField.Secret {
		return meta.NewSchemaError(
			fmt.Sprintf("secret field cannot be a part of %s", containerName),
			meta.PropertySegment("name", field.GetName()),
		)
	}
	return field.Validate()
}
