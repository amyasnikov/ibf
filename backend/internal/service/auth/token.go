package auth

import (
	"context"
	"time"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/internal/service"
)

type TokenUoW interface {
	service.BaseUoW
	UserRepo() repository.UserRepository
	ApiTokenRepo() repository.ApiTokenRepository
}

type withTokenUoW func(context.Context, func(TokenUoW) error) error

type TokenService struct {
	withUoW   withTokenUoW
	withUoWTX withTokenUoW
}

func NewTokenService(withReadUoW, withWriteUoW withTokenUoW) *TokenService {
	return &TokenService{
		withUoW:   withReadUoW,
		withUoWTX: withWriteUoW,
	}
}

func (s *TokenService) Create(
	ctx context.Context,
	caller user.User,
	name string,
	expiresAt *time.Time,
) (res ApiTokenCreateResponse, e error) {
	generated, err := user.GenerateApiToken(caller.ID, name, expiresAt)
	if err != nil {
		return res, err
	}
	e = s.withUoWTX(ctx, func(uow TokenUoW) error {
		if err := uow.ApiTokenRepo().Create(ctx, generated.Token); err != nil {
			return err
		}
		res = ApiTokenCreateResponse{
			ApiTokenDTO: mapApiTokenDTO(generated.Token),
			Token:       generated.Raw,
		}
		return nil
	})
	return res, e
}

func (s *TokenService) List(ctx context.Context, caller user.User) (res []ApiTokenDTO, e error) {
	e = s.withUoW(ctx, func(uow TokenUoW) error {
		var list []user.ApiToken
		var err error
		if caller.IsSuperuser {
			list, err = uow.ApiTokenRepo().ListAll(ctx)
		} else {
			list, err = uow.ApiTokenRepo().ListByUserID(ctx, caller.ID)
		}
		if err != nil {
			return err
		}
		res = make([]ApiTokenDTO, len(list))
		for i, t := range list {
			res[i] = mapApiTokenDTO(t)
		}
		return nil
	})
	return res, e
}

func (s *TokenService) Delete(ctx context.Context, caller user.User, id int64) error {
	return s.withUoWTX(ctx, func(uow TokenUoW) error {
		token, err := uow.ApiTokenRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if !caller.IsSuperuser && token.UserID != caller.ID {
			return meta.NewAuthorizationError("only the token owner or a superuser can delete this token")
		}
		return uow.ApiTokenRepo().Delete(ctx, id)
	})
}

func mapApiTokenDTO(t user.ApiToken) ApiTokenDTO {
	return ApiTokenDTO{
		ID:        t.ID,
		Name:      t.Name,
		ExpiresAt: t.ExpiresAt,
		CreatedAt: t.CreatedAt,
	}
}
