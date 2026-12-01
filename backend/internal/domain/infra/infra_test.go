package infra

import (
	"strings"
	"testing"

	"github.com/amyasnikov/ibf/internal/domain/meta"

	"github.com/stretchr/testify/assert"
)

type infraOption func(*Infra)

func newValidInfra(opts ...infraOption) Infra {
	i := Infra{
		ID:          1,
		Name:        "core-network",
		Description: "Core network infrastructure",
		Executable:  "/usr/bin/terraform",
		Type:        InfraTypeTerraform,
		DedupLength: 3,
	}
	for _, opt := range opts {
		opt(&i)
	}
	return i
}

func withName(name string) infraOption {
	return func(i *Infra) {
		i.Name = name
	}
}

func withDescription(description string) infraOption {
	return func(i *Infra) {
		i.Description = description
	}
}

func withType(t InfraType) infraOption {
	return func(i *Infra) {
		i.Type = t
	}
}

func withExecutable(executable string) infraOption {
	return func(i *Infra) {
		i.Executable = executable
	}
}

func withDedupLength(length int) infraOption {
	return func(i *Infra) {
		i.DedupLength = length
	}
}

func TestInfraValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		opts        []infraOption
		wantErrText string
	}{
		{
			name:        "valid infra",
			opts:        nil,
			wantErrText: "",
		},
		{
			name:        "valid opentofu infra",
			opts:        []infraOption{withType(InfraTypeOpenTofu)},
			wantErrText: "",
		},
		{
			name:        "empty name",
			opts:        []infraOption{withName("")},
			wantErrText: "field is required",
		},
		{
			name:        "name too long",
			opts:        []infraOption{withName(strings.Repeat("n", 256))},
			wantErrText: "field must be less than 255 characters",
		},
		{
			name:        "empty description is allowed",
			opts:        []infraOption{withDescription("")},
			wantErrText: "",
		},
		{
			name:        "very long description is allowed",
			opts:        []infraOption{withDescription(strings.Repeat("d", 20001))},
			wantErrText: "",
		},
		{
			name:        "unsupported infra type",
			opts:        []infraOption{withType("unknown")},
			wantErrText: "only terraform and opentofu are supported",
		},
		{
			name:        "empty executable",
			opts:        []infraOption{withExecutable("")},
			wantErrText: "field is required",
		},
		{
			name:        "relative executable path",
			opts:        []infraOption{withExecutable("usr/bin/terraform")},
			wantErrText: "must be an absolute POSIX path",
		},
		{
			name:        "non normalized executable path",
			opts:        []infraOption{withExecutable("/usr/bin/../bin/terraform")},
			wantErrText: "path must be normalized",
		},
		{
			name:        "root executable path",
			opts:        []infraOption{withExecutable("/")},
			wantErrText: "must point to a binary file",
		},
		{
			name: "maximum deduplicator length",
			opts: []infraOption{withDedupLength(5)},
		},
		{
			name:        "zero dedup length",
			opts:        []infraOption{withDedupLength(0)},
			wantErrText: "must be between 1 and 5 inclusive",
		},
		{
			name:        "dedup length too large",
			opts:        []infraOption{withDedupLength(6)},
			wantErrText: "must be between 1 and 5 inclusive",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			entity := newValidInfra(test.opts...)
			err := entity.Validate()
			if test.wantErrText == "" {
				assert.NoError(t, err)
				return
			}
			meta.AssertValidationErrorContains(t, err, test.wantErrText)
		})
	}
}
