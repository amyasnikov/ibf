package settings

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

func TestSettingsMerge(t *testing.T) {
	current := validSettings()
	current.LDAP.Teams.MatchRegex = "app-.*"
	var update Settings
	require.NoError(t, json.Unmarshal([]byte(`{"ldap":{"enabled":false,"user":{"base_dn":"ou=people"},
		"teams":{"recursive":false,"match_regex":""}}}`), &update))
	merged, err := current.Merge(update)
	require.NoError(t, err)
	want := current
	want.LDAP.Enabled = false
	want.LDAP.User.BaseDN = "ou=people"
	want.LDAP.Teams.Recursive = false
	want.LDAP.Teams.MatchRegex = ""
	assert.Equal(t, want, merged)
	assert.Equal(t, "secret", current.LDAP.BindPassword)

	require.NoError(t, json.Unmarshal([]byte("{}"), &update))
	merged, err = current.Merge(update)
	require.NoError(t, err)
	assert.Equal(t, current, merged)

	require.NoError(t, json.Unmarshal([]byte(`{"ldap":{"bind_password":""}}`), &update))
	merged, err = current.Merge(update)
	require.NoError(t, err)
	assert.Empty(t, merged.LDAP.BindPassword)
	assert.Error(t, merged.Validate())
}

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

func TestSettingsRedactsBindPassword(t *testing.T) {
	settings := validSettings()
	assert.Empty(t, settings.Redacted().LDAP.BindPassword)
	assert.Equal(t, "secret", settings.LDAP.BindPassword)
}
