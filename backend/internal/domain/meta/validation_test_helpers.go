package meta

import (
	"errors"
	"strings"
	"testing"
)

func AssertValidationErrorContains(t testing.TB, err error, texts ...string) {
	t.Helper()

	detail, ok := validationErrorDetail(err)
	if !ok {
		t.Fatalf("expected validation error, got %T: %v", err, err)
	}
	for _, text := range texts {
		if !strings.Contains(detail, text) {
			t.Errorf("expected validation error detail %q to contain %q", detail, text)
		}
	}
}

func validationErrorDetail(err error) (string, bool) {
	if validationErr, ok := errors.AsType[EntityValidationError](err); ok {
		return entityValidationErrorDetail(validationErr), true
	}

	var fieldErr FieldError
	if errors.As(err, &fieldErr) {
		return fieldErr.Error(), true
	}

	return "", false
}

func entityValidationErrorDetail(err EntityValidationError) string {
	b := strings.Builder{}
	b.WriteString(err.Error())
	b.WriteString(".")
	for _, fieldError := range err.FieldErrors {
		b.WriteString(" ")
		b.WriteString(fieldError.Error())
		b.WriteString(";")
	}
	for _, generalError := range err.GeneralErrors {
		b.WriteString(" ")
		b.WriteString(generalError)
		b.WriteString(";")
	}
	return b.String()
}

func AssertDuplicateFieldError(t testing.TB, err error, entity, fieldName string) {
	t.Helper()

	var duplicateErr DuplicateFieldError
	if !errors.As(err, &duplicateErr) {
		t.Fatalf("expected duplicate field error, got %T: %v", err, err)
	}
	if duplicateErr.Entity != entity {
		t.Errorf("expected duplicate entity %q, got %q", entity, duplicateErr.Entity)
	}
	if _, ok := duplicateErr.Fields[fieldName]; !ok {
		t.Errorf("expected duplicate field %q in %v", fieldName, duplicateErr.Fields)
	}
}
