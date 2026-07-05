package auth

import (
	"context"
	"errors"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

var ErrInvalidCredentials = meta.NewAuthenticationError("invalid credentials")

type AuthService struct {
	withUoW   withAuthUoWFunc
	withUoWTX withAuthUoWFunc
}

func NewAuthService(withReadUoW, withWriteUoW withAuthUoWFunc) *AuthService {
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
		metaUser, err := uow.UserRepo().GetByUsername(ctx, request.Username)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return ErrInvalidCredentials
			}
			return err
		}
		if !metaUser.Obj.CheckPassword(request.Password) {
			return ErrInvalidCredentials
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
