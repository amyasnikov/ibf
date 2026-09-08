package auth

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"

	domainsettings "github.com/amyasnikov/iacinator/internal/domain/settings"
)

func TestMergeSettingsKeepsOmittedNestedValues(t *testing.T) {
	current := domainsettings.Settings{LDAP: domainsettings.LDAPSettings{
		Enabled: true, URL: "ldaps://ldap.example.com", BindPassword: "secret",
		User: domainsettings.LDAPUserSettings{BaseDN: "dc=example,dc=com", Filter: "(uid={{username}})"},
	}}
	merged, err := mergeSettings(
		current,
		json.RawMessage(`{"ldap":{"user":{"base_dn":"ou=people,dc=example,dc=com"}}}`),
	)
	assert.NoError(t, err)
	assert.Equal(t, "ou=people,dc=example,dc=com", merged.LDAP.User.BaseDN)
	assert.Equal(t, "(uid={{username}})", merged.LDAP.User.Filter)
	assert.Equal(t, "secret", merged.LDAP.BindPassword)
}
