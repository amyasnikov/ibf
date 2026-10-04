package settings

import (
	"context"

	domainsettings "github.com/amyasnikov/infrabuf/internal/domain/settings"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
)

type SettingsService struct {
	withUoW, withUoWTX withSettingsUoW
	authorizer         superuserAuthorizer
}

func NewSettingsService(read, write withSettingsUoW, authorizer superuserAuthorizer) *SettingsService {
	return &SettingsService{withUoW: read, withUoWTX: write, authorizer: authorizer}
}

func (s *SettingsService) Get(ctx context.Context, caller user.User) (result SettingsDTO, err error) {
	if authErr := s.authorizer.RequireSuperuser(ctx, caller); authErr != nil {
		return result, authErr
	}
	err = s.withUoW(ctx, func(uow SettingsUoW) error {
		current, e := uow.SettingsRepo().Get(ctx)
		if e != nil {
			return e
		}
		result = settingsDTO(current)
		return nil
	})
	return result, err
}

func (s *SettingsService) Update(ctx context.Context, caller user.User, request SettingsUpdateRequest) (err error) {
	if authErr := s.authorizer.RequireSuperuser(ctx, caller); authErr != nil {
		return authErr
	}
	return s.withUoWTX(ctx, func(uow SettingsUoW) error {
		current, readErr := uow.SettingsRepo().Get(ctx)
		if readErr != nil {
			return readErr
		}
		if request.LDAP != nil {
			mergeLDAPSettings(&current.LDAP, *request.LDAP)
		}
		if validationErr := current.Validate(); validationErr != nil {
			return validationErr
		}
		if updateErr := uow.SettingsRepo().Update(ctx, current); updateErr != nil {
			return updateErr
		}
		return nil
	})
}

func mergeLDAPSettings(current *domainsettings.LDAPSettings, request LDAPSettingsUpdateRequest) {
	if request.Enabled != nil {
		current.Enabled = *request.Enabled
	}
	if request.URL != nil {
		current.URL = *request.URL
	}
	if request.CACertificate != nil {
		current.CACertificate = *request.CACertificate
	}
	if request.BindDN != nil {
		current.BindDN = *request.BindDN
	}
	if request.BindPassword != nil {
		current.BindPassword = *request.BindPassword
	}
	if request.User != nil {
		mergeLDAPUserSettings(&current.User, *request.User)
	}
	if request.Teams != nil {
		mergeLDAPTeamSettings(&current.Teams, *request.Teams)
	}
}

func mergeLDAPUserSettings(current *domainsettings.LDAPUserSettings, request LDAPUserSettingsUpdateRequest) {
	if request.BaseDN != nil {
		current.BaseDN = *request.BaseDN
	}
	if request.Filter != nil {
		current.Filter = *request.Filter
	}
	if request.UsernameAttribute != nil {
		current.UsernameAttribute = *request.UsernameAttribute
	}
	if request.EmailAttribute != nil {
		current.EmailAttribute = *request.EmailAttribute
	}
}

func mergeLDAPTeamSettings(current *domainsettings.LDAPTeamSettings, request LDAPTeamSettingsUpdateRequest) {
	if request.BaseDN != nil {
		current.BaseDN = *request.BaseDN
	}
	if request.Filter != nil {
		current.Filter = *request.Filter
	}
	if request.NameAttribute != nil {
		current.NameAttribute = *request.NameAttribute
	}
	if request.MatchRegex != nil {
		current.MatchRegex = *request.MatchRegex
	}
	if request.RegexAppliesTo != nil {
		current.RegexAppliesTo = *request.RegexAppliesTo
	}
	if request.Recursive != nil {
		current.Recursive = *request.Recursive
	}
}

func settingsDTO(current domainsettings.Settings) SettingsDTO {
	return SettingsDTO{
		LDAP: LDAPSettingsDTO{
			Enabled:       current.LDAP.Enabled,
			URL:           current.LDAP.URL,
			CACertificate: current.LDAP.CACertificate,
			BindDN:        current.LDAP.BindDN,
			User: LDAPUserSettingsDTO{
				BaseDN:            current.LDAP.User.BaseDN,
				Filter:            current.LDAP.User.Filter,
				UsernameAttribute: current.LDAP.User.UsernameAttribute,
				EmailAttribute:    current.LDAP.User.EmailAttribute,
			},
			Teams: LDAPTeamSettingsDTO{
				BaseDN:         current.LDAP.Teams.BaseDN,
				Filter:         current.LDAP.Teams.Filter,
				NameAttribute:  current.LDAP.Teams.NameAttribute,
				MatchRegex:     current.LDAP.Teams.MatchRegex,
				RegexAppliesTo: current.LDAP.Teams.RegexAppliesTo,
				Recursive:      current.LDAP.Teams.Recursive,
			},
		},
	}
}
