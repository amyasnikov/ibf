package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	portsauth "github.com/amyasnikov/iacinator/internal/ports/auth"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

var ErrInvalidCredentials = meta.NewAuthenticationError("invalid credentials")

type AuthService struct {
	withUoW              withAuthUoW
	withUoWTX            withAuthUoW
	withIdentityProvider withIdentityProvider
}

type IdentityProviderFactory func(context.Context, func(portsauth.IdentityProvider) error) error

func NewAuthService(
	withReadUoW, withWriteUoW withAuthUoW, providers ...IdentityProviderFactory,
) *AuthService {
	var provider withIdentityProvider
	if len(providers) > 0 {
		provider = withIdentityProvider(providers[0])
	}
	return &AuthService{
		withUoW: withReadUoW, withUoWTX: withWriteUoW, withIdentityProvider: provider,
	}
}

func (s *AuthService) Login(
	ctx context.Context,
	request LoginRequest,
) (sessionID string, resp LoginResponse, e error) {
	var existing meta.WithMeta[user.User]
	err := s.withUoW(ctx, func(uow AuthUoW) error {
		var e error
		existing, e = uow.UserRepo().GetByUsername(ctx, request.Username)
		return e
	})
	if err == nil && existing.Obj.IdentitySource == user.IdentitySourceLocal {
		if _, err = s.loginLocal(existing, request.Password); err != nil {
			return "", resp, err
		}
	} else if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return "", resp, err
	} else if err == nil && existing.Obj.IdentitySource != user.IdentitySourceLDAP {
		return "", resp, fmt.Errorf("unknown identity source %s", existing.Obj.IdentitySource)
	}
	var identity portsauth.Identity
	if err != nil || existing.Obj.IdentitySource == user.IdentitySourceLDAP {
		identity, err = s.getIdentity(ctx, request.Username, request.Password)
		if err != nil {
			return "", resp, err
		}
	}
	e = s.withUoWTX(ctx, func(uow AuthUoW) error {
		metaUser := existing
		var err error
		if identity.Source != "" {
			if existing.Obj.ID == 0 {
				metaUser, err = syncNewUser(ctx, identity, uow)
			} else {
				err = syncExistinguser(ctx, &metaUser, identity, uow)
			}
			if err != nil {
				return err
			}
		}
		session, err := user.NewSession(metaUser.Obj.ID, user.DefaultSessionTTL)
		if err != nil {
			return err
		}
		if err := uow.SessionRepo().Create(ctx, session); err != nil {
			return err
		}
		sessionID = session.ID
		resp = LoginResponse{UserDTO: mapUserDTO(metaUser)}
		return nil
	})
	return sessionID, resp, e
}

func (s *AuthService) loginLocal(metaUser meta.WithMeta[user.User], password string) (meta.WithMeta[user.User], error) {
	if metaUser.Obj.CheckPassword(password) {
		return metaUser, nil
	}
	username := metaUser.Obj.Username
	slog.Info("auth failed", "username", username, "reason", "invalid password", "identity_source", "local")
	return meta.WithMeta[user.User]{}, ErrInvalidCredentials
}

func (s *AuthService) getIdentity(ctx context.Context, username, password string) (portsauth.Identity, error) {
	if s.withIdentityProvider == nil {
		return portsauth.Identity{}, ErrInvalidCredentials
	}
	var id portsauth.Identity
	e := s.withIdentityProvider(ctx, func(idp portsauth.IdentityProvider) error {
		var err error
		id, err = idp.AuthenticatePassword(ctx, username, password)
		if errors.Is(err, portsauth.ErrUserNotFound) {
			slog.Info("auth failed", "username", username, "reason", "user not found", "identity_source", idp.GetName())
			return ErrInvalidCredentials
		}
		if errors.Is(err, portsauth.ErrAuthRejected) {
			slog.Info(
				"auth failed",
				"username",
				username,
				"reason",
				"invalid credentials",
				"identity_source",
				idp.GetName(),
			)
			return ErrInvalidCredentials
		}
		return err
	})
	if errors.Is(e, portsauth.ErrUserNotFound) || errors.Is(e, portsauth.ErrAuthRejected) {
		return portsauth.Identity{}, ErrInvalidCredentials
	}
	return id, e
}

func (s *AuthService) Authenticate(ctx context.Context, sessionID string) (user.User, error) {
	var u user.User
	err := s.withUoW(ctx, func(uow AuthUoW) error {
		session, err := uow.SessionRepo().GetByID(ctx, sessionID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return meta.NewAuthenticationError("invalid session")
			}
			return err
		}
		if session.IsExpired() {
			return meta.NewAuthenticationError("session expired")
		}
		metaUser, err := uow.UserRepo().GetByID(ctx, session.UserID)
		if err != nil {
			return err
		}
		u = metaUser.Obj
		return nil
	})
	return u, err
}

func (s *AuthService) Logout(ctx context.Context, sessionID string) error {
	return s.withUoWTX(ctx, func(uow AuthUoW) error {
		return uow.SessionRepo().Delete(ctx, sessionID)
	})
}
