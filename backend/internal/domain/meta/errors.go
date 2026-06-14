package meta

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type ErrorKind string

const (
	ErrorKindValidation      ErrorKind = "validation"
	ErrorKindAuthentication  ErrorKind = "authentication"
	ErrorKindAuthorization   ErrorKind = "authorization"
	ErrorKindDeletionBlocked ErrorKind = "deletion_blocked"
	ErrorKindEntityLocked    ErrorKind = "entity_locked"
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
	return fmt.Sprintf("%s has invalid value", e.FieldName)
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
	if e.Entity == "" {
		return "validation failed"
	}
	return fmt.Sprintf("%s validation failed", e.Entity)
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

func (e EntityValidationError) ErrorExtra() any {
	return e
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
	if e.Entity == "" {
		return "entity already exists"
	}
	return fmt.Sprintf("%s already exists", e.Entity)
}

func (e DuplicateFieldError) ErrorKind() ErrorKind {
	return ErrorKindValidation
}

func (e DuplicateFieldError) ErrorExtra() any {
	return e
}

type SimpleError struct {
	Message string
	Kind    ErrorKind
}

type EntityLockedError struct {
	Entity         EntityType `json:"entity"`
	EntityID       int64      `json:"entity_id"`
	LockedByUserID int64      `json:"locked_by_user_id"`
	JobID          *int64     `json:"job_id,omitempty"`
	Reason         string     `json:"reason"`
	CreatedAt      time.Time  `json:"created_at"`
	ExpiresAt      time.Time  `json:"expires_at"`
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

func NewEntityLockedError(
	entity EntityType,
	entityID int64,
	lockedByUserID int64,
	jobID *int64,
	reason string,
	createdAt time.Time,
	expiresAt time.Time,
) EntityLockedError {
	return EntityLockedError{
		Entity:         entity,
		EntityID:       entityID,
		LockedByUserID: lockedByUserID,
		JobID:          copyInt64Ptr(jobID),
		Reason:         reason,
		CreatedAt:      createdAt,
		ExpiresAt:      expiresAt,
	}
}

func (e EntityLockedError) Error() string {
	if e.Entity == "" {
		return "entity is locked"
	}
	return fmt.Sprintf("%s is locked", strings.ReplaceAll(string(e.Entity), "_", " "))
}

func (e EntityLockedError) ErrorKind() ErrorKind {
	return ErrorKindEntityLocked
}

func (e EntityLockedError) ErrorExtra() any {
	return e
}

func (e SimpleError) Error() string {
	return e.Message
}

func (e SimpleError) ErrorKind() ErrorKind {
	return e.Kind
}

func (e SimpleError) ErrorExtra() any {
	return nil
}

func copyInt64Ptr(v *int64) *int64 {
	if v == nil {
		return nil
	}
	copied := *v
	return &copied
}
