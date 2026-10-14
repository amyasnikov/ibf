package audit

import (
	"context"
	"errors"
	"slices"

	domainaudit "github.com/amyasnikov/infrabuf/internal/domain/audit"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/internal/service"
	"github.com/amyasnikov/infrabuf/internal/service/authz"
)

type Service struct {
	withUoW    withUoW
	authorizer *authz.Authorizer
}

func NewService(read withUoW, authorizer *authz.Authorizer) *Service {
	return &Service{withUoW: read, authorizer: authorizer}
}

func (s *Service) List(
	ctx context.Context, caller user.User, qset repository.QueryOptionSet,
) (res service.ListContainer[domainaudit.Brief], err error) {
	if err := s.authorizer.RequireSuperuser(ctx, caller); err != nil {
		return res, err
	}
	opts, err := qset.QueryOptions()
	if err != nil {
		return res, err
	}
	err = s.withUoW(ctx, func(uow UoW) error {
		res, err = list(ctx, uow.AuditRepo(), opts)
		return err
	})
	return res, err
}

func (s *Service) ListByScope(
	ctx context.Context, caller user.User, scopeID int64, qset repository.QueryOptionSet,
) (res service.ListContainer[domainaudit.Brief], err error) {
	opts, err := qset.QueryOptions()
	if err != nil {
		return res, err
	}
	opts = append(opts, repository.WithScopeID(scopeID))
	err = s.withUoW(ctx, func(uow UoW) error {
		scope, err := uow.InfraScopeRepo().GetByID(ctx, scopeID)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireScopeConsumer(ctx, uow.PermissionRepo(), caller, scope.Obj); err != nil {
			return err
		}
		res, err = list(ctx, uow.AuditRepo(), opts)
		return err
	})
	return res, err
}

func list(
	ctx context.Context, repo repository.AuditRepository, opts []repository.QueryOption,
) (service.ListContainer[domainaudit.Brief], error) {
	count, err := repo.Count(ctx, opts...)
	if err != nil {
		return service.ListContainer[domainaudit.Brief]{}, err
	}
	items, err := repo.GetList(ctx, opts...)
	if err != nil {
		return service.ListContainer[domainaudit.Brief]{}, err
	}
	return service.NewListContainer(count, items.Page, items.PageSize, items.Items), nil
}

func (s *Service) GetByID(ctx context.Context, caller user.User, id int64) (res Entry, err error) {
	err = s.withUoW(ctx, func(uow UoW) error {
		entry, err := uow.AuditRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizeEntry(ctx, uow, caller, entry); err != nil {
			return err
		}
		if entry.Diff.Changes == nil {
			return meta.NewConflictError("audit entry uses an unsupported legacy snapshot format")
		}
		res = Entry{Brief: entry.Brief, Diff: entry.Diff}
		return nil
	})
	return res, err
}

func (s *Service) authorizeEntry(ctx context.Context, uow UoW, caller user.User, entry domainaudit.Entry) error {
	var entity authz.Entity
	var err error
	switch entry.Object.EntityType {
	case meta.EntityTypeBlock:
		item, readErr := uow.BlockRepo().GetByID(ctx, entry.Object.ID)
		entity, err = item.Obj, readErr
	case meta.EntityTypeInfraScope:
		item, readErr := uow.InfraScopeRepo().GetByID(ctx, entry.Object.ID)
		entity, err = item.Obj, readErr
	default:
		return meta.NewAuthorizationError("unsupported audit object type")
	}
	if errors.Is(err, repository.ErrNotFound) {
		return s.authorizer.RequireAnyTeam(ctx, uow.PermissionRepo(), caller, entry.ReadAccess.TeamIDs...)
	}
	if err != nil {
		return err
	}
	return s.authorizer.RequireScopeConsumer(ctx, uow.PermissionRepo(), caller, entity)
}

func ScopeReadAccess(
	ctx context.Context, repo repository.PermissionRepository, scopeID int64,
) (domainaudit.ReadAccess, error) {
	owner, err := repo.GetOwnerTeamID(ctx, meta.EntityTypeInfraScope, scopeID)
	if err != nil {
		return domainaudit.ReadAccess{}, err
	}
	consumer, err := repo.GetConsumerTeamID(ctx, meta.EntityTypeInfraScope, scopeID)
	if err != nil {
		return domainaudit.ReadAccess{}, err
	}
	ids := []int64{owner}
	if consumer != 0 {
		ids = append(ids, consumer)
	}
	slices.Sort(ids)
	return domainaudit.ReadAccess{TeamIDs: slices.Compact(ids)}, nil
}
