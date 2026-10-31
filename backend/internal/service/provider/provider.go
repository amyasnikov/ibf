package provider

import (
	"context"

	domaininfra "github.com/amyasnikov/infrabuf/internal/domain/infra"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	domainprovider "github.com/amyasnikov/infrabuf/internal/domain/provider"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/internal/service"
	serviceaudit "github.com/amyasnikov/infrabuf/internal/service/audit"
	"github.com/amyasnikov/infrabuf/internal/utils"
)

type ProviderService struct {
	withUoW    withProviderUoW
	withUoWTX  withProviderUoW
	authorizer infraOwnerAuthorizer
}

func NewProviderService(
	withReadUoW, withWriteUoW withProviderUoW,
	authorizer infraOwnerAuthorizer,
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
	qset repository.QueryOptionSet,
) (res service.ListContainer[ProviderBrief], e error) {
	opts, err := qset.QueryOptions()
	if err != nil {
		return res, err
	}
	opts = append(opts, repository.WithInfraID(infraID))
	e = s.withUoW(ctx, func(uow ProviderUoW) error {
		if err := s.authorizer.RequireAnyConsumer(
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
		list, err := uow.ProviderRepo().GetList(ctx, opts...)
		if err != nil {
			return err
		}
		mapped := mapProviders(list.Items)
		res = service.NewListContainer(count, list.Page, list.PageSize, mapped)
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
		if err := s.authorizer.RequireAnyConsumer(ctx, uow.PermissionRepo(), caller, item.Obj); err != nil {
			return err
		}
		res, err = mapProvider(item)
		return err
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
		if pt.GetLink("Infra").ID != infraID {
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
			ID:    item.Obj.ID,
			Infra: item.GetLink("Infra"),
			Name:  item.Obj.Name,
		}
		recorder, err := serviceaudit.NewInfraRecorder(ctx, uow, caller, infraID)
		if err != nil {
			return err
		}
		return recorder.Created(ctx, item.Obj)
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
		changes := []repository.ProviderField{}
		// the name is the provider alias recorded in IaC state, so renaming would orphan state resources
		if request.Name != nil && *request.Name != item.Obj.Name {
			return meta.NewEntityValErrorField("Provider", "name", "cannot be changed")
		}
		if request.Values != nil {
			if err := p.UpdateValues(*request.Values); err != nil {
				return err
			}
			if !utils.JSONEqual(p.Values, item.Obj.Values) {
				changes = append(changes, repository.ProviderFieldValues)
			}
		}
		if len(changes) == 0 {
			return meta.NewEntityValErrorGeneral("Provider", "no changes to update")
		}
		if err := p.Validate(); err != nil {
			return err
		}
		if err := uow.ProviderRepo().Update(ctx, p, changes...); err != nil {
			return err
		}
		recorder, err := serviceaudit.NewInfraRecorder(ctx, uow, caller, item.GetLink("Infra").ID)
		if err != nil {
			return err
		}
		return recorder.Updated(ctx, item.Obj, p)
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
		preview, err := service.GetDeletePreview(ctx, uow.ProviderRepo(), item.Obj)
		if err != nil {
			return err
		}
		recorder, err := serviceaudit.NewInfraRecorder(ctx, uow, caller, item.GetLink("Infra").ID)
		if err != nil {
			return err
		}
		if err := recorder.Deleted(ctx, item.Obj, preview); err != nil {
			return err
		}
		return uow.ProviderRepo().Delete(ctx, id)
	})
}

func (s *ProviderService) DeletePreview(
	ctx context.Context,
	caller user.User,
	id int64,
) (res meta.DeletePreview, e error) {
	e = s.withUoW(ctx, func(uow ProviderUoW) error {
		item, err := uow.ProviderRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, item.Obj); err != nil {
			return err
		}
		res, err = service.GetDeletePreview(ctx, uow.ProviderRepo(), item.Obj)
		return err
	})
	return res, e
}

func mapProviders(items []meta.WithMeta[domainprovider.Provider]) []ProviderBrief {
	res := make([]ProviderBrief, 0, len(items))
	for _, item := range items {
		res = append(res, mapProviderBrief(item))
	}
	return res
}

func mapProviderBrief(item meta.WithMeta[domainprovider.Provider]) ProviderBrief {
	return ProviderBrief{
		ID:           item.Obj.ID,
		Infra:        item.GetLink("Infra"),
		ProviderType: item.Obj.Type.AsLink(),
		Name:         item.Obj.Name,
		CreatedAt:    item.CreatedAt,
		UpdatedAt:    item.UpdatedAt,
	}
}

func mapProvider(item meta.WithMeta[domainprovider.Provider]) (Provider, error) {
	values, err := item.Obj.GetSafeValues()
	if err != nil {
		return Provider{}, err
	}
	definedSecrets, err := item.Obj.GetDefinedSecrets()
	if err != nil {
		return Provider{}, err
	}
	return Provider{
		ProviderBrief:  mapProviderBrief(item),
		Values:         values,
		DefinedSecrets: definedSecrets,
	}, nil
}
