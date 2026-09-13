package settings

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

func validSettings() Settings {
	return Settings{LDAP: LDAPSettings{
		Enabled: true, URL: "ldaps://ldap.example.com:636", BindDN: "cn=svc,dc=example,dc=com", BindPassword: "secret",
		User: LDAPUserSettings{BaseDN: "ou=users,dc=example,dc=com", Filter: "(uid={{username}})",
			UsernameAttribute: "uid", EmailAttribute: "mail"},
		Teams: LDAPTeamSettings{BaseDN: "ou=groups,dc=example,dc=com", Filter: "(member={{member_dn}})",
			NameAttribute: "cn", Recursive: true},
	}}
}

func TestLDAPDomainValidationErrors(t *testing.T) {
	for _, tc := range []struct {
		name, field string
		change      func(*LDAPSettings)
	}{
		{"dn", "ldap.bind_dn", func(s *LDAPSettings) { s.BindDN = "invalid" }},
		{"attribute", "ldap.user.email_attribute", func(s *LDAPSettings) { s.User.EmailAttribute = "bad attribute" }},
		{"missing nested field", "ldap.user.base_dn", func(s *LDAPSettings) { s.User.BaseDN = "" }},
		{"unknown placeholder", "ldap.user.filter", func(s *LDAPSettings) { s.User.Filter = "(&(uid={{username}})(cn={{other}}))" }},
		{"invalid filter", "ldap.user.filter", func(s *LDAPSettings) { s.User.Filter = "(uid={{username}}" }},
		{"regex", "ldap.teams.match_regex", func(s *LDAPSettings) { s.Teams.MatchRegex = "[" }},
		{"regex target", "ldap.teams.regex_applies_to", func(s *LDAPSettings) {
			s.Teams.MatchRegex = ".*"
			s.Teams.RegexAppliesTo = "invalid"
		}},
		{"ca", "ldap.ca_certificate", func(s *LDAPSettings) { s.CACertificate = "not PEM" }},
		{"ca requires tls", "ldap.ca_certificate", func(s *LDAPSettings) { s.URL = "ldap://example.com"; s.CACertificate = "certificate" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			settings := validSettings()
			tc.change(&settings.LDAP)
			err := settings.Validate()
			validation, ok := errors.AsType[meta.EntityValidationError](err)
			require.True(t, ok, "expected domain validation error, got %v", err)
			require.NotEmpty(t, validation.FieldErrors)
			assert.Equal(t, tc.field, validation.FieldErrors[0].FieldName)
		})
	}
	assert.NoError(t, (Settings{}).Validate())
}

func TestLDAPSettingsValidation(t *testing.T) {
	settings := validSettings()
	assert.NoError(t, settings.Validate())

	settings.LDAP.URL = "ldap://user:password@ldap.example.com/path?x=1"
	assert.Error(t, settings.Validate())

	settings = validSettings()
	settings.LDAP.Teams.Filter = "(member={{unknown}})"
	assert.Error(t, settings.Validate())

	settings = validSettings()
	settings.LDAP.Teams.Filter = "(uid={{username}})"
	assert.Error(t, settings.Validate())
}

func TestLDAPFilterValidation(t *testing.T) {
	assert.Error(t, (LDAPUserSettings{}).validateFilter())
	assert.Error(t, (LDAPTeamSettings{}).validateFilter())
	assert.NoError(t, (LDAPUserSettings{Filter: "(uid={{username}})"}).validateFilter())
	assert.Error(t, (LDAPUserSettings{Filter: "(uid=constant)"}).validateFilter())
	assert.Error(t, (LDAPUserSettings{Filter: "(&(uid={{username}})(member={{member_dn}}))"}).validateFilter())
	assert.Error(t, (LDAPUserSettings{Filter: "(uid={{username}}"}).validateFilter())

	assert.NoError(t, (LDAPTeamSettings{Filter: "(uid={{username}})"}).validateFilter())
	assert.NoError(t, (LDAPTeamSettings{Filter: "(member={{member_dn}})", Recursive: true}).validateFilter())
	assert.Error(t, (LDAPTeamSettings{Filter: "(uid={{username}})", Recursive: true}).validateFilter())
	assert.Error(t, (LDAPTeamSettings{Filter: "(cn=constant)"}).validateFilter())
	assert.Error(t, (LDAPTeamSettings{Filter: "(&(uid={{username}})(cn={{unknown}}))"}).validateFilter())
	assert.Error(t, (LDAPTeamSettings{Filter: "(member={{member_dn}}"}).validateFilter())
}

func TestLDAPRequiredFieldsBeforeSyntax(t *testing.T) {
	settings := validSettings()
	settings.LDAP.User.Filter = ""
	settings.LDAP.Teams.Filter = ""
	settings.LDAP.URL = "invalid"
	err := settings.Validate()
	validation, ok := errors.AsType[meta.EntityValidationError](err)
	require.True(t, ok)
	assert.Equal(t, []meta.FieldError{
		meta.NewFieldError("ldap.user.filter", "field is required when LDAP is enabled"),
		meta.NewFieldError("ldap.teams.filter", "field is required when LDAP is enabled"),
	}, validation.FieldErrors)

	settings.LDAP.Enabled = false
	assert.NoError(t, settings.Validate())
	assert.Equal(t, "invalid", settings.LDAP.URL)
}

func TestLDAPFilterTemplates(t *testing.T) {
	for _, action := range []string{"{{username}}", "{{ username }}", "{{\tusername\n}}"} {
		s := LDAPUserSettings{Filter: "(uid=" + action + ")"}
		assert.NoError(t, s.validateFilter())
		filter, err := s.RenderFilter("a*)(uid=*)\\\x00{{member_dn}}")
		require.NoError(t, err)
		assert.Equal(t, `(uid=a\2a\29\28uid=\2a\29\5c\00{{member_dn}})`, filter)
	}
	s := LDAPTeamSettings{Filter: "(&(member={{ member_dn }})(uid={{ username }}))", Recursive: true}
	assert.NoError(t, s.validateFilter())
	filter, err := s.RenderFilter("alice", "cn=*(admin),dc=example")
	require.NoError(t, err)
	assert.Equal(t, `(&(member=cn=\2a\28admin\29,dc=example)(uid=alice))`, filter)

	for _, source := range []string{
		"(uid={{ username )", "(uid={{ unknown }})", "(uid={{ username 1 }})",
		"(uid={{ username }}", "(uid=constant)", "{{/* username */}}(uid=constant)",
	} {
		_, err := (LDAPUserSettings{Filter: source}).RenderFilter("alice")
		assert.Error(t, err, source)
	}
}
