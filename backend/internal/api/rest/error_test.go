package rest

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
)

// TestNewApiErrorMapsExpectedErrors guards against domain errors silently falling through to an unexpected error
// response, which happens when a type misses any expectedError method.
func TestNewApiErrorMapsExpectedErrors(t *testing.T) {
	t.Parallel()

	tests := map[string]error{
		"entity validation": meta.NewEntityValErrorField("Block", "name", "required"),
		"duplicate field":   meta.NewDuplicateFieldError("Block", map[string]string{"name": "main"}),
		"entity locked":     meta.LockedError(meta.EntityTypeInfraScope, 1, meta.Link{ID: 2, Name: "plan"}),
		"simple":            meta.NewConflictError("conflict"),
	}
	for name, err := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			expected, ok := errors.AsType[expectedError](err)
			require.Truef(t, ok, "%T must implement expectedError", err)
			apiErr := NewApiError(err)
			assert.Equal(t, expected.ErrorKind(), apiErr.Category)
			assert.Equal(t, expected.Summary(), apiErr.Detail)
		})
	}
}
