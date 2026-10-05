package auth

import (
	"context"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	portsauth "github.com/amyasnikov/infrabuf/internal/ports/auth"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
)

var ErrInvalidCredentials = meta.NewAuthenticationError("invalid credentials")
var ErrUserNoTeams = meta.NewAuthenticationError("external user with no teams is not allowed to log in")

type AuthService struct {
	withUoW              withAuthUoW
	withUoWTX            withAuthUoW
	withIdentityProvider IdentityProviderFactory
}

func NewAuthService(withReadUoW, withWriteUoW withAuthUoW, withIDP IdentityProviderFactory) *AuthService {
	return &AuthService{
		withUoW:              withReadUoW,
		withUoWTX:            withWriteUoW,
		withIdentityProvider: withIDP,
	}
}

func (s *AuthService) Login(
	ctx context.Context,
	request LoginRequest,
) (sessionID string, resp LoginResponse, e error) {
	metaUser, err := s.passwordLogin(ctx, request)
	if err != nil {
		return "", LoginResponse{}, err
	}
	e = s.withUoWTX(ctx, func(uow AuthUoW) error {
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

func (s *AuthService) passwordLogin(ctx context.Context, request LoginRequest) (meta.WithMeta[user.User], error) {
	metaUser, err := s.getDBUser(ctx, request.Username)
	if err == nil {
		switch metaUser.Obj.IdentitySource {
		case user.IdentitySourceLocal:
			return s.loginLocal(metaUser, request.Password)
		case user.IdentitySourceLDAP:
			return s.loginIDPExisting(ctx, metaUser, request.Password)
		default:
			return meta.WithMeta[user.User]{}, fmt.Errorf("unknown identity source %s", metaUser.Obj.IdentitySource)
		}
	}
	if errors.Is(err, repository.ErrNotFound) {
		return s.loginIDPNewUser(ctx, request)
	}
	return meta.WithMeta[user.User]{}, err
}

func (s *AuthService) getDBUser(ctx context.Context, username string) (meta.WithMeta[user.User], error) {
	var metaUser meta.WithMeta[user.User]
	err := s.withUoW(ctx, func(uow AuthUoW) error {
		var e error
		metaUser, e = uow.UserRepo().GetByUsername(ctx, username)
		return e
	})
	return metaUser, err
}

func (s *AuthService) loginLocal(metaUser meta.WithMeta[user.User], password string) (meta.WithMeta[user.User], error) {
	if metaUser.Obj.CheckPassword(password) {
		return metaUser, nil
	}
	username := metaUser.Obj.Username
	slog.Info("auth failed", "username", username, "reason", "invalid password", "identity_source", "local")
	return meta.WithMeta[user.User]{}, ErrInvalidCredentials
}

func (s *AuthService) loginIDPExisting(
	ctx context.Context,
	metaUser meta.WithMeta[user.User],
	password string,
) (meta.WithMeta[user.User], error) {
	identity, err := s.getIdentity(ctx, metaUser.Obj.Username, password)
	if err != nil {
		return meta.WithMeta[user.User]{}, err
	}
	err = s.withUoWTX(ctx, func(uow AuthUoW) error {
		return syncExistinguser(ctx, &metaUser, identity, uow)
	})
	return metaUser, err
}

func (s *AuthService) loginIDPNewUser(ctx context.Context, request LoginRequest) (meta.WithMeta[user.User], error) {
	identity, err := s.getIdentity(ctx, request.Username, request.Password)
	if err != nil {
		return meta.WithMeta[user.User]{}, err
	}
	var metaUser meta.WithMeta[user.User]
	err = s.withUoWTX(ctx, func(uow AuthUoW) error {
		var e error
		metaUser, e = syncNewUser(ctx, identity, uow)
		return e
	})
	return metaUser, err

}

func (s *AuthService) getIdentity(ctx context.Context, username, password string) (portsauth.Identity, error) {
	var id portsauth.Identity
	e := s.withIdentityProvider(ctx, func(idp portsauth.IdentityProvider) error {
		var err error
		id, err = idp.AuthenticatePassword(ctx, username, password)
		if err != nil {
			logExternalError(err, username, idp.GetName())
			return ErrInvalidCredentials
		}
		return nil
	})
	if e != nil {
		return portsauth.Identity{}, e
	}
	if len(id.Groups) == 0 {
		// external user with no groups is not able to log in
		return portsauth.Identity{}, ErrUserNoTeams
	}
	return id, e
}

func logExternalError(err error, username, idpName string) {
	if errors.Is(err, portsauth.ErrUserNotFound) {
		slog.Info("auth failed", "identity_source", idpName, "username", username, "reason", "user not found")
	} else if errors.Is(err, portsauth.ErrAuthRejected) {
		slog.Info(
			"auth failed",
			"username", username,
			"reason", "invalid credentials",
			"identity_source", idpName,
		)
	} else {
		slog.Info(
			"auth failed",
			"identity_source", idpName,
			"username", username,
			"reason", "unexpected error",
			"detail", err.Error(),
		)
	}
}

func (s *AuthService) AuthenticateSession(ctx context.Context, sessionID string) (user.User, error) {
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

func (s *AuthService) AuthenticateToken(ctx context.Context, rawToken string) (user.User, error) {
	id, private, err := user.ParseApiToken(rawToken)
	if err != nil {
		return user.User{}, meta.NewAuthenticationError("invalid token")
	}
	var u user.User
	err = s.withUoW(ctx, func(uow AuthUoW) error {
		token, err := uow.ApiTokenRepo().GetByID(ctx, id)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return meta.NewAuthenticationError("invalid token")
			}
			return err
		}
		privateBytes, err := base64.RawURLEncoding.DecodeString(private)
		if err != nil {
			return meta.NewAuthenticationError("invalid token")
		}
		if subtle.ConstantTimeCompare(user.HashApiTokenPrivate(privateBytes), token.TokenHash) != 1 {
			return meta.NewAuthenticationError("invalid token")
		}
		if token.ExpiresAt != nil && time.Now().UTC().After(*token.ExpiresAt) {
			return meta.NewAuthenticationError("token expired")
		}
		metaUser, err := uow.UserRepo().GetByID(ctx, token.UserID)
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
