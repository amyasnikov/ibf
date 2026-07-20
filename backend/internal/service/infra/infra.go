package infra

import (
	"context"

	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/team"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
)

type InfraService struct {
	withUoW    withInfraUoW
	withUoWTX  withInfraUoW
	authorizer ownerGranteeAuthorizer
}

func NewInfraService(
	withReadUoW, withWriteUoW withInfraUoW,
	authorizer ownerGranteeAuthorizer,
) *InfraService {
	return &InfraService{
		withUoW:    withReadUoW,
		withUoWTX:  withWriteUoW,
		authorizer: authorizer,
	}
}

func (s *InfraService) List(
	ctx context.Context,
	opts ...repository.QueryOption,
) (res service.ListContainer[Infra], e error) {
	e = s.withUoW(ctx, func(uow InfraUoW) error {
		count, err := uow.InfraRepo().Count(ctx, opts...)
		if err != nil {
			return err
		}
		list, err := uow.InfraRepo().GetList(ctx, opts...)
		if err != nil {
			return err
		}
		mapped := mapInfras(list.Items)
		res = service.NewListContainer(count, list.Page, list.PageSize, mapped)
		return nil
	})
	return res, e
}

func (s *InfraService) GetByID(ctx context.Context, id int64) (res Infra, e error) {
	e = s.withUoW(ctx, func(uow InfraUoW) error {
		item, err := uow.InfraRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		res = mapInfra(item)
		return nil
	})
	return res, e
}

func (s *InfraService) Create(
	ctx context.Context,
	caller user.User,
	request InfraCreateRequest,
) (res InfraCreateResponse, e error) {
	e = s.withUoWTX(ctx, func(uow InfraUoW) error {
		if err := s.authorizer.RequireOwner(
			ctx,
			uow.PermissionRepo(),
			caller,
			team.Team{ID: request.TeamID},
		); err != nil {
			return err
		}
		i := domaininfra.Infra{
			Name:          request.Name,
			Description:   request.Description,
			Executable:    request.Executable,
			Type:          domaininfra.InfraType(request.Type),
			DedupIsSuffix: request.DedupIsSuffix,
			DedupLength:   request.DedupLength,
		}
		if err := i.Validate(); err != nil {
			return err
		}
		item, err := uow.InfraRepo().Create(ctx, request.TeamID, i)
		if err != nil {
			return err
		}
		res = InfraCreateResponse{
			ID:   item.Obj.ID,
			Name: item.Obj.Name,
		}
		return nil
	})
	return res, e
}

func (s *InfraService) Update(
	ctx context.Context,
	caller user.User,
	id int64,
	request InfraUpdateRequest,
) error {
	return s.withUoWTX(ctx, func(uow InfraUoW) error {
		item, err := uow.InfraRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, item.Obj); err != nil {
			return err
		}

		i := item.Obj
		currentTeamID := item.GetLink("Team").ID
		teamID := currentTeamID
		changes := []repository.InfraField{}
		if request.TeamID != nil {
			teamID = *request.TeamID
			if teamID != currentTeamID {
				changes = append(changes, repository.InfraFieldTeamID)
			}
		}
		if request.Name != nil {
			i.Name = *request.Name
			changes = append(changes, repository.InfraFieldName)
		}
		if request.Description != nil {
			i.Description = *request.Description
			changes = append(changes, repository.InfraFieldDescription)
		}
		if request.Executable != nil {
			i.Executable = *request.Executable
			changes = append(changes, repository.InfraFieldExecutable)
		}
		if request.Type != nil {
			i.Type = domaininfra.InfraType(*request.Type)
			changes = append(changes, repository.InfraFieldType)
		}
		if request.DedupIsSuffix != nil {
			i.DedupIsSuffix = *request.DedupIsSuffix
			changes = append(changes, repository.InfraFieldDedupIsSuffix)
		}
		if request.DedupLength != nil {
			i.DedupLength = *request.DedupLength
			changes = append(changes, repository.InfraFieldDedupLength)
		}
		if len(changes) == 0 {
			return meta.NewEntityValErrorGeneral("Infra", "no changes to update")
		}
		if err := i.Validate(); err != nil {
			return err
		}
		return uow.InfraRepo().Update(ctx, teamID, i, changes...)
	})
}

func (s *InfraService) Delete(ctx context.Context, caller user.User, id int64) error {
	return s.withUoWTX(ctx, func(uow InfraUoW) error {
		item, err := uow.InfraRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, item.Obj); err != nil {
			return err
		}
		return uow.InfraRepo().Delete(ctx, id)
	})
}

func (s *InfraService) DeletePreview(
	ctx context.Context,
	caller user.User,
	id int64,
) (res meta.DeletePreview, e error) {
	e = s.withUoW(ctx, func(uow InfraUoW) error {
		item, err := uow.InfraRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, item.Obj); err != nil {
			return err
		}
		impact, err := uow.InfraRepo().GetDeletePreview(ctx, id)
		if err != nil {
			return err
		}
		res = meta.NewDeletePreview(
			meta.DeletePreviewTarget{
				Entity: meta.EntityTypeInfra,
				ID:     item.Obj.ID,
				Name:   item.Obj.Name,
			},
			impact,
		)
		return nil
	})
	return res, e
}

func mapInfra(item meta.WithMeta[domaininfra.Infra]) Infra {
	description := item.Obj.Description
	executable := item.Obj.Executable
	return Infra{
		ID:            item.Obj.ID,
		Team:          item.GetLink("Team"),
		Name:          item.Obj.Name,
		Description:   &description,
		Executable:    &executable,
		Type:          string(item.Obj.Type),
		DedupIsSuffix: item.Obj.DedupIsSuffix,
		DedupLength:   item.Obj.DedupLength,
		TenantCount:   item.GetRelatedCounter("InfraTenant"),
		CreatedAt:     item.CreatedAt,
		UpdatedAt:     item.UpdatedAt,
	}
}

func mapInfras(items []meta.WithMeta[domaininfra.Infra]) []Infra {
	res := make([]Infra, 0, len(items))
	for _, item := range items {
		res = append(res, mapInfraListItem(item))
	}
	return res
}

func mapInfraListItem(item meta.WithMeta[domaininfra.Infra]) Infra {
	return Infra{
		ID:            item.Obj.ID,
		Team:          item.GetLink("Team"),
		Name:          item.Obj.Name,
		Type:          string(item.Obj.Type),
		DedupIsSuffix: item.Obj.DedupIsSuffix,
		DedupLength:   item.Obj.DedupLength,
		TenantCount:   item.GetRelatedCounter("InfraTenant"),
		CreatedAt:     item.CreatedAt,
		UpdatedAt:     item.UpdatedAt,
	}
}
