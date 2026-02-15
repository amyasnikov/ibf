package meta

import (
	"errors"
	"strings"
)

type ErrorKind string

const (
	ErrorKindValidation     ErrorKind = "validation"
	ErrorKindAuthentication ErrorKind = "authentication"
	ErrorKindAuthorization  ErrorKind = "authorization"
)

type FieldError struct {
	FieldName    string `json:"field_name"`
	ErrorMessage string `json:"error_message"`
}

func NewFieldError(fieldName, errorMessage string) FieldError {
	return FieldError{
		FieldName:    fieldName,
		ErrorMessage: errorMessage,
	}
}

func (e FieldError) Error() string {
	return e.FieldName + ": " + e.ErrorMessage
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
		b.WriteString(" " + fieldError.Error() + ";")
	}
	for _, generalError := range e.GeneralErrors {
		b.WriteString(" " + generalError + ";")
	}
	return b.String()
}

func (e EntityValidationError) Err() error {
	if len(e.FieldErrors) == 0 && len(e.GeneralErrors) == 0 {
		return nil
	}
	return e
}

func (e *EntityValidationError) AddError(err error) {
	if err == nil {
		return
	}
	var fieldError FieldError
	if errors.As(err, &fieldError) {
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
		b.WriteString(" " + key + "=" + val)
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

func (e SimpleError) Error() string {
	return e.Message
}

func (e SimpleError) ErrorKind() ErrorKind {
	return e.Kind
}
