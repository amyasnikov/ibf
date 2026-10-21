package infra

import (
	"context"
	"fmt"

	domaininfra "github.com/amyasnikov/infrabuf/internal/domain/infra"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/internal/service"
	serviceaudit "github.com/amyasnikov/infrabuf/internal/service/audit"
)

type InfraService struct {
	withUoW    withInfraUoW
	withUoWTX  withInfraUoW
	authorizer ownerConsumerAuthorizer
}

func NewInfraService(
	withReadUoW, withWriteUoW withInfraUoW,
	authorizer ownerConsumerAuthorizer,
) *InfraService {
	return &InfraService{
		withUoW:    withReadUoW,
		withUoWTX:  withWriteUoW,
		authorizer: authorizer,
	}
}

func (s *InfraService) List(
	ctx context.Context,
	qset repository.QueryOptionSet,
) (res service.ListContainer[InfraBrief], e error) {
	opts, err := qset.QueryOptions()
	if err != nil {
		return res, err
	}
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
		uteam, err := uow.TeamRepo().GetByID(ctx, request.TeamID)
		if err != nil {
			return err
		}
		if !uteam.Obj.AllowCreateInfra && !caller.IsSuperuser {
			return meta.NewAuthorizationError(
				fmt.Sprintf("members of %s are not allowed to create infra", uteam.Obj.ShortName),
			)
		}
		if err := s.authorizer.RequireOwner(
			ctx,
			uow.PermissionRepo(),
			caller,
			uteam.Obj,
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
			Team:          uteam.Obj.AsLink(),
		}
		if err := i.Validate(); err != nil {
			return err
		}
		item, err := uow.InfraRepo().Create(ctx, i)
		if err != nil {
			return err
		}
		res = InfraCreateResponse{
			ID:   item.Obj.ID,
			Name: item.Obj.Name,
		}
		at := serviceaudit.InfraPlacement(item.Obj)
		return serviceaudit.NewRecorder(uow.AuditRepo(), caller, at).Created(ctx, item.Obj)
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
		if err := updateInfra(ctx, uow, &i, request); err != nil {
			return err
		}
		at := serviceaudit.InfraPlacement(i)
		if i.Team.ID != item.Obj.Team.ID {
			// Both the previous and the new owner team may read an ownership transfer.
			at.OwnerTeams = []int64{item.Obj.Team.ID, i.Team.ID}
		}
		return serviceaudit.NewRecorder(uow.AuditRepo(), caller, at).Updated(ctx, item.Obj, i)
	})
}

func updateInfra(ctx context.Context, uow InfraUoW, i *domaininfra.Infra, request InfraUpdateRequest) error {
	changes := []repository.InfraField{}
	if request.TeamID != nil && *request.TeamID != i.Team.ID {
		uteam, err := uow.TeamRepo().GetByID(ctx, *request.TeamID)
		if err != nil {
			return err
		}
		i.Team = uteam.Obj.AsLink()
		changes = append(changes, repository.InfraFieldTeamID)
	}
	if request.Name != nil && *request.Name != i.Name {
		i.Name = *request.Name
		changes = append(changes, repository.InfraFieldName)
	}
	if request.Description != nil && *request.Description != i.Description {
		i.Description = *request.Description
		changes = append(changes, repository.InfraFieldDescription)
	}
	if request.Executable != nil && *request.Executable != i.Executable {
		i.Executable = *request.Executable
		changes = append(changes, repository.InfraFieldExecutable)
	}
	if request.Type != nil && domaininfra.InfraType(*request.Type) != i.Type {
		i.Type = domaininfra.InfraType(*request.Type)
		changes = append(changes, repository.InfraFieldType)
	}
	if request.DedupIsSuffix != nil && *request.DedupIsSuffix != i.DedupIsSuffix {
		i.DedupIsSuffix = *request.DedupIsSuffix
		changes = append(changes, repository.InfraFieldDedupIsSuffix)
	}
	if request.DedupLength != nil && *request.DedupLength != i.DedupLength {
		i.DedupLength = *request.DedupLength
		changes = append(changes, repository.InfraFieldDedupLength)
	}
	if len(changes) == 0 {
		return meta.NewEntityValErrorGeneral("Infra", "no changes to update")
	}
	if err := i.Validate(); err != nil {
		return err
	}
	return uow.InfraRepo().Update(ctx, *i, changes...)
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
		preview, err := service.GetDeletePreview(ctx, uow.InfraRepo(), item.Obj)
		if err != nil {
			return err
		}
		at := serviceaudit.InfraPlacement(item.Obj)
		if err := serviceaudit.NewRecorder(uow.AuditRepo(), caller, at).Deleted(ctx, item.Obj, preview); err != nil {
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
		res, err = service.GetDeletePreview(ctx, uow.InfraRepo(), item.Obj)
		return err
	})
	return res, e
}

func mapInfra(item meta.WithMeta[domaininfra.Infra]) Infra {
	return Infra{
		InfraBrief:  mapInfraBrief(item),
		Description: item.Obj.Description,
	}
}

func mapInfraBrief(item meta.WithMeta[domaininfra.Infra]) InfraBrief {
	return InfraBrief{
		ID:            item.Obj.ID,
		Team:          item.Obj.Team,
		Name:          item.Obj.Name,
		Executable:    item.Obj.Executable,
		Type:          string(item.Obj.Type),
		DedupIsSuffix: item.Obj.DedupIsSuffix,
		DedupLength:   item.Obj.DedupLength,
		ScopeCount:    item.GetRelatedCounter("InfraScope"),
		CreatedAt:     item.CreatedAt,
		UpdatedAt:     item.UpdatedAt,
	}
}

func mapInfras(items []meta.WithMeta[domaininfra.Infra]) []InfraBrief {
	res := make([]InfraBrief, 0, len(items))
	for _, item := range items {
		res = append(res, mapInfraBrief(item))
	}
	return res
}
