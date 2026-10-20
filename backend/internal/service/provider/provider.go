package provider

import (
	"context"

	domainaudit "github.com/amyasnikov/infrabuf/internal/domain/audit"
	domaininfra "github.com/amyasnikov/infrabuf/internal/domain/infra"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	domainprovider "github.com/amyasnikov/infrabuf/internal/domain/provider"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/internal/service"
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
		diff, err := providerAuditDiff(nil, &item.Obj)
		if err != nil {
			return err
		}
		return recordProviderAudit(ctx, uow, caller, infraID, item.Obj, domainaudit.ActionCreate, diff)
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
		if request.Name != nil && *request.Name != item.Obj.Name {
			p.Name = *request.Name
			changes = append(changes, repository.ProviderFieldName)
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
		diff, err := providerAuditDiff(&item.Obj, &p)
		if err != nil {
			return err
		}
		return recordProviderAudit(ctx, uow, caller, item.GetLink("Infra").ID, p, domainaudit.ActionUpdate, diff)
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
		diff, err := providerAuditDiff(&item.Obj, nil)
		if err != nil {
			return err
		}
		preview, err := s.deletePreview(ctx, uow, item.Obj)
		if err != nil {
			return err
		}
		diff.Changes = append(diff.Changes, domainaudit.ChangesFromDeletePreview(preview)...)
		if err := recordProviderAudit(
			ctx, uow, caller, item.GetLink("Infra").ID, item.Obj, domainaudit.ActionDelete, diff,
		); err != nil {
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
		res, err = s.deletePreview(ctx, uow, item.Obj)
		return err
	})
	return res, e
}

func (s *ProviderService) deletePreview(
	ctx context.Context,
	uow ProviderUoW,
	p domainprovider.Provider,
) (meta.DeletePreview, error) {
	impact, err := uow.ProviderRepo().GetDeletePreview(ctx, p.ID)
	if err != nil {
		return meta.DeletePreview{}, err
	}
	return meta.NewDeletePreview(
		meta.DeletePreviewTarget{Entity: meta.EntityTypeProvider, ID: p.ID, Name: p.Name},
		impact,
	), nil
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
