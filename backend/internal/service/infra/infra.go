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
	withUoW    WithInfraUoW
	withUoWTX  WithInfraUoW
	authorizer OwnerAuthorizer
}

func NewInfraService(
	withReadUoW, withWriteUoW WithInfraUoW,
	authorizer OwnerAuthorizer,
) *InfraService {
	return &InfraService{
		withUoW:    withReadUoW,
		withUoWTX:  withWriteUoW,
		authorizer: authorizer,
	}
}

func (s *InfraService) List(
	ctx context.Context,
	page int,
	pageSize int,
) (res service.ListContainer[Infra], e error) {
	opts := []repository.QueryOption{
		repository.WithPage(page),
		repository.WithPageSize(pageSize),
	}
	e = s.withUoW(ctx, func(uow InfraUoW) error {
		count, err := uow.InfraRepo().Count(ctx, opts...)
		if err != nil {
			return err
		}
		items, err := uow.InfraRepo().GetList(ctx, opts...)
		if err != nil {
			return err
		}
		res = service.ListContainer[Infra]{
			Total:    count,
			Page:     page,
			PageSize: pageSize,
			Items:    mapInfras(items),
		}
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
		res.TeamID = item.GetRelatedFieldID("Team")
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
		if request.TeamID <= 0 {
			return meta.NewEntityValErrorField("Infra", "team_id", "field is required")
		}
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
		if request.TeamID <= 0 {
			return meta.NewEntityValErrorField("Infra", "team_id", "field is required")
		}

		i := item.Obj
		var changes bool
		if request.TeamID != item.GetRelatedFieldID("Team") {
			changes = true
		}
		if request.Name != nil {
			i.Name = *request.Name
			changes = true
		}
		if request.Description != nil {
			i.Description = *request.Description
			changes = true
		}
		if request.Executable != nil {
			i.Executable = *request.Executable
			changes = true
		}
		if request.Type != nil {
			i.Type = domaininfra.InfraType(*request.Type)
			changes = true
		}
		if request.DedupIsSuffix != nil {
			i.DedupIsSuffix = *request.DedupIsSuffix
			changes = true
		}
		if !changes {
			return meta.NewEntityValErrorGeneral("Infra", "no changes to update")
		}
		if err := i.Validate(); err != nil {
			return err
		}
		return uow.InfraRepo().Update(ctx, request.TeamID, i)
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

func mapInfra(item meta.WithMeta[domaininfra.Infra]) Infra {
	description := item.Obj.Description
	executable := item.Obj.Executable
	return Infra{
		ID:            item.Obj.ID,
		TeamID:        item.GetRelatedFieldID("Team"),
		Name:          item.Obj.Name,
		Description:   &description,
		Executable:    &executable,
		Type:          string(item.Obj.Type),
		DedupIsSuffix: item.Obj.DedupIsSuffix,
		CreatedAt:     item.CreatedAt,
		UpdatedAt:     item.UpdatedAt,
	}
}

func mapInfras(items []meta.WithMeta[domaininfra.Infra]) []Infra {
	res := make([]Infra, 0, len(items))
	for _, item := range items {
		res = append(res, Infra{
			ID:            item.Obj.ID,
			TeamID:        item.GetRelatedFieldID("Team"),
			Name:          item.Obj.Name,
			Description:   nil,
			Executable:    nil,
			Type:          string(item.Obj.Type),
			DedupIsSuffix: item.Obj.DedupIsSuffix,
			CreatedAt:     item.CreatedAt,
			UpdatedAt:     item.UpdatedAt,
		})
	}
	return res
}
