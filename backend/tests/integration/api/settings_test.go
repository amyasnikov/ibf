//go:build integration

package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/amyasnikov/iacinator/internal/domain/settings"
)

func (s *AuthAPISuite) TestSettingsUpdate() {
	ctx := context.Background()
	s.CreateUser(ctx, "settings-admin", "settings-admin@example.com", "password123", true)
	client := s.LoginAs("settings-admin", "password123")
	defer func() {
		_, err := s.Pool.Exec(ctx, "UPDATE settings SET ldap = '{}'::jsonb")
		s.Require().NoError(err)
	}()
	input := settings.Settings{LDAP: settings.LDAPSettings{
		Enabled: true, URL: "ldaps://example.com", BindDN: "cn=service", BindPassword: "secret",
		User: settings.LDAPUserSettings{BaseDN: "ou=users", Filter: "(uid={{username}})",
			UsernameAttribute: "uid", EmailAttribute: "mail"},
		Teams: settings.LDAPTeamSettings{BaseDN: "ou=teams", Filter: "(member={{member_dn}})", NameAttribute: "cn",
			MatchRegex: ".*", RegexAppliesTo: settings.TeamRegexAppliesToExternalID},
	}}
	resp := s.PatchJSONWithClient(client, "/api/v1/settings", input)
	defer resp.Body.Close()
	s.Require().Equal(http.StatusOK, resp.StatusCode)

	resp = s.GetWithClient(client, "/api/v1/settings")
	defer resp.Body.Close()
	s.Require().Equal(http.StatusOK, resp.StatusCode)
	var result map[string]any
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&result))
	s.NotContains(result["ldap"], "bind_password")
	s.Equal(string(settings.TeamRegexAppliesToExternalID),
		result["ldap"].(map[string]any)["teams"].(map[string]any)["regex_applies_to"])

	input.LDAP.User.Filter = "(uid={{invalid}})"
	resp = s.PatchJSONWithClient(client, "/api/v1/settings", input)
	defer resp.Body.Close()
	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)

	input.LDAP.User.Filter = "(uid={{username}})"
	input.LDAP.BindPassword = ""
	resp = s.PatchJSONWithClient(client, "/api/v1/settings", input)
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	resp = s.PatchJSONWithClient(client, "/api/v1/settings", map[string]any{
		"ldap": map[string]any{"bind_password": ""},
	})
	defer resp.Body.Close()
	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)

	input.LDAP.Enabled = false
	input.LDAP.URL = strings.Repeat("a", 2049)
	resp = s.PatchJSONWithClient(client, "/api/v1/settings", input)
	defer resp.Body.Close()
	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	var validationError errorResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&validationError))
	s.Equal("validation", validationError.Category)
	s.Require().Len(validationError.Extra.FieldErrors, 1)
	s.Equal("ldap.url", validationError.Extra.FieldErrors[0].FieldName)

	resp = s.PatchJSONWithClient(client, "/api/v1/settings", map[string]any{
		"ldap": map[string]any{"user": map[string]any{"base_dn": "ou=people"}, "enabled": false},
	})
	defer resp.Body.Close()
	s.Require().Equal(http.StatusOK, resp.StatusCode)
	var stored []byte
	s.Require().NoError(s.Pool.QueryRow(ctx, "SELECT ldap FROM settings").Scan(&stored))
	var ldap settings.LDAPSettings
	s.Require().NoError(json.Unmarshal(stored, &ldap))
	s.False(ldap.Enabled)
	s.Equal("ou=people", ldap.User.BaseDN)
	s.Equal("(uid={{username}})", ldap.User.Filter)
	s.Equal("secret", ldap.BindPassword)
	s.Equal("ldaps://example.com", ldap.URL)
	s.Equal(settings.TeamRegexAppliesToExternalID, ldap.Teams.RegexAppliesTo)

	resp = s.PatchJSONWithClient(client, "/api/v1/settings", map[string]any{
		"ldap": map[string]any{"teams": map[string]any{"regex_applies_to": "full_name"}},
	})
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	resp = s.PatchJSONWithClient(client, "/api/v1/settings", map[string]any{"ldap": map[string]any{"enabled": true}})
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	resp = s.PatchJSONWithClient(client, "/api/v1/settings", map[string]any{})
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)
}

func (s *AuthAPISuite) TestSettingsUpdateRequiresSuperuser() {
	s.CreateUser(context.Background(), "settings-user", "settings-user@example.com", "password123", false)
	client := s.LoginAs("settings-user", "password123")
	resp := s.PatchJSONWithClient(client, "/api/v1/settings", settings.Settings{})
	defer resp.Body.Close()
	s.Equal(http.StatusForbidden, resp.StatusCode)
}
