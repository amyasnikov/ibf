package meta

import (
	"errors"
	"fmt"
	"strings"
)

type ErrorKind string

const (
	ErrorKindValidation      ErrorKind = "validation"
	ErrorKindAuthentication  ErrorKind = "authentication"
	ErrorKindAuthorization   ErrorKind = "authorization"
	ErrorKindDeletionBlocked ErrorKind = "deletion_blocked"
)

// JSON schema validation error
type SchemaError struct {
	Message string `json:"message"`
	Path    string `json:"path"` // slash-separated path to the field
}

func (e SchemaError) Error() string {
	return fmt.Sprintf("%s: %s", e.Path, e.Message)
}

type FieldError struct {
	FieldName    string        `json:"field_name"`
	ErrorMessage string        `json:"error_message"`
	SchemaErrors []SchemaError `json:"schema_errors,omitempty"`
}

func NewFieldError(fieldName, errorMessage string) FieldError {
	return FieldError{
		FieldName:    fieldName,
		ErrorMessage: errorMessage,
	}
}

func NewFieldSchemaError(fieldName string, errs []SchemaError) FieldError {
	return FieldError{
		FieldName:    fieldName,
		ErrorMessage: "invalid schema",
		SchemaErrors: errs,
	}
}

func (e FieldError) AsValidationError(entity string) EntityValidationError {
	return EntityValidationError{
		Entity:      entity,
		FieldErrors: []FieldError{e},
	}
}

func (e FieldError) Error() string {
	b := strings.Builder{}
	b.WriteString(e.FieldName)
	b.WriteString(": ")
	b.WriteString(e.ErrorMessage)
	for _, schemaError := range e.SchemaErrors {
		b.WriteString("; ")
		b.WriteString(schemaError.Error())
	}
	return b.String()
}

func (e FieldError) ErrorKind() ErrorKind {
	return ErrorKindValidation
}

type EntityValidationError struct {
	Entity        string       `json:"entity"`
	FieldErrors   []FieldError `json:"field_errors,omitempty"`
	GeneralErrors []string     `json:"general_errors,omitempty"`
}

func NewEntityValidationError(entity string) EntityValidationError {
	return EntityValidationError{
		Entity:        entity,
		FieldErrors:   []FieldError{},
		GeneralErrors: []string{},
	}
}

func NewEntityValErrorGeneral(entity, errorMessage string) EntityValidationError {
	return EntityValidationError{
		Entity:        entity,
		FieldErrors:   []FieldError{},
		GeneralErrors: []string{errorMessage},
	}
}

func NewEntityValErrorField(entity, fieldName, errorMessage string) EntityValidationError {
	return EntityValidationError{
		Entity:        entity,
		FieldErrors:   []FieldError{NewFieldError(fieldName, errorMessage)},
		GeneralErrors: []string{},
	}
}

func (e EntityValidationError) Error() string {
	b := strings.Builder{}
	b.WriteString(e.Entity)
	b.WriteString(" validation failed.")
	for _, fieldError := range e.FieldErrors {
		b.WriteString(" ")
		b.WriteString(fieldError.Error())
		b.WriteString(";")
	}
	for _, generalError := range e.GeneralErrors {
		b.WriteString(" ")
		b.WriteString(generalError)
		b.WriteString(";")
	}
	return b.String()
}

func (e EntityValidationError) Err() error {
	if e.HasErrors() {
		return e
	}
	return nil
}

func (e EntityValidationError) HasErrors() bool {
	return len(e.FieldErrors) > 0 || len(e.GeneralErrors) > 0
}

func (e *EntityValidationError) AddError(err error) {
	if err == nil {
		return
	}
	if fieldError, ok := errors.AsType[FieldError](err); ok {
		e.FieldErrors = append(e.FieldErrors, fieldError)
	} else {
		e.GeneralErrors = append(e.GeneralErrors, err.Error())
	}
}

func (e EntityValidationError) ErrorKind() ErrorKind {
	return ErrorKindValidation
}

type DuplicateFieldError struct {
	Entity string            `json:"entity"`
	Fields map[string]string `json:"fields"` // key is the field name, value is the duplicate value
}

func NewDuplicateFieldError(entity string, fields map[string]string) DuplicateFieldError {
	return DuplicateFieldError{
		Entity: entity,
		Fields: fields,
	}
}

func (e DuplicateFieldError) Error() string {
	b := strings.Builder{}
	b.WriteString(e.Entity)
	b.WriteString(" with the following field")
	if len(e.Fields) > 1 {
		b.WriteString("s")
	}
	b.WriteString(" already exists:")
	for key, val := range e.Fields {
		b.WriteString(" ")
		b.WriteString(key)
		b.WriteString("=")
		b.WriteString(val)
	}
	return b.String()
}

func (e DuplicateFieldError) ErrorKind() ErrorKind {
	return ErrorKindValidation
}

type SimpleError struct {
	Message string    `json:"message"`
	Kind    ErrorKind `json:"-"`
}

func NewAuthenticationError(message string) SimpleError {
	return SimpleError{
		Message: message,
		Kind:    ErrorKindAuthentication,
	}
}

func NewAuthorizationError(message string) SimpleError {
	return SimpleError{
		Message: message,
		Kind:    ErrorKindAuthorization,
	}
}

func NewDeletionBlockedError(message string) SimpleError {
	return SimpleError{
		Message: message,
		Kind:    ErrorKindDeletionBlocked,
	}
}

func (e SimpleError) Error() string {
	return e.Message
}

func (e SimpleError) ErrorKind() ErrorKind {
	return e.Kind
}
