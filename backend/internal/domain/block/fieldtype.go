package block

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

// ASCII identifier: first character [A-Za-z_], then [A-Za-z0-9_]*.
var fieldNameRegexp = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// enum for field types

type FieldType string

const (
	FieldTypeString   FieldType = "string"
	FieldTypeNumber   FieldType = "number"
	FieldTypeBoolean  FieldType = "boolean"
	FieldTypeProvider FieldType = "provider"
	FieldTypeBlock    FieldType = "block"
)

func (t FieldType) IsValid() bool {
	switch t {
	case FieldTypeString, FieldTypeNumber, FieldTypeBoolean, FieldTypeProvider, FieldTypeBlock:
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

// enum for table entities

// type TableEntity string

// const (
// 	TableEntityBlockTemplate TableEntity = "block_template"
// 	TableEntityProviderType  TableEntity = "provider_type"
// 	TableEntityBlock         TableEntity = "block"
// 	TableEntityProvider      TableEntity = "provider"
// )

// func (t TableEntity) IsValid() bool {
// 	switch t {
// 	case TableEntityBlockTemplate, TableEntityProviderType, TableEntityBlock, TableEntityProvider:
// 		return true
// 	default:
// 		return false
// 	}
// }

// func (t TableEntity) String() string { return string(t) }

// func ParseTableEntity(s string) (TableEntity, error) {
// 	t := TableEntity(s)
// 	if !t.IsValid() {
// 		return "", errors.New("invalid table entity")
// 	}
// 	return t, nil
// }

// Fields

type Field interface {
	GetName() string
	GetType() FieldType
	Validate() error
	ValidateValue(value any) (any, error)
}

type BaseField struct {
	Name        string `json:"name"`
	VerboseName string `json:"verbose_name,omitempty"`
	Description string `json:"description,omitempty"`
	Optional    bool   `json:"optional,omitempty"`
}

func (f BaseField) GetName() string {
	return f.Name
}

func (f BaseField) nameAsPath() string {
	return valuePath(f.Name)
}

func (f BaseField) validateName() error {
	if f.Name == "" {
		return meta.SchemaError{
			Path:    f.nameAsPath(),
			Message: "name is required",
		}
	}
	if !fieldNameRegexp.MatchString(f.Name) {
		return meta.SchemaError{
			Path:    f.nameAsPath(),
			Message: "name must start with an ASCII letter or underscore and contain only ASCII letters, digits, and underscores",
		}
	}
	return nil
}

// String field

type StringField struct {
	BaseField
	Default string `json:"default,omitempty"`
	Regex   string `json:"regex,omitempty"`
}

func (f StringField) GetType() FieldType {
	return FieldTypeString
}

func (f StringField) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		BaseField
		Default string    `json:"default,omitempty"`
		Type    FieldType `json:"type"`
	}{
		BaseField: f.BaseField,
		Default:   f.Default,
		Type:      f.GetType(),
	})
}

func (f StringField) Validate() error {
	if err := f.validateName(); err != nil {
		return err
	}
	if f.Regex == "" {
		return nil
	}
	if _, err := regexp.Compile(f.Regex); err != nil {
		return meta.SchemaError{
			Path:    f.nameAsPath(),
			Message: fmt.Sprintf("regex must be a valid regular expression: %v", err),
		}
	}
	return nil
}

func (f StringField) ValidateValue(value any) (any, error) {
	switch v := value.(type) {
	case nil:
		if !f.Optional {
			return nil, meta.SchemaError{
				Path:    f.nameAsPath(),
				Message: "field is required",
			}
		}
		return f.Default, nil
	case string:
		if !f.Optional && v == "" {
			return nil, meta.SchemaError{
				Path:    f.nameAsPath(),
				Message: "field is required",
			}
		}
		if f.Regex != "" && !regexp.MustCompile(f.Regex).MatchString(v) {
			return nil, meta.SchemaError{
				Path:    f.nameAsPath(),
				Message: "value does not match regex",
			}
		}
		return value, nil
	default:
		return nil, meta.SchemaError{
			Path:    f.nameAsPath(),
			Message: "value must be a string",
		}
	}
}

// Number field

type NumberField struct {
	BaseField
	Default *float64 `json:"default,omitempty"`
	Min     *float64 `json:"min,omitempty"`
	Max     *float64 `json:"max,omitempty"`
}

func (f NumberField) GetType() FieldType {
	return FieldTypeNumber
}

func (f NumberField) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		BaseField
		Default *float64  `json:"default,omitempty"`
		Type    FieldType `json:"type"`
	}{
		BaseField: f.BaseField,
		Default:   f.Default,
		Type:      f.GetType(),
	})
}

func (f NumberField) Validate() error {
	if err := f.validateName(); err != nil {
		return err
	}
	if f.Min != nil && f.Max != nil && *f.Min > *f.Max {
		return meta.SchemaError{
			Path:    f.nameAsPath(),
			Message: "min must be less than or equal to max",
		}
	}
	if f.Min != nil && f.Default != nil && *f.Default < *f.Min {
		return meta.SchemaError{
			Path:    f.nameAsPath(),
			Message: "default must be greater than or equal to min",
		}
	}
	if f.Max != nil && f.Default != nil && *f.Default > *f.Max {
		return meta.SchemaError{
			Path:    f.nameAsPath(),
			Message: "default must be less than or equal to max",
		}
	}
	return nil
}

