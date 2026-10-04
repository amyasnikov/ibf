package settings

import domainsettings "github.com/amyasnikov/infrabuf/internal/domain/settings"

type SettingsDTO struct {
	LDAP LDAPSettingsDTO `json:"ldap"`
}

type LDAPSettingsDTO struct {
	Enabled       bool                `json:"enabled"`
	URL           string              `json:"url"`
	CACertificate string              `json:"ca_certificate,omitempty"`
	BindDN        string              `json:"bind_dn"`
	User          LDAPUserSettingsDTO `json:"user"`
	Teams         LDAPTeamSettingsDTO `json:"teams"`
}

type LDAPUserSettingsDTO struct {
	BaseDN            string `json:"base_dn"`
	Filter            string `json:"filter"`
	UsernameAttribute string `json:"username_attribute"`
	EmailAttribute    string `json:"email_attribute"`
}

type LDAPTeamSettingsDTO struct {
	BaseDN         string                            `json:"base_dn"`
	Filter         string                            `json:"filter"`
	NameAttribute  string                            `json:"name_attribute"`
	MatchRegex     string                            `json:"match_regex"`
	RegexAppliesTo domainsettings.TeamRegexAppliesTo `json:"regex_applies_to"`
	Recursive      bool                              `json:"recursive"`
}

type SettingsUpdateRequest struct {
	LDAP *LDAPSettingsUpdateRequest `json:"ldap"`
}

type LDAPSettingsUpdateRequest struct {
	Enabled       *bool                          `json:"enabled"`
	URL           *string                        `json:"url" binding:"omitempty,max=2048"`
	CACertificate *string                        `json:"ca_certificate,omitempty" binding:"omitempty,max=65536"`
	BindDN        *string                        `json:"bind_dn" binding:"omitempty,max=2048"`
	BindPassword  *string                        `json:"bind_password,omitempty" binding:"omitempty,max=4096"`
	User          *LDAPUserSettingsUpdateRequest `json:"user"`
	Teams         *LDAPTeamSettingsUpdateRequest `json:"teams"`
}

type LDAPUserSettingsUpdateRequest struct {
	BaseDN            *string `json:"base_dn" binding:"omitempty,max=2048"`
	Filter            *string `json:"filter" binding:"omitempty,max=4096"`
	UsernameAttribute *string `json:"username_attribute" binding:"omitempty,max=255"`
	EmailAttribute    *string `json:"email_attribute" binding:"omitempty,max=255"`
}

type LDAPTeamSettingsUpdateRequest struct {
	BaseDN         *string                            `json:"base_dn" binding:"omitempty,max=2048"`
	Filter         *string                            `json:"filter" binding:"omitempty,max=4096"`
	NameAttribute  *string                            `json:"name_attribute" binding:"omitempty,max=255"`
	MatchRegex     *string                            `json:"match_regex" binding:"omitempty,max=4096"`
	RegexAppliesTo *domainsettings.TeamRegexAppliesTo `json:"regex_applies_to"`
	Recursive      *bool                              `json:"recursive"`
}
