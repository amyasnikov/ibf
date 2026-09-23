package auth

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
)

type UserService struct {
	withUoW    withUserUoW
	withUoWTX  withUserUoW
	authorizer superuserAuthorizer
}

func NewUserService(
	withReadUoW, withWriteUoW withUserUoW,
	authorizer superuserAuthorizer,
) *UserService {
	return &UserService{
		withUoW:    withReadUoW,
		withUoWTX:  withWriteUoW,
		authorizer: authorizer,
	}
}

func (s *UserService) Create(
	ctx context.Context,
	caller user.User,
	request UserCreateRequest,
) (res UserCreateResponse, e error) {
	if err := s.authorizer.RequireSuperuser(ctx, caller); err != nil {
		return res, err
	}
	e = s.withUoWTX(ctx, func(uow UserUoW) error {
		u := user.User{
			Username:       request.Username,
			Email:          request.Email,
			IsSuperuser:    request.IsSuperuser,
			IdentitySource: user.IdentitySourceLocal,
		}
		if err := u.SetPassword(request.Password); err != nil {
			return err
		}
		if err := u.Validate(); err != nil {
			return err
		}
		metaUser, err := uow.UserRepo().Create(ctx, u)
		if err != nil {
			return err
		}
		res = UserCreateResponse{
			ID:       metaUser.Obj.ID,
			Username: metaUser.Obj.Username,
		}
		return nil
	})
	return res, e
}

func (s *UserService) List(
	ctx context.Context,
	qset repository.QueryOptionSet,
) (res service.ListContainer[UserDTO], e error) {
	opts, err := qset.QueryOptions()
	if err != nil {
		return res, err
	}
	e = s.withUoW(ctx, func(uow UserUoW) error {
		count, err := uow.UserRepo().Count(ctx, opts...)
		if err != nil {
			return err
		}
		list, err := uow.UserRepo().GetList(ctx, opts...)
		if err != nil {
			return err
		}
		mapped := mapUserDTOs(list.Items)
		if len(mapped) > 0 {
			userIDs := make([]int64, len(mapped))
			for i := range mapped {
				userIDs[i] = mapped[i].ID
			}
			teamLinks, err := uow.TeamRepo().GetTeamLinksByUserIDs(ctx, userIDs)
			if err != nil {
				return err
			}
			for i := range mapped {
				mapped[i].Teams = teamLinks[mapped[i].ID]
			}
		}
		res = service.NewListContainer(count, list.Page, list.PageSize, mapped)
		return nil
	})
	return res, e
}

func (s *UserService) GetByID(ctx context.Context, id int64) (res UserDTO, e error) {
	e = s.withUoW(ctx, func(uow UserUoW) error {
		item, err := uow.UserRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		res = mapUserDTO(item)
		teamLinks, err := uow.TeamRepo().GetTeamLinksByUserIDs(ctx, []int64{id})
		if err != nil {
			return err
		}
		res.Teams = teamLinks[id]
		return nil
	})
	return res, e
}

func (s *UserService) Update(
	ctx context.Context,
	caller user.User,
	id int64,
	request UserUpdateRequest,
) error {
	return s.withUoWTX(ctx, func(uow UserUoW) error {
		metaUser, err := uow.UserRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireSuperuser(ctx, caller); err != nil && caller.ID != metaUser.Obj.ID {
			return err
		}

		changes := []repository.UserField{}
		u := metaUser.Obj

		if request.Email != nil {
			u.Email = *request.Email
			changes = append(changes, repository.UserFieldEmail)
		}
		if request.Password != nil {
			if err := u.SetPassword(*request.Password); err != nil {
				return err
			}
			changes = append(changes, repository.UserFieldPassword)
		}
		if request.IsSuperuser != nil {
			if err := s.authorizer.RequireSuperuser(ctx, caller); err != nil {
				return err
			}
			u.IsSuperuser = *request.IsSuperuser
			changes = append(changes, repository.UserFieldIsSuperuser)
		}
		if len(changes) == 0 {
			return meta.NewEntityValErrorGeneral("User", "no changes to update")
		}
		if err := u.Validate(); err != nil {
			return err
		}
		return uow.UserRepo().Update(ctx, u, changes...)
	})
}

func (s *UserService) Delete(ctx context.Context, caller user.User, id int64) error {
	if err := s.authorizer.RequireSuperuser(ctx, caller); err != nil {
		return err
	}
	return s.withUoWTX(ctx, func(uow UserUoW) error {
		return uow.UserRepo().Delete(ctx, id)
	})
}

func (s *UserService) DeletePreview(
	ctx context.Context,
	caller user.User,
	id int64,
) (res meta.DeletePreview, e error) {
	if err := s.authorizer.RequireSuperuser(ctx, caller); err != nil {
		return res, err
	}
	e = s.withUoW(ctx, func(uow UserUoW) error {
		item, err := uow.UserRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		res = meta.NewDeletePreview(
			meta.DeletePreviewTarget{
				Entity: meta.EntityTypeUser,
				ID:     item.Obj.ID,
				Name:   item.Obj.Username,
			},
			meta.DeletePreviewImpact{},
		)
		return nil
	})
	return res, e
}

func mapUserDTO(item meta.WithMeta[user.User]) UserDTO {
	return UserDTO{
		ID:             item.Obj.ID,
		Username:       item.Obj.Username,
		Email:          item.Obj.Email,
		IsSuperuser:    item.Obj.IsSuperuser,
		IdentitySource: string(item.Obj.IdentitySource),
		CreatedAt:      item.CreatedAt,
		UpdatedAt:      item.UpdatedAt,
	}
}

func mapUserDTOs(items []meta.WithMeta[user.User]) []UserDTO {
	res := make([]UserDTO, 0, len(items))
	for _, item := range items {
		res = append(res, mapUserDTO(item))
	}
	return res
}
