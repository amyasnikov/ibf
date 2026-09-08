package settings

import (
	"crypto/x509"
	"encoding/pem"
	"net/url"
	"regexp"
	"strings"

	"github.com/go-ldap/ldap/v3"
	"github.com/go-playground/validator/v10"
)

type Settings struct {
	LDAP LDAPSettings `json:"ldap"`
}

type LDAPSettings struct {
	Enabled       bool             `json:"enabled"`
	URL           string           `json:"url" validate:"required_if=Enabled true,max=2048,ldap_url"`
	CACertificate string           `json:"ca_certificate,omitempty" validate:"omitempty,max=65536,ldap_ca"`
	BindDN        string           `json:"bind_dn" validate:"required_if=Enabled true,max=2048,ldap_dn"`
	BindPassword  string           `json:"bind_password,omitempty" validate:"required_if=Enabled true,max=4096"`
	User          LDAPUserSettings `json:"user"`
	Teams         LDAPTeamSettings `json:"teams"`
}

type LDAPUserSettings struct {
	BaseDN            string `json:"base_dn" validate:"omitempty,max=2048,ldap_dn"`
	Filter            string `json:"filter" validate:"omitempty,max=4096,ldap_user_filter"`
	UsernameAttribute string `json:"username_attribute" validate:"omitempty,max=255,ldap_attribute"`
	EmailAttribute    string `json:"email_attribute" validate:"omitempty,max=255,ldap_attribute"`
}

type LDAPTeamSettings struct {
	BaseDN        string `json:"base_dn" validate:"omitempty,max=2048,ldap_dn"`
	Filter        string `json:"filter" validate:"omitempty,max=4096,ldap_team_filter"`
	NameAttribute string `json:"name_attribute" validate:"omitempty,max=255,ldap_attribute"`
	MatchRegex    string `json:"match_regex" validate:"omitempty,max=4096,go_regexp"`
	Recursive     bool   `json:"recursive"`
}

var attributeRE = regexp.MustCompile(`^(?:[A-Za-z][A-Za-z0-9-]*|[0-9]+(?:\.[0-9]+)+)(?:;[A-Za-z0-9-]+)*$`)

func NewValidator() *validator.Validate {
	v := validator.New()
	_ = v.RegisterValidation("ldap_url", validURL)
	_ = v.RegisterValidation(
		"ldap_dn",
		func(fl validator.FieldLevel) bool { _, err := ldap.ParseDN(fl.Field().String()); return err == nil },
	)
	_ = v.RegisterValidation("ldap_ca", validCA)
	_ = v.RegisterValidation(
		"ldap_attribute",
		func(fl validator.FieldLevel) bool { return attributeRE.MatchString(fl.Field().String()) },
	)
	_ = v.RegisterValidation(
		"ldap_user_filter",
		func(fl validator.FieldLevel) bool { return validFilter(fl.Field().String(), true, false) },
	)
	_ = v.RegisterValidation(
		"ldap_team_filter",
		func(fl validator.FieldLevel) bool { return validFilter(fl.Field().String(), false, false) },
	)
	_ = v.RegisterValidation(
		"go_regexp",
		func(fl validator.FieldLevel) bool { _, err := regexp.Compile(fl.Field().String()); return err == nil },
	)
	v.RegisterStructValidation(validateLDAP, LDAPSettings{})
	return v
}

func validateLDAP(sl validator.StructLevel) {
	s := sl.Current().Interface().(LDAPSettings)
	if !s.Enabled {
		return
	}
	required := map[string]string{"User.BaseDN": s.User.BaseDN, "User.Filter": s.User.Filter,
		"User.UsernameAttribute": s.User.UsernameAttribute, "User.EmailAttribute": s.User.EmailAttribute,
		"Teams.BaseDN": s.Teams.BaseDN, "Teams.Filter": s.Teams.Filter, "Teams.NameAttribute": s.Teams.NameAttribute}
	for field, value := range required {
		if value == "" {
			sl.ReportError(value, field, field, "required", "")
		}
	}
	if s.CACertificate != "" && !strings.HasPrefix(s.URL, "ldaps://") {
		sl.ReportError(s.CACertificate, "CACertificate", "ca_certificate", "ldaps", "")
	}
	if s.Teams.Recursive && !strings.Contains(s.Teams.Filter, "{{member_dn}}") {
		sl.ReportError(s.Teams.Filter, "Teams.Filter", "filter", "member_dn", "")
	}
}

func validURL(fl validator.FieldLevel) bool {
	u, err := url.Parse(fl.Field().String())
	return err == nil && (u.Scheme == "ldap" || u.Scheme == "ldaps") && u.Host != "" && u.User == nil && u.Path == "" &&
		u.RawQuery == "" &&
		u.Fragment == ""
}

func validCA(fl validator.FieldLevel) bool {
	rest := []byte(fl.Field().String())
	found := false
	for len(rest) > 0 {
		block, next := pem.Decode(rest)
		if block == nil {
			return false
		}
		rest = next
		if block.Type != "CERTIFICATE" {
			return false
		}
		if _, err := x509.ParseCertificate(block.Bytes); err != nil {
			return false
		}
		found = true
	}
	return found
}

func validFilter(filter string, user, recursive bool) bool {
	if user && !strings.Contains(filter, "{{username}}") {
		return false
	}
	if !user && !strings.Contains(filter, "{{username}}") && !strings.Contains(filter, "{{member_dn}}") {
		return false
	}
	if recursive && !strings.Contains(filter, "{{member_dn}}") {
		return false
	}
	replaced := strings.ReplaceAll(
		strings.ReplaceAll(filter, "{{username}}", "sentinel"),
		"{{member_dn}}",
		"cn=sentinel",
	)
	if strings.Contains(replaced, "{{") || strings.Contains(replaced, "}}") {
		return false
	}
	_, err := ldap.CompileFilter(replaced)
	return err == nil
}

func (s Settings) Validate() error { return NewValidator().Struct(s) }

func (s Settings) Redacted() Settings { s.LDAP.BindPassword = ""; return s }
