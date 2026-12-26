package provider

import (
	"context"

	domaininfra "github.com/amyasnikov/ibf/internal/domain/infra"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	domainprovider "github.com/amyasnikov/ibf/internal/domain/provider"
	"github.com/amyasnikov/ibf/internal/domain/user"
	"github.com/amyasnikov/ibf/internal/ports/repository"
	"github.com/amyasnikov/ibf/internal/service"
	serviceaudit "github.com/amyasnikov/ibf/internal/service/audit"
	"github.com/amyasnikov/ibf/internal/service/joblock"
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

		typeLocker := joblock.ProviderTypeLocker(uow.ProviderTypeRepo())
		if err := joblock.JobLockAvailable(ctx, typeLocker, uow.JobRepo(), request.ProviderTypeID); err != nil {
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
		infraID := item.GetLink("Infra").ID
		if request.ManagedBySync != nil {
			// A running provider sync reads the managed flags before it locks individual providers.
			infraLocker := joblock.InfraLocker(uow.InfraRepo())
			if err := joblock.JobLockAvailable(ctx, infraLocker, uow.JobRepo(), infraID); err != nil {
				return err
			}
		}
		if request.Values != nil {
			typeLocker := joblock.ProviderTypeLocker(uow.ProviderTypeRepo())
			if err := joblock.JobLockAvailable(ctx, typeLocker, uow.JobRepo(), item.Obj.Type.ID); err != nil {
				return err
			}
		}
		if err := uow.ProviderRepo().LockForUpdate(ctx, id); err != nil {
			return err
		}
		item, err = uow.ProviderRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		p, changes, err := updateProvider(item.Obj, request)
		if err != nil {
			return err
		}
		if err := uow.ProviderRepo().Update(ctx, p, changes...); err != nil {
			return err
		}
		recorder, err := serviceaudit.NewInfraRecorder(ctx, uow, caller, infraID)
		if err != nil {
			return err
		}
		return recorder.Updated(ctx, item.Obj, p)
	})
}

// updateProvider applies the request. Sync owns the values of a managed provider, so values can change only together
// with or after clearing managed_by_sync.
func updateProvider(p domainprovider.Provider, request ProviderUpdateRequest) (
	domainprovider.Provider, []repository.ProviderField, error,
) {
	var changes []repository.ProviderField
	if request.ManagedBySync != nil && *request.ManagedBySync != p.ManagedBySync {
		if *request.ManagedBySync && p.Type.SyncRule == nil {
			return p, nil, meta.NewEntityValErrorField("Provider", "managed_by_sync", "provider type has no sync rule")
		}
		p.ManagedBySync = *request.ManagedBySync
		changes = append(changes, repository.ProviderFieldManagedBySync)
	}
	if request.Values != nil {
		if p.ManagedBySync {
			return p, nil, meta.NewEntityValErrorField("Provider", "values", "cannot change while managed by sync")
		}
		valuesChanged, err := p.UpdateValues(*request.Values)
		if err != nil {
			return p, nil, err
		}
		if valuesChanged {
			changes = append(changes, repository.ProviderFieldValues)
		}
	}
	if len(changes) == 0 {
		return p, nil, meta.NewEntityValErrorGeneral("Provider", "no changes to update")
	}
	if request.Values != nil {
		if err := p.Validate(); err != nil {
			return p, nil, err
		}
	}
	return p, changes, nil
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
		ID:            item.Obj.ID,
		Infra:         item.GetLink("Infra"),
		ProviderType:  item.Obj.Type.AsLink(),
		Name:          item.Obj.Name,
		ManagedBySync: item.Obj.ManagedBySync,
		CreatedAt:     item.CreatedAt,
		UpdatedAt:     item.UpdatedAt,
	}
}

func mapProvider(item meta.WithMeta[domainprovider.Provider]) (Provider, error) {
	values, err := item.Obj.GetSafeEffectiveValues()
	if err != nil {
		return Provider{}, err
	}
	valueMeta, err := item.Obj.EffectiveValueMeta()
	if err != nil {
		return Provider{}, err
	}
	return Provider{
		ProviderBrief:   mapProviderBrief(item),
		EffectiveValues: values,
		ValueMeta:       valueMeta,
	}, nil
}
