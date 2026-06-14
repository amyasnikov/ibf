package team

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

type teamOption func(*Team)

func newValidTeam(opts ...teamOption) Team {
	t := Team{
		ID:        1,
		ShortName: "PLAT",
		FullName:  "Platform Engineering",
	}
	for _, opt := range opts {
		opt(&t)
	}
	return t
}

func withShortName(name string) teamOption {
	return func(t *Team) {
		t.ShortName = name
	}
}

func withFullName(name string) teamOption {
	return func(t *Team) {
		t.FullName = name
	}
}

func TestTeamAsLink(t *testing.T) {
	t.Parallel()

	assert.Equal(t, meta.Link{ID: 1, Name: "PLAT"}, newValidTeam().AsLink())
	assert.Equal(t, meta.EmptyLink, Team{ShortName: "PLAT"}.AsLink())
}

func TestTeamValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		opts        []teamOption
		wantErrText string
	}{
		{
			name:        "valid team",
			opts:        nil,
			wantErrText: "",
		},
		{
			name:        "empty short_name",
			opts:        []teamOption{withShortName("")},
			wantErrText: "field is required",
		},
		{
			name:        "short_name too long",
			opts:        []teamOption{withShortName("ABCDEFGHI")},
			wantErrText: "field must be less than 8 characters",
		},
		{
			name:        "short_name lowercase rejected",
			opts:        []teamOption{withShortName("plat")},
			wantErrText: "must contain only uppercase English letters",
		},
		{
			name:        "short_name with digits rejected",
			opts:        []teamOption{withShortName("PLAT1")},
			wantErrText: "must contain only uppercase English letters",
		},
		{
			name:        "short_name with spaces rejected",
			opts:        []teamOption{withShortName("PL AT")},
			wantErrText: "must contain only uppercase English letters",
		},
		{
			name:        "short_name single char valid",
			opts:        []teamOption{withShortName("A")},
			wantErrText: "",
		},
		{
			name:        "short_name max length valid",
			opts:        []teamOption{withShortName("ABCDEFGH")},
			wantErrText: "",
		},
		{
			name:        "empty full_name",
			opts:        []teamOption{withFullName("")},
			wantErrText: "field is required",
		},
		{
			name:        "full_name too long",
			opts:        []teamOption{withFullName(strings.Repeat("a", 256))},
			wantErrText: "field must be less than 255 characters",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			tm := newValidTeam(test.opts...)
			err := tm.Validate()
			if test.wantErrText == "" {
				assert.NoError(t, err)
				return
			}
			meta.AssertValidationErrorContains(t, err, test.wantErrText)
		})
	}
}
