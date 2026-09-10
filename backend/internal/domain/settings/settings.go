package settings

import (
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net/url"
	"regexp"
	"strings"

	"github.com/go-ldap/ldap/v3"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

type Settings struct {
	LDAP  LDAPSettings `json:"ldap"`
	patch json.RawMessage
}

type LDAPSettings struct {
	Enabled       bool             `json:"enabled"`
	URL           string           `json:"url" binding:"omitempty,max=2048"`
	CACertificate string           `json:"ca_certificate,omitempty" binding:"omitempty,max=65536"`
	BindDN        string           `json:"bind_dn" binding:"omitempty,max=2048"`
	BindPassword  string           `json:"bind_password,omitempty" binding:"omitempty,max=4096"`
	User          LDAPUserSettings `json:"user"`
	Teams         LDAPTeamSettings `json:"teams"`
}

type LDAPUserSettings struct {
	BaseDN            string `json:"base_dn" binding:"omitempty,max=2048"`
	Filter            string `json:"filter" binding:"omitempty,max=4096"`
	UsernameAttribute string `json:"username_attribute" binding:"omitempty,max=255"`
	EmailAttribute    string `json:"email_attribute" binding:"omitempty,max=255"`
}

type LDAPTeamSettings struct {
	BaseDN        string `json:"base_dn" binding:"omitempty,max=2048"`
	Filter        string `json:"filter" binding:"omitempty,max=4096"`
	NameAttribute string `json:"name_attribute" binding:"omitempty,max=255"`
	MatchRegex    string `json:"match_regex" binding:"omitempty,max=4096"`
	Recursive     bool   `json:"recursive"`
}

var attributeRE = regexp.MustCompile(`^(?:[A-Za-z][A-Za-z0-9-]*|[0-9]+(?:\.[0-9]+)+)(?:;[A-Za-z0-9-]+)*$`)

// UnmarshalJSON remembers field presence so Merge distinguishes omitted fields
// from explicit false and empty-string updates.
func (s *Settings) UnmarshalJSON(data []byte) error {
	type plain Settings
	var decoded plain
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	*s = Settings(decoded)
	s.patch = append(json.RawMessage(nil), data...)
	return nil
}

// Merge applies supplied fields recursively. JSON decoding into the existing
// value preserves omitted nested fields, including the write-only password.
func (s Settings) Merge(update Settings) (Settings, error) {
	data := update.patch
	if data == nil {
		var err error
		data, err = json.Marshal(update)
		if err != nil {
			return Settings{}, err
		}
	}
	type plain Settings
	merged := plain(s)
	merged.patch = nil
	if err := json.Unmarshal(data, &merged); err != nil {
		return Settings{}, err
	}
	return Settings(merged), nil
}

func (s Settings) Validate() error {
	errs := meta.NewEntityValidationError("Settings")
	s.LDAP.validate(&errs)
	return errs.Err()
}

func (s LDAPSettings) validate(errs *meta.EntityValidationError) {
	errs.AddError(s.validateURL())
	errs.AddError(s.validateCA())
	for _, field := range []struct{ name, value string }{
		{"ldap.bind_dn", s.BindDN}, {"ldap.user.base_dn", s.User.BaseDN}, {"ldap.teams.base_dn", s.Teams.BaseDN},
	} {
		if field.value != "" {
			if _, err := ldap.ParseDN(field.value); err != nil {
				errs.AddError(meta.NewFieldError(field.name, "invalid LDAP distinguished name"))
			}
		}
	}
	for _, field := range []struct{ name, value string }{
		{"ldap.user.username_attribute", s.User.UsernameAttribute},
		{"ldap.user.email_attribute", s.User.EmailAttribute}, {"ldap.teams.name_attribute", s.Teams.NameAttribute},
	} {
		if field.value != "" && !attributeRE.MatchString(field.value) {
			errs.AddError(meta.NewFieldError(field.name, "invalid LDAP attribute"))
		}
	}
	errs.AddError(validateFilter("ldap.user.filter", s.User.Filter, true, false))
	errs.AddError(validateFilter("ldap.teams.filter", s.Teams.Filter, false, s.Teams.Recursive))
	if _, err := regexp.Compile(s.Teams.MatchRegex); err != nil {
		errs.AddError(meta.NewFieldError("ldap.teams.match_regex", "invalid regular expression"))
	}
	if s.Enabled {
		s.validateRequiredFields(errs)
	}
}

func (s LDAPSettings) validateRequiredFields(errs *meta.EntityValidationError) {
	for _, field := range []struct{ name, value string }{
		{"ldap.url", s.URL}, {"ldap.bind_dn", s.BindDN}, {"ldap.bind_password", s.BindPassword},
		{"ldap.user.base_dn", s.User.BaseDN}, {"ldap.user.filter", s.User.Filter},
		{"ldap.user.username_attribute", s.User.UsernameAttribute}, {"ldap.user.email_attribute", s.User.EmailAttribute},
		{"ldap.teams.base_dn", s.Teams.BaseDN}, {"ldap.teams.filter", s.Teams.Filter},
		{"ldap.teams.name_attribute", s.Teams.NameAttribute},
	} {
		if field.value == "" {
			errs.AddError(meta.NewFieldError(field.name, "field is required when LDAP is enabled"))
		}
	}
}

func (s LDAPSettings) validateURL() error {
	if s.URL == "" {
		return nil
	}
	u, err := url.Parse(s.URL)
	if err != nil || (u.Scheme != "ldap" && u.Scheme != "ldaps") || u.Hostname() == "" ||
		u.User != nil || u.Path != "" || u.ForceQuery || u.RawQuery != "" || u.Fragment != "" {
		return meta.NewFieldError(
			"ldap.url",
			"must be an ldap:// or ldaps:// host without credentials, path, query or fragment",
		)
	}
	return nil
}

func (s LDAPSettings) validateCA() error {
	if s.CACertificate == "" {
		return nil
	}
	if !strings.HasPrefix(s.URL, "ldaps://") {
		return meta.NewFieldError("ldap.ca_certificate", "custom CA requires ldaps://")
	}
	rest := []byte(strings.TrimSpace(s.CACertificate))
	if len(rest) == 0 {
		return meta.NewFieldError("ldap.ca_certificate", "must contain X.509 PEM certificates")
	}
	for len(rest) > 0 {
		block, next := pem.Decode(rest)
		if block == nil || block.Type != "CERTIFICATE" {
			return meta.NewFieldError("ldap.ca_certificate", "must contain X.509 PEM certificates")
		}
		if _, err := x509.ParseCertificate(block.Bytes); err != nil {
			return meta.NewFieldError("ldap.ca_certificate", "invalid X.509 certificate")
		}
		rest = []byte(strings.TrimSpace(string(next)))
	}
	return nil
}

func validateFilter(field, filter string, user, recursive bool) error {
	if filter == "" {
		return nil
	}
	if user && !strings.Contains(filter, "{{username}}") {
		return meta.NewFieldError(field, "must contain {{username}}")
	}
	if recursive && !strings.Contains(filter, "{{member_dn}}") {
		return meta.NewFieldError(field, "recursive search requires {{member_dn}}")
	}
	if !user && !strings.Contains(filter, "{{username}}") && !strings.Contains(filter, "{{member_dn}}") {
		return meta.NewFieldError(field, "must contain {{member_dn}} or {{username}}")
	}
	filter = strings.ReplaceAll(filter, "{{username}}", ldap.EscapeFilter("sentinel"))
	if !user {
		filter = strings.ReplaceAll(filter, "{{member_dn}}", ldap.EscapeFilter("cn=sentinel"))
	}
	if strings.Contains(filter, "{{") || strings.Contains(filter, "}}") {
		return meta.NewFieldError(field, "unknown LDAP filter placeholder")
	}
	if _, err := ldap.CompileFilter(filter); err != nil {
		return meta.NewFieldError(field, "invalid LDAP search filter")
	}
	return nil
}

func (s Settings) Redacted() Settings {
	s.LDAP.BindPassword = ""
	s.patch = nil
	return s
}
