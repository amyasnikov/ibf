package settings

import (
	"testing"

	"github.com/stretchr/testify/assert"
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
