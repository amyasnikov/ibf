package infra

import (
	"context"

	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
)

type InfraTenantService struct {
	withUoW    WithInfraTenantUoW
	withUoWTX  WithInfraTenantUoW
	authorizer OwnerAuthorizer
}

func NewInfraTenantService(
	withReadUoW, withWriteUoW WithInfraTenantUoW,
	authorizer OwnerAuthorizer,
) *InfraTenantService {
	return &InfraTenantService{
		withUoW:    withReadUoW,
		withUoWTX:  withWriteUoW,
		authorizer: authorizer,
	}
}

func (s *InfraTenantService) List(
	ctx context.Context,
	opts ...repository.QueryOption,
) (res service.ListContainer[InfraTenant], e error) {
	e = s.withUoW(ctx, func(uow InfraTenantUoW) error {
		count, err := uow.InfraTenantRepo().Count(ctx, opts...)
		if err != nil {
			return err
		}
		list, err := uow.InfraTenantRepo().GetList(ctx, opts...)
		if err != nil {
			return err
		}
		res = service.NewListContainer(count, list.Page, list.PageSize, mapInfraTenants(list.Items))
		return nil
	})
	return res, e
}

func (s *InfraTenantService) GetByID(ctx context.Context, id int64) (res InfraTenant, e error) {
	e = s.withUoW(ctx, func(uow InfraTenantUoW) error {
		item, err := uow.InfraTenantRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		res = mapInfraTenant(item)
		return nil
	})
	return res, e
}

func (s *InfraTenantService) Create(
	ctx context.Context,
	caller user.User,
	request InfraTenantCreateRequest,
) (res InfraTenantCreateResponse, e error) {
	e = s.withUoWTX(ctx, func(uow InfraTenantUoW) error {
		if request.InfraID <= 0 {
			return meta.NewEntityValErrorField("InfraTenant", "infra", "field is required")
		}
		if err := validateGrantedToID(request.GrantedToID); err != nil {
			return err
		}

		infraItem, err := uow.InfraRepo().GetByID(ctx, request.InfraID)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, infraItem.Obj); err != nil {
			return err
		}
		grantedTo, err := getGrantedToLink(ctx, uow, request.GrantedToID)
		if err != nil {
			return err
		}

		t := domaininfra.InfraTenant{
			Infra:        infraItem.Obj,
			Name:         request.Name,
			Deduplicator: request.Deduplicator,
		}
		if err := t.Validate(); err != nil {
			return err
		}
		item, err := uow.InfraTenantRepo().Create(ctx, request.InfraID, request.GrantedToID, t)
		if err != nil {
			return err
		}
		item.SetLink("Infra", meta.Link{ID: infraItem.Obj.ID, Name: infraItem.Obj.Name})
		if !grantedTo.IsEmpty() {
			item.SetLink("GrantedTo", grantedTo)
		}
		res = InfraTenantCreateResponse{
			ID:    item.Obj.ID,
			Infra: item.GetLink("Infra"),
			Name:  item.Obj.Name,
		}
		return nil
	})
	return res, e
}

func (s *InfraTenantService) Update(
	ctx context.Context,
	caller user.User,
	id int64,
	request InfraTenantUpdateRequest,
) error {
	return s.withUoWTX(ctx, func(uow InfraTenantUoW) error {
		item, err := uow.InfraTenantRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, item.Obj); err != nil {
			return err
		}

		t := item.Obj
		changes := false
		if request.Name != nil && *request.Name != t.Name {
			t.Name = *request.Name
			changes = true
		}
		if request.Deduplicator != nil && *request.Deduplicator != t.Deduplicator {
			t.Deduplicator = *request.Deduplicator
			changes = true
		}

		grantedToID := linkIDPtr(item.GetLink("GrantedTo"))
		if request.GrantedTo.IsSet() {
			grantedToID = request.GrantedTo.Value()
			if err := validateGrantedToID(grantedToID); err != nil {
				return err
			}
			if _, err := getGrantedToLink(ctx, uow, grantedToID); err != nil {
				return err
			}
			if !equalInt64Ptr(grantedToID, linkIDPtr(item.GetLink("GrantedTo"))) {
				changes = true
			}
		}
		if !changes {
			return meta.NewEntityValErrorGeneral("InfraTenant", "no changes to update")
		}
		if err := t.Validate(); err != nil {
			return err
		}
		return uow.InfraTenantRepo().Update(ctx, grantedToID, t)
	})
}

func (s *InfraTenantService) Delete(ctx context.Context, caller user.User, id int64) error {
	return s.withUoWTX(ctx, func(uow InfraTenantUoW) error {
		item, err := uow.InfraTenantRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, item.Obj); err != nil {
			return err
		}
		return uow.InfraTenantRepo().Delete(ctx, id)
	})
}

func mapInfraTenants(items []meta.WithMeta[domaininfra.InfraTenant]) []InfraTenant {
	res := make([]InfraTenant, 0, len(items))
	for _, item := range items {
		res = append(res, mapInfraTenant(item))
	}
	return res
}

func mapInfraTenant(item meta.WithMeta[domaininfra.InfraTenant]) InfraTenant {
	return InfraTenant{
		ID:           item.Obj.ID,
		Infra:        item.GetLink("Infra"),
		GrantedTo:    item.GetLink("GrantedTo"),
		Name:         item.Obj.Name,
		Deduplicator: item.Obj.Deduplicator,
		CreatedAt:    item.CreatedAt,
		UpdatedAt:    item.UpdatedAt,
	}
}

func validateGrantedToID(grantedToID *int64) error {
	if grantedToID != nil && *grantedToID <= 0 {
		return meta.NewEntityValErrorField("InfraTenant", "granted_to", "must be greater than 0")
	}
	return nil
}

func getGrantedToLink(
	ctx context.Context,
	uow InfraTenantUoW,
	grantedToID *int64,
) (meta.Link, error) {
	if grantedToID == nil {
		return meta.EmptyLink, nil
	}
	item, err := uow.TeamRepo().GetByID(ctx, *grantedToID)
	if err != nil {
		return meta.EmptyLink, err
	}
	return meta.Link{ID: item.Obj.ID, Name: item.Obj.ShortName}, nil
}

func linkIDPtr(link meta.Link) *int64 {
	if link.IsEmpty() {
		return nil
	}
	id := link.ID
	return &id
}

func equalInt64Ptr(a, b *int64) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
