package auth

import (
	"context"
	"errors"
	"time"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/internal/service"
)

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
	if caller.AuthMethod != user.AuthMethodSession {
		return res, meta.NewAuthorizationError("API tokens can only be created with a session")
	}
	token := user.ApiToken{Name: name, User: caller.AsLink(), ExpiresAt: expiresAt}
	if err := token.Validate(); err != nil {
		return res, err
	}
	e = s.withUoWTX(ctx, func(uow TokenUoW) error {
		for attempt := 0; attempt <= 3; attempt++ {
			generated := user.GenerateToken()
			token.ID = generated.ID
			token.TokenHash = generated.Hash()
			token.CreatedAt = time.Now().UTC()
			err := uow.ApiTokenRepo().Create(ctx, token)
			if errors.Is(err, repository.ErrApiTokenIDCollision) {
				continue
			}
			if err != nil {
				return err
			}
			res = ApiTokenCreateResponse{ApiTokenDTO: mapApiTokenDTO(token), Token: generated.RawToken()}
			return nil
		}
		return repository.ErrApiTokenIDCollision
	})
	return res, e
}

func (s *TokenService) List(
	ctx context.Context,
	caller user.User,
	qset repository.QueryOptionSet,
) (res service.ListContainer[ApiTokenDTO], e error) {
	opts, err := qset.QueryOptions()
	if err != nil {
		return res, err
	}
	if !caller.IsSuperuser {
		opts = append(opts, repository.WithEqFilter("user_id", caller.ID))
	}
	e = s.withUoW(ctx, func(uow TokenUoW) error {
		count, err := uow.ApiTokenRepo().Count(ctx, opts...)
		if err != nil {
			return err
		}
		list, err := uow.ApiTokenRepo().GetList(ctx, opts...)
		if err != nil {
			return err
		}
		items := make([]ApiTokenDTO, len(list.Items))
		for i, token := range list.Items {
			items[i] = mapApiTokenDTO(token)
		}
		res = service.NewListContainer(count, list.Page, list.PageSize, items)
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
		if !caller.IsSuperuser && token.User.ID != caller.ID {
			return meta.NewAuthorizationError("only the token owner or a superuser can delete this token")
		}
		return uow.ApiTokenRepo().Delete(ctx, id)
	})
}

func mapApiTokenDTO(t user.ApiToken) ApiTokenDTO {
	return ApiTokenDTO{
		ID:        t.ID,
		Name:      t.Name,
		User:      t.User,
		ExpiresAt: t.ExpiresAt,
		CreatedAt: t.CreatedAt,
	}
}
