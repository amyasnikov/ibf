package auth

import (
	"context"
	"encoding/json"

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

func (s *SettingsService) Patch(
	ctx context.Context, caller user.User, patch json.RawMessage,
) (result domainsettings.Settings, err error) {
	if authErr := s.authorizer.RequireSuperuser(ctx, caller); authErr != nil {
		return result, authErr
	}
	err = s.withWrite(ctx, func(uow AuthUoW) error {
		current, e := uow.SettingsRepo().Get(ctx)
		if e != nil {
			return e
		}
		merged, e := mergeSettings(current, patch)
		if e != nil {
			return e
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

func mergeSettings(current domainsettings.Settings, patch json.RawMessage) (domainsettings.Settings, error) {
	base, _ := json.Marshal(current)
	var dst, src map[string]any
	if err := json.Unmarshal(base, &dst); err != nil {
		return current, err
	}
	if err := json.Unmarshal(patch, &src); err != nil {
		return current, err
	}
	mergeMap(dst, src)
	merged, err := json.Marshal(dst)
	if err != nil {
		return current, err
	}
	var result domainsettings.Settings
	err = json.Unmarshal(merged, &result)
	return result, err
}

func mergeMap(dst, src map[string]any) {
	for key, value := range src {
		if child, ok := value.(map[string]any); ok {
			if existing, ok := dst[key].(map[string]any); ok {
				mergeMap(existing, child)
				continue
			}
		}
		dst[key] = value
	}
}
