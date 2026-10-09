package meta

import (
	"errors"
	"strings"
	"testing"
)

func AssertValidationErrorContains(t testing.TB, err error, texts ...string) {
	t.Helper()

	var detail string
	if validationErr, ok := errors.AsType[EntityValidationError](err); ok {
		detail = validationErr.Error()
	} else if fieldErr, ok := errors.AsType[FieldError](err); ok {
		detail = fieldErr.Error()
	} else {
		t.Fatalf("expected validation error, got %T: %v", err, err)
	}
	for _, text := range texts {
		if !strings.Contains(detail, text) {
			t.Errorf("expected validation error %q to contain %q", detail, text)
		}
	}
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
