package customfilter

import (
	"context"
	"reflect"

	domaincustomfilter "github.com/amyasnikov/iacinator/internal/domain/customfilter"
	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
	"github.com/amyasnikov/iacinator/internal/service/authz"
)

type Service struct {
	withUoW    withCustomFilterUoW
	withUoWTX  withCustomFilterUoW
	authorizer *authz.Authorizer
}

func NewService(
	withReadUoW, withWriteUoW withCustomFilterUoW,
	authorizer *authz.Authorizer,
) *Service {
	return &Service{withUoW: withReadUoW, withUoWTX: withWriteUoW, authorizer: authorizer}
}

func (s *Service) ListByScope(
	ctx context.Context,
	caller user.User,
	scopeID int64,
	qset repository.QueryOptionSet,
) (res service.ListContainer[CustomFilter], e error) {
	opts, err := qset.QueryOptions()
	if err != nil {
		return res, err
	}
	opts = append([]repository.QueryOption{repository.WithScopeID(scopeID)}, opts...)
	e = s.withUoW(ctx, func(uow CustomFilterUoW) error {
		if err := s.authorizer.RequireScopeConsumer(
			ctx, uow.PermissionRepo(), caller, scopeEntity(scopeID),
		); err != nil {
			return err
		}
		count, err := uow.CustomFilterRepo().Count(ctx, opts...)
		if err != nil {
			return err
		}
		list, err := uow.CustomFilterRepo().List(ctx, opts...)
		if err != nil {
			return err
		}
		res = service.NewListContainer(count, list.Page, list.PageSize, mapFilters(list.Items))
		return nil
	})
	return res, e
}

func (s *Service) GetByID(
	ctx context.Context,
	caller user.User,
	id int64,
) (res CustomFilter, e error) {
	e = s.withUoW(ctx, func(uow CustomFilterUoW) error {
		item, err := uow.CustomFilterRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireScopeConsumer(
			ctx, uow.PermissionRepo(), caller, scopeEntity(item.Obj.BoundTo),
		); err != nil {
			return err
		}
		res = mapFilter(item)
		return nil
	})
	return res, e
}

func (s *Service) Create(
	ctx context.Context,
	caller user.User,
	request CreateRequest,
) (res CreateResponse, e error) {
	e = s.withUoWTX(ctx, func(uow CustomFilterUoW) error {
		filter := domaincustomfilter.CustomFilter{
			Type: request.Type, BoundTo: request.BoundTo, Name: request.Name,
			BelongsToOwner: request.BelongsToOwner,
			Weight:         request.Weight, Filters: request.Filters,
		}
		if err := filter.Validate(); err != nil {
			return err
		}
		if err := s.authorizeManage(ctx, uow, caller, filter); err != nil {
			return err
		}
		item, err := uow.CustomFilterRepo().Create(ctx, filter)
		if err != nil {
			return err
		}
		res = CreateResponse{ID: item.Obj.ID, Name: item.Obj.Name}
		return nil
	})
	return res, e
}

func (s *Service) Update(
	ctx context.Context,
	caller user.User,
	id int64,
	request UpdateRequest,
) error {
	return s.withUoWTX(ctx, func(uow CustomFilterUoW) error {
		item, err := uow.CustomFilterRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizeManage(ctx, uow, caller, item.Obj); err != nil {
			return err
		}

		filter := item.Obj
		changed := false
		if request.Name != nil && *request.Name != filter.Name {
			filter.Name = *request.Name
			changed = true
		}
		if request.BelongsToOwner != nil && *request.BelongsToOwner != filter.BelongsToOwner {
			filter.BelongsToOwner = *request.BelongsToOwner
			changed = true
		}
		if request.Weight != nil && *request.Weight != filter.Weight {
			filter.Weight = *request.Weight
			changed = true
		}
		if request.Filters != nil && !reflect.DeepEqual(*request.Filters, filter.Filters) {
			filter.Filters = *request.Filters
			changed = true
		}
		if !changed {
			return meta.NewEntityValErrorGeneral("CustomFilter", "no changes to update")
		}
		if filter.BelongsToOwner {
			if err := s.authorizer.RequireOwner(
				ctx, uow.PermissionRepo(), caller, scopeEntity(filter.BoundTo),
			); err != nil {
				return err
			}
		}
		if err := filter.Validate(); err != nil {
			return err
		}
		return uow.CustomFilterRepo().Update(ctx, filter)
	})
}

func (s *Service) Delete(ctx context.Context, caller user.User, id int64) error {
	return s.withUoWTX(ctx, func(uow CustomFilterUoW) error {
		item, err := uow.CustomFilterRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizeManage(ctx, uow, caller, item.Obj); err != nil {
			return err
		}
		return uow.CustomFilterRepo().Delete(ctx, id)
	})
}

func (s *Service) DeletePreview(
	ctx context.Context,
	caller user.User,
	id int64,
) (res meta.DeletePreview, e error) {
	e = s.withUoW(ctx, func(uow CustomFilterUoW) error {
		item, err := uow.CustomFilterRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizeManage(ctx, uow, caller, item.Obj); err != nil {
			return err
		}
		res = meta.NewDeletePreview(meta.DeletePreviewTarget{
			Entity: meta.EntityTypeCustomFilter, ID: item.Obj.ID, Name: item.Obj.Name,
		}, meta.NewDeletePreviewImpact(nil, nil))
		return nil
	})
	return res, e
}

func (s *Service) authorizeManage(
	ctx context.Context,
	uow CustomFilterUoW,
	caller user.User,
	filter domaincustomfilter.CustomFilter,
) error {
	if filter.BelongsToOwner {
		return s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, scopeEntity(filter.BoundTo))
	}
	return s.authorizer.RequireScopeConsumer(ctx, uow.PermissionRepo(), caller, scopeEntity(filter.BoundTo))
}

func scopeEntity(id int64) domaininfra.InfraScope {
	return domaininfra.InfraScope{ID: id}
}

func mapFilters(items []meta.WithMeta[domaincustomfilter.CustomFilter]) []CustomFilter {
	result := make([]CustomFilter, 0, len(items))
	for _, item := range items {
		result = append(result, mapFilter(item))
	}
	return result
}

func mapFilter(item meta.WithMeta[domaincustomfilter.CustomFilter]) CustomFilter {
	return CustomFilter{
		ID: item.Obj.ID, Type: item.Obj.Type, BoundTo: item.Obj.BoundTo, Name: item.Obj.Name,
		BelongsToOwner: item.Obj.BelongsToOwner, Weight: item.Obj.Weight, Filters: item.Obj.Filters,
		CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
	}
}
