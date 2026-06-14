package infra

import (
	"strings"
	"testing"

	"github.com/amyasnikov/iacinator/internal/domain/meta"

	"github.com/stretchr/testify/assert"
)

type tenantOption func(*InfraTenant)

func newValidTenant(opts ...tenantOption) InfraTenant {
	t := InfraTenant{
		ID:           1,
		Name:         "tenant-prod_1",
		Infra:        newValidInfra(),
		Deduplicator: "abc",
	}
	for _, opt := range opts {
		opt(&t)
	}
	return t
}

func withTenantName(name string) tenantOption {
	return func(t *InfraTenant) {
		t.Name = name
	}
}

func withTenantInfra(i Infra) tenantOption {
	return func(t *InfraTenant) {
		t.Infra = i
	}
}

func withTenantDeduplicator(deduplicator string) tenantOption {
	return func(t *InfraTenant) {
		t.Deduplicator = deduplicator
	}
}

func TestInfraTenantValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		opts        []tenantOption
		wantErrText string
	}{
		{
			name: "valid tenant",
		},
		{
			name: "name starts with underscore",
			opts: []tenantOption{withTenantName("_tenant")},
		},
		{
			name: "name contains hyphen",
			opts: []tenantOption{withTenantName("tenant-prod")},
		},
		{
			name:        "empty name",
			opts:        []tenantOption{withTenantName("")},
			wantErrText: "field is required",
		},
		{
			name:        "name too long",
			opts:        []tenantOption{withTenantName(strings.Repeat("n", 256))},
			wantErrText: "field must be less than 255 characters",
		},
		{
			name:        "name starts with digit",
			opts:        []tenantOption{withTenantName("1tenant")},
			wantErrText: "must start with a letter or underscore",
		},
		{
			name:        "name contains space",
			opts:        []tenantOption{withTenantName("tenant prod")},
			wantErrText: "then letters, digits, underscores or hyphens",
		},
		{
			name:        "deduplicator too short",
			opts:        []tenantOption{withTenantDeduplicator("ab")},
			wantErrText: "must be 3 characters",
		},
		{
			name:        "deduplicator too long",
			opts:        []tenantOption{withTenantDeduplicator("abcd")},
			wantErrText: "must be 3 characters",
		},
		{
			name: "deduplicator length follows infra",
			opts: []tenantOption{
				withTenantInfra(newValidInfra(withDedupLength(4))),
				withTenantDeduplicator("abcd"),
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			entity := newValidTenant(test.opts...)
			err := entity.Validate()
			if test.wantErrText == "" {
				assert.NoError(t, err)
				return
			}
			meta.AssertValidationErrorContains(t, err, test.wantErrText)
		})
	}
}
