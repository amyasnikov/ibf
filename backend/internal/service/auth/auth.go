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
	idSyncer             identitySyncer
}

func NewAuthService(withReadUoW, withWriteUoW withAuthUoW) *AuthService {
	return &AuthService{
		withUoW:   withReadUoW,
		withUoWTX: withWriteUoW,
	}
}

func (s *AuthService) Login(
	ctx context.Context,
	request LoginRequest,
) (sessionID string, resp LoginResponse, e error) {
	e = s.withUoWTX(ctx, func(uow AuthUoW) error {
		metaUser, err := s.passwordLogin(ctx, request, uow)
		if err != nil {
			return err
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

func (s *AuthService) passwordLogin(
	ctx context.Context,
	request LoginRequest,
	uow AuthUoW,
) (meta.WithMeta[user.User], error) {
	metaUser, err := uow.UserRepo().GetByUsername(ctx, request.Username)
	if err == nil {
		switch metaUser.Obj.IdentitySource {
		case user.IdentitySourceLocal:
			return s.loginLocal(metaUser, request.Password)
		case user.IdentitySourceLDAP:
			return s.loginIDPExisting(ctx, metaUser, request.Password, uow)
		default:
			return meta.WithMeta[user.User]{}, fmt.Errorf("unknown identity source %s", metaUser.Obj.IdentitySource)
		}
	}
	if errors.Is(err, repository.ErrNotFound) {
		return s.loginIDPNewUser(ctx, request, uow)
	}
	return meta.WithMeta[user.User]{}, err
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
	uow AuthUoW,
) (meta.WithMeta[user.User], error) {
	identity, err := s.getIdentity(ctx, metaUser.Obj.Username, password)
	if err != nil {
		return meta.WithMeta[user.User]{}, err
	}
	if err := s.idSyncer.UpdateUser(ctx, &metaUser, identity, uow); err != nil {
		return meta.WithMeta[user.User]{}, err
	}
	return metaUser, nil
}

func (s *AuthService) loginIDPNewUser(
	ctx context.Context,
	request LoginRequest,
	uow AuthUoW,
) (meta.WithMeta[user.User], error) {
	identity, err := s.getIdentity(ctx, request.Username, request.Password)
	if err != nil {
		return meta.WithMeta[user.User]{}, err
	}
	return s.idSyncer.CreateUser(ctx, identity, uow)

}

func (s *AuthService) getIdentity(ctx context.Context, username, password string) (portsauth.Identity, error) {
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
