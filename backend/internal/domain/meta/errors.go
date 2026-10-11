package meta

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

type ErrorKind string

const (
	ErrorKindValidation      ErrorKind = "validation"
	ErrorKindAuthentication  ErrorKind = "authentication"
	ErrorKindAuthorization   ErrorKind = "authorization"
	ErrorKindDeletionBlocked ErrorKind = "deletion_blocked"
	ErrorKindEntityLocked    ErrorKind = "entity_locked"
	ErrorKindConflict        ErrorKind = "conflict"
)

// JSON schema validation error
type SchemaError struct {
	Message  string
	backPath []string
}

func NewSchemaError(message string, path ...string) SchemaError {
	slices.Reverse(path)
	return SchemaError{Message: message, backPath: path}
}

func (e SchemaError) Error() string {
	return fmt.Sprintf("%s: %s", e.Path(), e.Message)
}

func (e *SchemaError) PrependPath(prefix ...string) {
	for _, item := range slices.Backward(prefix) {
		e.backPath = append(e.backPath, item)
	}
}

// DropFirstPathSegment removes the first segment from the path.
// Useful when re-rooting a sub-error under a new parent, e.g. when the
// error's own field name segment is not part of the re-rooted path.
func (e *SchemaError) DropFirstPathSegment() {
	if len(e.backPath) > 0 {
		e.backPath = e.backPath[:len(e.backPath)-1]
	}
}

func (e SchemaError) Path() string {
	items := []string{"$"}
	for _, item := range slices.Backward(e.backPath) {
		items = append(items, item)
	}
	return strings.Join(items, ".")
}

func (e SchemaError) MarshalJSON() ([]byte, error) {
	err := struct {
		Message string `json:"message"`
		Path    string `json:"path"`
	}{
		Message: e.Message,
		Path:    e.Path(),
	}
	return json.Marshal(err)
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
	if e.ErrorMessage != "" {
		fmt.Fprintf(&b, ": %s.", e.ErrorMessage)
	} else {
		b.WriteString(".")
	}
	if len(e.SchemaErrors) > 0 {
		b.WriteString(" Schema Errors: ")
	}
	for i, se := range e.SchemaErrors {
		b.WriteString(se.Error())
		if i != len(e.SchemaErrors)-1 {
			b.WriteString("; ")
		}
	}
	if len(e.SchemaErrors) > 0 {
		b.WriteString(".")
	}
	return b.String()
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
	fmt.Fprintf(&b, "%s validation failed. ", e.Entity)
	allErrors := make([]string, 0, len(e.FieldErrors)+len(e.GeneralErrors))
	for _, fe := range e.FieldErrors {
		allErrors = append(allErrors, fe.Error())
	}
	allErrors = append(allErrors, e.GeneralErrors...)
	for i, anyErr := range allErrors {
		b.WriteString(anyErr)
		if !strings.HasSuffix(anyErr, ".") {
			b.WriteString(".")
		}
		if i != len(allErrors)-1 {
			b.WriteString(" ")
		}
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
	Entity   EntityType `json:"entity"`
	EntityID int64      `json:"entity_id"`
	JobID    int64      `json:"job_id"`
	Reason   string     `json:"reason"`
}

func LockedError(entity EntityType, entityID int64, lockingJob Link) EntityLockedError {
	return EntityLockedError{
		Entity:   entity,
		EntityID: entityID,
		JobID:    lockingJob.ID,
		Reason:   lockingJob.Name,
	}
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

func NewConflictError(message string) SimpleError {
	return SimpleError{Message: message, Kind: ErrorKindConflict}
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
