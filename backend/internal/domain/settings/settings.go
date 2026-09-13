package settings

import (
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"text/template"

	"github.com/go-ldap/ldap/v3"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

type TeamRegexAppliesTo string

var (
	TeamRegexAppliesToExternalID TeamRegexAppliesTo = "external_id"
	TeamRegexAppliesToFullName   TeamRegexAppliesTo = "full_name"
)

func (r TeamRegexAppliesTo) IsValid() bool {
	return r == TeamRegexAppliesToExternalID || r == TeamRegexAppliesToFullName
}

type Settings struct {
	LDAP LDAPSettings `json:"ldap"`
}

type LDAPSettings struct {
	Enabled       bool             `json:"enabled"`
	URL           string           `json:"url"`
	CACertificate string           `json:"ca_certificate,omitempty"`
	BindDN        string           `json:"bind_dn"`
	BindPassword  string           `json:"bind_password,omitempty"`
	User          LDAPUserSettings `json:"user"`
	Teams         LDAPTeamSettings `json:"teams"`
}

type LDAPUserSettings struct {
	BaseDN            string `json:"base_dn"`
	Filter            string `json:"filter"`
	UsernameAttribute string `json:"username_attribute"`
	EmailAttribute    string `json:"email_attribute"`
}

type LDAPTeamSettings struct {
	BaseDN         string             `json:"base_dn"`
	Filter         string             `json:"filter"`
	NameAttribute  string             `json:"name_attribute"`
	MatchRegex     string             `json:"match_regex"`
	RegexAppliesTo TeamRegexAppliesTo `json:"regex_applies_to"`
	Recursive      bool               `json:"recursive"`
}

var attributeRE = regexp.MustCompile(`^(?:[A-Za-z][A-Za-z0-9-]*|[0-9]+(?:\.[0-9]+)+)(?:;[A-Za-z0-9-]+)*$`)

func (s Settings) Validate() error {
	errs := meta.NewEntityValidationError("Settings")
	s.LDAP.validate(&errs)
	return errs.Err()
}

func (s LDAPSettings) validate(errs *meta.EntityValidationError) {
	if !s.Enabled {
		return
	}
	s.validateRequiredFields(errs)
	if errs.HasErrors() {
		return
	}
	errs.AddError(s.validateURL())
	errs.AddError(s.validateCA())
	errs.AddError(validateDN("ldap.bind_dn", s.BindDN))
	errs.AddError(validateDN("ldap.user.base_dn", s.User.BaseDN))
	errs.AddError(validateDN("ldap.teams.base_dn", s.Teams.BaseDN))
	errs.AddError(validateAttribute("ldap.user.username_attribute", s.User.UsernameAttribute))
	errs.AddError(validateAttribute("ldap.user.email_attribute", s.User.EmailAttribute))
	errs.AddError(validateAttribute("ldap.teams.name_attribute", s.Teams.NameAttribute))
	errs.AddError(s.User.validateFilter())
	errs.AddError(s.Teams.validateFilter())
	if _, err := regexp.Compile(s.Teams.MatchRegex); err != nil {
		errs.AddError(meta.NewFieldError("ldap.teams.match_regex", "invalid regular expression"))
	}
	if s.Teams.MatchRegex != "" && !s.Teams.RegexAppliesTo.IsValid() {
		msg := fmt.Sprintf(
			"The only available values are: %s or %s",
			TeamRegexAppliesToExternalID,
			TeamRegexAppliesToFullName,
		)
		errs.AddError(meta.NewFieldError("ldap.teams.regex_applies_to", msg))
	}
}

func validateDN(field, value string) error {
	if _, err := ldap.ParseDN(value); err != nil {
		return meta.NewFieldError(field, "invalid LDAP distinguished name")
	}
	return nil
}

func validateAttribute(field, value string) error {
	if !attributeRE.MatchString(value) {
		return meta.NewFieldError(field, "invalid LDAP attribute")
	}
	return nil
}

func (s LDAPSettings) validateRequiredFields(errs *meta.EntityValidationError) {
	for _, field := range []struct{ name, value string }{
		{"ldap.url", s.URL}, {"ldap.bind_dn", s.BindDN},
		{"ldap.bind_password", s.BindPassword},
		{"ldap.user.base_dn", s.User.BaseDN},
		{"ldap.user.filter", s.User.Filter},
		{"ldap.user.username_attribute", s.User.UsernameAttribute},
		{"ldap.user.email_attribute", s.User.EmailAttribute},
		{"ldap.teams.base_dn", s.Teams.BaseDN},
		{"ldap.teams.filter", s.Teams.Filter},
		{"ldap.teams.name_attribute", s.Teams.NameAttribute},
	} {
		if field.value == "" {
			errs.AddError(meta.NewFieldError(field.name, "field is required when LDAP is enabled"))
		}
	}
}

func (s LDAPSettings) validateURL() error {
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

func (s LDAPUserSettings) validateFilter() error {
	_, err := s.RenderFilter("sentinel")
	if err != nil {
		return meta.NewFieldError("ldap.user.filter", err.Error())
	}
	return nil
}

func (s LDAPTeamSettings) validateFilter() error {
	_, err := s.RenderFilter("sentinel", "cn=sentinel")
	if err != nil {
		return meta.NewFieldError("ldap.teams.filter", err.Error())
	}
	return nil
}

func (s LDAPUserSettings) RenderFilter(username string) (string, error) {
	used := false
	filter, err := renderLDAPFilter(s.Filter, template.FuncMap{
		"username": func() string { used = true; return ldap.EscapeFilter(username) },
	})
	if err == nil && !used {
		return "", fmt.Errorf("must contain {{username}}")
	}
	return filter, err
}

func (s LDAPTeamSettings) RenderFilter(username, memberDN string) (string, error) {
	usedUsername, usedMemberDN := false, false
	filter, err := renderLDAPFilter(s.Filter, template.FuncMap{
		"username":  func() string { usedUsername = true; return ldap.EscapeFilter(username) },
		"member_dn": func() string { usedMemberDN = true; return ldap.EscapeFilter(memberDN) },
	})
	if err == nil && s.Recursive && !usedMemberDN {
		return "", fmt.Errorf("recursive search requires {{member_dn}}")
	}
	if err == nil && !usedUsername && !usedMemberDN {
		return "", fmt.Errorf("must contain {{member_dn}} or {{username}}")
	}
	return filter, err
}

func renderLDAPFilter(source string, funcs template.FuncMap) (string, error) {
	tmpl, err := template.New("LDAP filter").Funcs(funcs).Option("missingkey=error").Parse(source)
	if err != nil {
		return "", fmt.Errorf("invalid LDAP filter template: %w", err)
	}
	var filter strings.Builder
	if err := tmpl.Execute(&filter, nil); err != nil {
		return "", fmt.Errorf("render LDAP filter template: %w", err)
	}
	if _, err := ldap.CompileFilter(filter.String()); err != nil {
		return "", fmt.Errorf("invalid LDAP search filter: %w", err)
	}
	return filter.String(), nil
}
