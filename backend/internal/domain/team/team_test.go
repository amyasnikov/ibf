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

func TestTeamConvertToShortName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		fullName   string
		externalID string
		want       string
	}{
		{name: "slugifies name", fullName: "Platform Engineering", want: "platform-engineering"},
		{
			name:       "keeps valid slug with external ID",
			fullName:   "Platform Engineering",
			externalID: "1",
			want:       "platform-engineering",
		},
		{name: "replaces empty slug", fullName: "---", externalID: "1", want: "t-a4ayc"},
		{
			name:       "truncates long slug",
			fullName:   strings.Repeat("a", 51),
			externalID: "1",
			want:       strings.Repeat("a", 44) + "-a4ayc",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			tm := Team{ExternalID: test.externalID}
			tm.ConvertToShortName(test.fullName)

			assert.Equal(t, test.want, tm.ShortName)
		})
	}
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
			opts:        []teamOption{withShortName(strings.Repeat("a", 51))},
			wantErrText: "field must be less than 50 characters",
		},
		{
			name:        "short_name lowercase valid",
			opts:        []teamOption{withShortName("plat")},
			wantErrText: "",
		},
		{
			name:        "short_name with digits underscores and dashes valid",
			opts:        []teamOption{withShortName("Platform_1-dev")},
			wantErrText: "",
		},
		{
			name:        "short_name starting with digit rejected",
			opts:        []teamOption{withShortName("1PLAT")},
			wantErrText: "must start with a letter and contain only ASCII letters, digits, underscores and dashes",
		},
		{
			name:        "short_name with spaces rejected",
			opts:        []teamOption{withShortName("PL AT")},
			wantErrText: "must start with a letter and contain only ASCII letters, digits, underscores and dashes",
		},
		{
			name:        "short_name single char valid",
			opts:        []teamOption{withShortName("A")},
			wantErrText: "",
		},
		{
			name:        "short_name max length valid",
			opts:        []teamOption{withShortName(strings.Repeat("a", 50))},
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
