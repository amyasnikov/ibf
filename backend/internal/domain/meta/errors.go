package meta

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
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

// ASCII identifier: first character [A-Za-z_], then [A-Za-z0-9_]*.
var pathKeyRegexp = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

type segmentKind int

const (
	segmentKey segmentKind = iota
	segmentIndex
	segmentFilter
)

// PathSegment is a single segment of a SchemaError path. The kind determines
// how the segment is rendered: keys as `.name` (or `["name"]` when the name
// is not a plain identifier), indices as `[i]`, and filters verbatim.
type PathSegment struct {
	kind  segmentKind
	value string
}

// KeySegment addresses an object property by name.
func KeySegment(name string) PathSegment {
	return PathSegment{kind: segmentKey, value: name}
}

// IndexSegment addresses an array element by index.
func IndexSegment(index int) PathSegment {
	return PathSegment{kind: segmentIndex, value: strconv.Itoa(index)}
}

// FilterSegment addresses array items matching a JSONPath filter expression,
// e.g. `[?(@.name == 'region')]`.
func FilterSegment(filter string) PathSegment {
	return PathSegment{kind: segmentFilter, value: filter}
}

// PropertySegment addresses array items whose property equals the given
// value, e.g. `[?(@.name == 'region')]`.
func PropertySegment(property, value string) PathSegment {
	return FilterSegment(fmt.Sprintf(`[?(@.%s == %q)]`, property, value))
}

func (s PathSegment) render(b *strings.Builder) {
	switch s.kind {
	case segmentIndex:
		fmt.Fprintf(b, "[%s]", s.value)
	case segmentFilter:
		b.WriteString(s.value)
	default:
		if pathKeyRegexp.MatchString(s.value) {
			fmt.Fprintf(b, ".%s", s.value)
			return
		}
		quoted, _ := json.Marshal(s.value)
		fmt.Fprintf(b, "[%s]", quoted)
	}
}

// JSON schema validation error
type SchemaError struct {
	Message  string
	backPath []PathSegment
}

func NewSchemaError(message string, path ...PathSegment) SchemaError {
	backPath := slices.Clone(path)
	slices.Reverse(backPath)
	return SchemaError{Message: message, backPath: backPath}
}

func (e SchemaError) Error() string {
	return fmt.Sprintf("%s: %s", e.Path(), e.Message)
}

func (e *SchemaError) PrependPath(prefix ...PathSegment) {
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
	b := strings.Builder{}
	b.WriteString("$")
	for _, item := range slices.Backward(e.backPath) {
		item.render(&b)
	}
	return b.String()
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
	b.WriteString(e.Summary())
	b.WriteString(" ")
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

// Summary returns a one-line description without the field and general errors, which ErrorExtra exposes.
func (e EntityValidationError) Summary() string {
	return fmt.Sprintf("%s validation failed.", e.Entity)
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

func (e DuplicateFieldError) Summary() string {
	return e.Error()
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

func (e EntityLockedError) Summary() string {
	return e.Error()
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

func (e SimpleError) Summary() string {
	return e.Message
}