func (f NumberField) ValidateValue(value any) (any, error) {
	var n float64
	switch v := value.(type) {
	case nil:
		if !f.Optional {
			return nil, meta.SchemaError{
				Path:    f.nameAsPath(),
				Message: "field is required",
			}
		}
		return f.Default, nil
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
			return nil, meta.SchemaError{
				Path:    f.nameAsPath(),
				Message: "value must be a number",
			}
		}
	default:
		return nil, meta.SchemaError{
			Path:    f.nameAsPath(),
			Message: "value must be a number",
		}
	}
	if f.Min != nil && n < *f.Min {
		return nil, meta.SchemaError{
			Path:    f.nameAsPath(),
			Message: "value must be greater than or equal to min",
		}
	}
	if f.Max != nil && n > *f.Max {
		return nil, meta.SchemaError{
			Path:    f.nameAsPath(),
			Message: "value must be less than or equal to max",
		}
	}
	return n, nil
}

// Boolean field

type BooleanField struct {
	BaseField
	Default bool `json:"default,omitempty"`
}

func (f BooleanField) GetType() FieldType {
	return FieldTypeBoolean
}

func (f BooleanField) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		BaseField
		Default bool      `json:"default,omitempty"`
		Type    FieldType `json:"type"`
	}{
		BaseField: f.BaseField,
		Default:   f.Default,
		Type:      f.GetType(),
	})
}

func (f BooleanField) Validate() error {
	return f.validateName()
}

func (f BooleanField) ValidateValue(value any) (any, error) {
	switch value.(type) {
	case nil:
		if !f.Optional {
			return nil, meta.SchemaError{
				Path:    f.nameAsPath(),
				Message: "field is required",
			}
		}
		return f.Default, nil
	case bool:
		return value, nil
	default:
		return nil, meta.SchemaError{
			Path:    f.nameAsPath(),
			Message: "value must be a boolean",
		}
	}
}

// Provider field

type ProviderField struct {
	BaseField
	ProviderTypeID int64  `json:"provider_type"`
	ProviderAlias  string `json:"provider_alias"`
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
		return meta.SchemaError{
			Path:    f.nameAsPath(),
			Message: "provider_alias is required",
		}
	}
	if fieldNameRegexp.MatchString(f.ProviderAlias) {
		return meta.SchemaError{
			Path:    f.nameAsPath(),
			Message: "provider_alias must start with an ASCII letter or underscore and contain only ASCII letters, digits, and underscores",
		}
	}
	return nil
}

func (f ProviderField) Validate() error {
	if err := f.validateName(); err != nil {
		return err
	}
	if f.ProviderTypeID <= 0 {
		return meta.SchemaError{
			Path:    f.nameAsPath(),
			Message: "provider_type must be a positive integer",
		}
	}
	return f.validateProviderAlias()
}

func (f ProviderField) ValidateValue(value any) (any, error) {
	return validateForeignKey(f.BaseField, value, f.nameAsPath())
}

// Block field

type BlockField struct {
	BaseField
	BlockTemplateID int64  `json:"block_template"`
	BlockAccessor   string `json:"block_accessor"`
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
		return meta.SchemaError{
			Path:    f.nameAsPath(),
			Message: "block_accessor is required",
		}
	}
	for part := range strings.SplitSeq(f.BlockAccessor, ".") {
		if part == "" {
			return meta.SchemaError{
				Path:    f.nameAsPath(),
				Message: "block_accessor must not have empty segments (no leading, trailing, or consecutive dots)",
			}
		}
		if !fieldNameRegexp.MatchString(part) {
			return meta.SchemaError{
				Path:    f.nameAsPath(),
				Message: "each block_accessor segment must start with an ASCII letter or underscore and contain only ASCII letters, digits, and underscores",
			}
		}
	}
	return nil
}

func (f BlockField) Validate() error {
	if err := f.validateName(); err != nil {
		return err
	}
	if f.BlockTemplateID <= 0 {
		return meta.SchemaError{
			Path:    f.nameAsPath(),
			Message: "block_template must be a positive integer",
		}
	}
	return f.validateBlockAccessor()
}

func (f BlockField) ValidateValue(value any) (any, error) {
	return validateForeignKey(f.BaseField, value, f.nameAsPath())
}

func validateForeignKey(field BaseField, value any, path string) (any, error) {
	switch v := value.(type) {
	case nil:
		if !field.Optional {
			return nil, meta.SchemaError{
				Path:    path,
				Message: "field is required",
			}
		}
		return nil, nil
	case int64:
		if v <= 0 {
			return nil, meta.SchemaError{
				Path:    path,
				Message: "value must be a positive integer",
			}
		}
		return value, nil
	case json.Number:
		id, err := v.Int64()
		if err != nil || id <= 0 {
			return nil, meta.SchemaError{
				Path:    path,
				Message: "value must be a positive integer",
			}
		}
		return id, nil
	default:
		return nil, meta.SchemaError{
			Path:    path,
			Message: "value must be a positive integer",
		}
	}
}
