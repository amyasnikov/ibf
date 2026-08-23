package infra

import (
	"strings"
	"testing"

	"github.com/amyasnikov/iacinator/internal/domain/meta"

	"github.com/stretchr/testify/assert"
)

type scopeOption func(*InfraScope)

func newValidScope(opts ...scopeOption) InfraScope {
	t := InfraScope{
		ID:           1,
		Name:         "scope-prod_1",
		Infra:        newValidInfra(),
		Deduplicator: "abc",
	}
	for _, opt := range opts {
		opt(&t)
	}
	return t
}

func withScopeName(name string) scopeOption {
	return func(t *InfraScope) {
		t.Name = name
	}
}

func withScopeInfra(i Infra) scopeOption {
	return func(t *InfraScope) {
		t.Infra = i
	}
}

func withScopeDeduplicator(deduplicator string) scopeOption {
	return func(t *InfraScope) {
		t.Deduplicator = deduplicator
	}
}

func TestInfraScopeValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		opts        []scopeOption
		wantErrText string
	}{
		{
			name: "valid scope",
		},
		{
			name: "name starts with underscore",
			opts: []scopeOption{withScopeName("_scope")},
		},
		{
			name: "name contains hyphen",
			opts: []scopeOption{withScopeName("scope-prod")},
		},
		{
			name:        "empty name",
			opts:        []scopeOption{withScopeName("")},
			wantErrText: "field is required",
		},
		{
			name:        "name too long",
			opts:        []scopeOption{withScopeName(strings.Repeat("n", 256))},
			wantErrText: "field must be less than 255 characters",
		},
		{
			name:        "name starts with digit",
			opts:        []scopeOption{withScopeName("1scope")},
			wantErrText: "must start with a letter or underscore",
		},
		{
			name:        "name contains space",
			opts:        []scopeOption{withScopeName("scope prod")},
			wantErrText: "then letters, digits, underscores or hyphens",
		},
		{
			name:        "deduplicator too short",
			opts:        []scopeOption{withScopeDeduplicator("ab")},
			wantErrText: "must be 3 characters",
		},
		{
			name:        "deduplicator too long",
			opts:        []scopeOption{withScopeDeduplicator("abcd")},
			wantErrText: "must be 3 characters",
		},
		{
			name: "deduplicator length follows infra",
			opts: []scopeOption{
				withScopeInfra(newValidInfra(withDedupLength(4))),
				withScopeDeduplicator("abcd"),
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			entity := newValidScope(test.opts...)
			err := entity.Validate()
			if test.wantErrText == "" {
				assert.NoError(t, err)
				return
			}
			meta.AssertValidationErrorContains(t, err, test.wantErrText)
		})
	}
}
