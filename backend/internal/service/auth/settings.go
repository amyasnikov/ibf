package auth

import (
	"context"

	domainsettings "github.com/amyasnikov/iacinator/internal/domain/settings"
	"github.com/amyasnikov/iacinator/internal/domain/user"
)

type SettingsService struct {
	withRead, withWrite withAuthUoW
	authorizer          superuserAuthorizer
}

func NewSettingsService(read, write withAuthUoW, authorizer superuserAuthorizer) *SettingsService {
	return &SettingsService{withRead: read, withWrite: write, authorizer: authorizer}
}

func (s *SettingsService) Get(ctx context.Context, caller user.User) (result domainsettings.Settings, err error) {
	if authErr := s.authorizer.RequireSuperuser(ctx, caller); authErr != nil {
		return result, authErr
	}
	err = s.withRead(ctx, func(uow AuthUoW) error {
		var e error
		result, e = uow.SettingsRepo().Get(ctx)
		return e
	})
	return result.Redacted(), err
}

func (s *SettingsService) Update(
	ctx context.Context, caller user.User, settings domainsettings.Settings,
) (result domainsettings.Settings, err error) {
	if authErr := s.authorizer.RequireSuperuser(ctx, caller); authErr != nil {
		return result, authErr
	}
	err = s.withWrite(ctx, func(uow AuthUoW) error {
		current, readErr := uow.SettingsRepo().Get(ctx)
		if readErr != nil {
			return readErr
		}
		merged, mergeErr := current.Merge(settings)
		if mergeErr != nil {
			return mergeErr
		}
		if validationErr := merged.Validate(); validationErr != nil {
			return validationErr
		}
		if updateErr := uow.SettingsRepo().Update(ctx, merged); updateErr != nil {
			return updateErr
		}
		result = merged.Redacted()
		return nil
	})
	return result, err
}
