package auth

import (
	"context"
	"errors"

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
	tokenReq ApiTokenCreateRequest,
) (res ApiTokenCreateResponse, e error) {
	if caller.IsTokenAuth() {
		return res, meta.NewAuthorizationError("API tokens cannot be created with API token authentication")
	}
	if tokenReq.UserID != nil && !caller.IsSuperuser && tokenReq.UserID != &caller.ID {
		return res, meta.NewAuthorizationError(
			"creation of API Tokens for another user is restricted to superusers only",
		)
	}
	if tokenReq.UserID == nil {
		tokenReq.UserID = &caller.ID
	}
	token := user.ApiToken{
		Name:      tokenReq.Name,
		User:      meta.Link{ID: *tokenReq.UserID},
		ExpiresAt: tokenReq.ExpiresAt,
		Grants: user.TokenGrants{
			Write:     tokenReq.AllowWrite,
			Workflows: tokenReq.AllowWorkflows,
			Apply:     tokenReq.AllowApply,
		},
	}
	if err := token.Validate(); err != nil {
		return res, err
	}
	e = s.withUoWTX(ctx, func(uow TokenUoW) error {
		for attempt := 0; attempt <= 3; attempt++ {
			generated := user.GenerateToken()
			token.SetNew(generated)
			err := uow.ApiTokenRepo().Create(ctx, token)
			if errors.Is(err, repository.ErrIDCollision) {
				continue
			}
			if err != nil {
				return err
			}
			res = ApiTokenCreateResponse{ApiTokenDTO: mapApiTokenDTO(token), Token: generated.RawToken()}
			return nil
		}
		return repository.ErrIDCollision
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

func (s *TokenService) GetByID(ctx context.Context, caller user.User, id int64) (res ApiTokenDTO, e error) {
	e = s.withUoW(ctx, func(uow TokenUoW) error {
		token, err := uow.ApiTokenRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if !caller.IsSuperuser && token.User.ID != caller.ID {
			return meta.NewAuthorizationError("only the token owner or a superuser can view this token")
		}
		res = mapApiTokenDTO(token)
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
		ID:             t.ID,
		Name:           t.Name,
		User:           t.User,
		AllowWrite:     t.Grants.Write,
		AllowWorkflows: t.Grants.Workflows,
		AllowApply:     t.Grants.Apply,
		ExpiresAt:      t.ExpiresAt,
		CreatedAt:      t.CreatedAt,
	}
}
