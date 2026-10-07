package auth

import (
	"context"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/team"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/internal/service"
	"github.com/amyasnikov/infrabuf/internal/utils"
)

type TeamService struct {
	withUoW    withTeamUoW
	withUoWTX  withTeamUoW
	authorizer superuserAuthorizer
}

func NewTeamService(
	withReadUoW, withWriteUoW withTeamUoW,
	authorizer superuserAuthorizer,
) *TeamService {
	return &TeamService{
		withUoW:    withReadUoW,
		withUoWTX:  withWriteUoW,
		authorizer: authorizer,
	}
}

func (s *TeamService) Create(
	ctx context.Context,
	caller user.User,
	request TeamCreateRequest,
) (res TeamCreateResponse, e error) {
	if err := s.authorizer.RequireSuperuser(ctx, caller); err != nil {
		return res, err
	}
	e = s.withUoWTX(ctx, func(uow TeamUoW) error {
		t := team.Team{
			ShortName:        request.ShortName,
			FullName:         request.FullName,
			IdentitySource:   user.IdentitySourceLocal,
			AllowCreateInfra: request.AllowCreateInfra,
		}
		if err := t.Validate(); err != nil {
			return err
		}
		metaTeam, err := uow.TeamRepo().Create(ctx, t)
		if err != nil {
			return err
		}
		res = TeamCreateResponse{
			ID:        metaTeam.Obj.ID,
			ShortName: metaTeam.Obj.ShortName,
		}
		return nil
	})
	return res, e
}

func (s *TeamService) List(
	ctx context.Context,
	qset repository.QueryOptionSet,
) (res service.ListContainer[TeamDTO], e error) {
	opts, err := qset.QueryOptions()
	if err != nil {
		return res, err
	}
	e = s.withUoW(ctx, func(uow TeamUoW) error {
		count, err := uow.TeamRepo().Count(ctx, opts...)
		if err != nil {
			return err
		}
		list, err := uow.TeamRepo().GetList(ctx, opts...)
		if err != nil {
			return err
		}
		mapped := mapTeamDTOs(list.Items)
		res = service.NewListContainer(count, list.Page, list.PageSize, mapped)
		return nil
	})
	return res, e
}

func (s *TeamService) GetByID(ctx context.Context, id int64) (res TeamDTO, e error) {
	e = s.withUoW(ctx, func(uow TeamUoW) error {
		item, err := uow.TeamRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		res = mapTeamDTO(item)
		return nil
	})
	return res, e
}

func (s *TeamService) Update(
	ctx context.Context,
	caller user.User,
	id int64,
	request TeamUpdateRequest,
) error {
	if err := s.authorizer.RequireSuperuser(ctx, caller); err != nil {
		return err
	}
	return s.withUoWTX(ctx, func(uow TeamUoW) error {
		metaTeam, err := uow.TeamRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}

		changes := []repository.TeamField{}
		t := metaTeam.Obj

		if request.ShortName != nil {
			t.ShortName = *request.ShortName
			changes = append(changes, repository.TeamFieldShortName)
		}
		if request.FullName != nil {
			t.FullName = *request.FullName
			changes = append(changes, repository.TeamFieldFullName)
		}
		if request.AllowCreateInfra != nil {
			t.AllowCreateInfra = *request.AllowCreateInfra
			changes = append(changes, repository.TeamFieldAllowCreateInfra)
		}
		if len(changes) == 0 {
			return meta.NewEntityValErrorGeneral("Team", "no changes to update")
		}
		if err := t.Validate(); err != nil {
			return err
		}
		return uow.TeamRepo().Update(ctx, t, changes...)
	})
}

func (s *TeamService) Delete(ctx context.Context, caller user.User, id int64) error {
	if err := s.authorizer.RequireSuperuser(ctx, caller); err != nil {
		return err
	}
	return s.withUoWTX(ctx, func(uow TeamUoW) error {
		return uow.TeamRepo().Delete(ctx, id)
	})
}

func (s *TeamService) DeletePreview(
	ctx context.Context,
	caller user.User,
	id int64,
) (res meta.DeletePreview, e error) {
	if err := s.authorizer.RequireSuperuser(ctx, caller); err != nil {
		return res, err
	}
	e = s.withUoW(ctx, func(uow TeamUoW) error {
		item, err := uow.TeamRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		impact, err := uow.TeamRepo().GetDeletePreview(ctx, id)
		if err != nil {
			return err
		}
		res = meta.NewDeletePreview(
			meta.DeletePreviewTarget{
				Entity: meta.EntityTypeTeam,
				ID:     item.Obj.ID,
				Name:   item.Obj.ShortName,
			},
			impact,
		)
		return nil
	})
	return res, e
}

func (s *TeamService) ListMembers(ctx context.Context, teamID int64) (res []UserDTO, e error) {
	e = s.withUoW(ctx, func(uow TeamUoW) error {
		if _, err := uow.TeamRepo().GetByID(ctx, teamID); err != nil {
			return err
		}
		items, err := uow.TeamRepo().GetMembers(ctx, teamID)
		if err != nil {
			return err
		}
		res = mapUserDTOs(items)
		return nil
	})
	return res, e
}

func (s *TeamService) AddMembers(
	ctx context.Context,
	caller user.User,
	teamID int64,
	request TeamMembersRequest,
) error {
	if err := s.authorizer.RequireSuperuser(ctx, caller); err != nil {
		return err
	}
	return s.withUoWTX(ctx, func(uow TeamUoW) error {
		if _, err := uow.TeamRepo().GetByID(ctx, teamID); err != nil {
			return err
		}
		return uow.TeamRepo().AddMembers(ctx, userIDsToTeamMembership(teamID, request.UserIDs))
	})
}

func (s *TeamService) RemoveMembers(
	ctx context.Context,
	caller user.User,
	teamID int64,
	request TeamMembersRequest,
) error {
	if err := s.authorizer.RequireSuperuser(ctx, caller); err != nil {
		return err
	}
	return s.withUoWTX(ctx, func(uow TeamUoW) error {
		if _, err := uow.TeamRepo().GetByID(ctx, teamID); err != nil {
			return err
		}
		return uow.TeamRepo().RemoveMembers(ctx, userIDsToTeamMembership(teamID, request.UserIDs))
	})
}

func mapTeamDTO(item meta.WithMeta[team.Team]) TeamDTO {
	return TeamDTO{
		ID:               item.Obj.ID,
		ShortName:        item.Obj.ShortName,
		FullName:         item.Obj.FullName,
		IdentitySource:   string(item.Obj.IdentitySource),
		ExternalID:       item.Obj.ExternalID,
		AllowCreateInfra: item.Obj.AllowCreateInfra,
		CreatedAt:        item.CreatedAt,
		UpdatedAt:        item.UpdatedAt,
	}
}

func mapTeamDTOs(items []meta.WithMeta[team.Team]) []TeamDTO {
	res := make([]TeamDTO, 0, len(items))
	for _, item := range items {
		res = append(res, mapTeamDTO(item))
	}
	return res
}

func userIDsToTeamMembership(teamID int64, userIDs []int64) []repository.TeamMembership {
	return utils.ConvertSlice(userIDs, func(uid int64) (repository.TeamMembership, bool) {
		return repository.TeamMembership{
			UserID: uid,
			TeamID: teamID,
		}, true
	})
}
