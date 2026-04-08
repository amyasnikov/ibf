package provider

import (
	"context"

	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	domainprovider "github.com/amyasnikov/iacinator/internal/domain/provider"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
	"github.com/amyasnikov/iacinator/internal/utils"
)

type ProviderService struct {
	withUoW    WithProviderUoW
	withUoWTX  WithProviderUoW
	authorizer InfraOwnerAuthorizer
}

func NewProviderService(
	withReadUoW, withWriteUoW WithProviderUoW,
	authorizer InfraOwnerAuthorizer,
) *ProviderService {
	return &ProviderService{
		withUoW:    withReadUoW,
		withUoWTX:  withWriteUoW,
		authorizer: authorizer,
	}
}

func (s *ProviderService) List(
	ctx context.Context,
	caller user.User,
	infraID int64,
	page int,
	pageSize int,
) (res service.ListContainer[Provider], e error) {
	opts := []repository.QueryOption{
		repository.WithInfraID(infraID),
		repository.WithPage(page),
		repository.WithPageSize(pageSize),
	}
	e = s.withUoW(ctx, func(uow ProviderUoW) error {
		if err := s.authorizer.RequireAnyGrantee(
			ctx,
			uow.PermissionRepo(),
			caller,
			domaininfra.Infra{ID: infraID},
		); err != nil {
			return err
		}
		count, err := uow.ProviderRepo().Count(ctx, opts...)
		if err != nil {
			return err
		}
		items, err := uow.ProviderRepo().GetList(ctx, opts...)
		if err != nil {
			return err
		}
		res = service.ListContainer[Provider]{
			Total:    count,
			Page:     page,
			PageSize: pageSize,
			Items:    mapProviders(items),
		}
		return nil
	})
	return res, e
}

func (s *ProviderService) GetByID(
	ctx context.Context,
	caller user.User,
	id int64,
) (res Provider, e error) {
	e = s.withUoW(ctx, func(uow ProviderUoW) error {
		item, err := uow.ProviderRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireAnyGrantee(ctx, uow.PermissionRepo(), caller, item.Obj); err != nil {
			return err
		}
		res = mapProvider(item)
		return nil
	})
	return res, e
}

func (s *ProviderService) Create(
	ctx context.Context,
	caller user.User,
	infraID int64,
	request ProviderCreateRequest,
) (res ProviderCreateResponse, e error) {
	e = s.withUoWTX(ctx, func(uow ProviderUoW) error {
		if err := s.authorizer.RequireOwner(
			ctx,
			uow.PermissionRepo(),
			caller,
			domaininfra.Infra{ID: infraID},
		); err != nil {
			return err
		}

		pt, err := uow.ProviderTypeRepo().GetByID(ctx, request.ProviderTypeID)
		if err != nil {
			return err
		}
		if pt.GetRelatedFieldID("Infra") != infraID {
			return meta.NewEntityValErrorGeneral(
				"Provider",
				"provider type does not belong to this infra",
			)
		}

		p := domainprovider.Provider{
			Name:   request.Name,
			Values: request.Values,
			Type:   pt.Obj,
		}
		if err := p.Validate(); err != nil {
			return err
		}

		item, err := uow.ProviderRepo().Create(ctx, infraID, p)
		if err != nil {
			return err
		}
		res = ProviderCreateResponse{
			ID:      item.Obj.ID,
			InfraID: item.GetRelatedFieldID("Infra"),
			Name:    item.Obj.Name,
		}
		return nil
	})
	return res, e
}

func (s *ProviderService) Update(
	ctx context.Context,
	caller user.User,
	id int64,
	request ProviderUpdateRequest,
) error {
	return s.withUoWTX(ctx, func(uow ProviderUoW) error {
		item, err := uow.ProviderRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, item.Obj); err != nil {
			return err
		}

		p := item.Obj
		changes := false
		if request.Name != nil && *request.Name != item.Obj.Name {
			p.Name = *request.Name
			changes = true
		}
		if request.Values != nil && !utils.JSONEqual(*request.Values, item.Obj.Values) {
			p.Values = *request.Values
			changes = true
		}
		if !changes {
			return meta.NewEntityValErrorGeneral("Provider", "no changes to update")
		}
		if err := p.Validate(); err != nil {
			return err
		}
		return uow.ProviderRepo().Update(ctx, p)
	})
}

func (s *ProviderService) Delete(ctx context.Context, caller user.User, id int64) error {
	return s.withUoWTX(ctx, func(uow ProviderUoW) error {
		item, err := uow.ProviderRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, item.Obj); err != nil {
			return err
		}
		return uow.ProviderRepo().Delete(ctx, id)
	})
}

func mapProviders(items []meta.WithMeta[domainprovider.Provider]) []Provider {
	res := make([]Provider, 0, len(items))
	for _, item := range items {
		res = append(res, mapProvider(item))
	}
	return res
}

func mapProvider(item meta.WithMeta[domainprovider.Provider]) Provider {
	return Provider{
		ID:               item.Obj.ID,
		InfraID:          item.GetRelatedFieldID("Infra"),
		ProviderTypeID:   item.Obj.Type.ID,
		ProviderTypeName: item.Obj.Type.Name,
		Name:             item.Obj.Name,
		Values:           item.Obj.Values,
		CreatedAt:        item.CreatedAt,
		UpdatedAt:        item.UpdatedAt,
	}
}
