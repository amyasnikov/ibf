package settings

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainsettings "github.com/amyasnikov/infrabuf/internal/domain/settings"
)

func TestSettingsMerge(t *testing.T) {
	current := domainsettings.LDAPSettings{
		Enabled: true, URL: "ldaps://example.com", BindDN: "cn=service", BindPassword: "secret",
		User: domainsettings.LDAPUserSettings{
			BaseDN: "ou=users", Filter: "(uid={{username}})", UsernameAttribute: "uid", EmailAttribute: "mail",
		},
		Teams: domainsettings.LDAPTeamSettings{
			BaseDN: "ou=groups", Filter: "(member={{member_dn}})", NameAttribute: "cn",
			MatchRegex: "app-.*", RegexAppliesTo: domainsettings.TeamRegexAppliesToExternalID, Recursive: true,
		},
	}
	var request SettingsUpdateRequest
	require.NoError(t, json.Unmarshal([]byte(`{"ldap":{"enabled":false,"user":{"base_dn":"ou=people"},
		"teams":{"recursive":false,"match_regex":"","regex_applies_to":"full_name"}}}`), &request))
	merged := current
	mergeLDAPSettings(&merged, *request.LDAP)
	want := current
	want.Enabled = false
	want.User.BaseDN = "ou=people"
	want.Teams.Recursive = false
	want.Teams.MatchRegex = ""
	want.Teams.RegexAppliesTo = domainsettings.TeamRegexAppliesToFullName
	assert.Equal(t, want, merged)

	mergeLDAPSettings(&merged, LDAPSettingsUpdateRequest{})
	assert.Equal(t, want, merged)

	require.NoError(t, json.Unmarshal([]byte(`{"ldap":{"bind_password":""}}`), &request))
	mergeLDAPSettings(&merged, *request.LDAP)
	assert.Empty(t, merged.BindPassword)
	assert.Equal(t, "secret", current.BindPassword)

	response, err := json.Marshal(settingsDTO(domainsettings.Settings{LDAP: current}))
	require.NoError(t, err)
	full, err := json.Marshal(domainsettings.Settings{LDAP: current})
	require.NoError(t, err)
	var expected map[string]any
	require.NoError(t, json.Unmarshal(full, &expected))
	delete(expected["ldap"].(map[string]any), "bind_password")
	wantJSON, err := json.Marshal(expected)
	require.NoError(t, err)
	assert.JSONEq(t, string(wantJSON), string(response))
}
