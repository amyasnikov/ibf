package audit

import (
	"context"

	mapset "github.com/deckarep/golang-set/v2"

	domainaudit "github.com/amyasnikov/infrabuf/internal/domain/audit"
	"github.com/amyasnikov/infrabuf/internal/domain/infra"
	"github.com/amyasnikov/infrabuf/internal/domain/team"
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
) (res service.ListContainer[domainaudit.Entry], err error) {
	if err := s.authorizer.RequireSuperuser(ctx, caller); err != nil {
		return res, err
	}
	opts, err := qset.QueryOptions()
	if err != nil {
		return res, err
	}
	err = s.withUoW(ctx, func(uow UoW) error {
		res, err = list(ctx, caller, uow.AuditRepo(), uow.PermissionRepo(), opts)
		return err
	})
	return res, err
}

func (s *Service) ListByScope(
	ctx context.Context, caller user.User, scopeID int64, qset repository.QueryOptionSet,
) (res service.ListContainer[domainaudit.Entry], err error) {
	opts, err := qset.QueryOptions()
	if err != nil {
		return res, err
	}
	opts = append(opts, repository.WithAuditScope(scopeID))
	err = s.withUoW(ctx, func(uow UoW) error {
		if err := s.authorizer.RequireScopeConsumer(
			ctx, uow.PermissionRepo(), caller, infra.InfraScope{ID: scopeID},
		); err != nil {
			return err
		}
		res, err = list(ctx, caller, uow.AuditRepo(), uow.PermissionRepo(), opts)
		return err
	})
	return res, err
}

func (s *Service) ListByTeam(
	ctx context.Context, caller user.User, teamID int64, qset repository.QueryOptionSet,
) (res service.ListContainer[domainaudit.Entry], err error) {
	opts, err := qset.QueryOptions()
	if err != nil {
		return res, err
	}
	opts = append(opts, repository.WithAuditTeam(teamID))
	err = s.withUoW(ctx, func(uow UoW) error {
		if err := s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, team.Team{ID: teamID}); err != nil {
			return err
		}
		res, err = list(ctx, caller, uow.AuditRepo(), uow.PermissionRepo(), opts)
		return err
	})
	return res, err
}

func (s *Service) ListByUser(
	ctx context.Context, caller user.User, userID int64, qset repository.QueryOptionSet,
) (res service.ListContainer[domainaudit.Entry], err error) {
	if err := s.authorizer.RequireSuperuser(ctx, caller); err != nil && caller.ID != userID {
		return res, err
	}
	opts, err := qset.QueryOptions()
	if err != nil {
		return res, err
	}
	opts = append(opts, repository.WithAuditActor(userID))
	err = s.withUoW(ctx, func(uow UoW) error {
		res, err = list(ctx, caller, uow.AuditRepo(), uow.PermissionRepo(), opts)
		return err
	})
	return res, err
}

func list(
	ctx context.Context,
	caller user.User,
	repo repository.AuditRepository,
	permissions repository.PermissionRepository,
	opts []repository.QueryOption,
) (service.ListContainer[domainaudit.Entry], error) {
	count, err := repo.Count(ctx, opts...)
	if err != nil {
		return service.ListContainer[domainaudit.Entry]{}, err
	}
	items, err := repo.GetList(ctx, opts...)
	if err != nil {
		return service.ListContainer[domainaudit.Entry]{}, err
	}
	if repository.NewQuerySpec(opts...).AuditDetails {
		if err := setListDetailsAccess(ctx, caller, permissions, items.Items); err != nil {
			return service.ListContainer[domainaudit.Entry]{}, err
		}
	}
	return service.NewListContainer(count, items.Page, items.PageSize, items.Items), nil
}

func setListDetailsAccess(
	ctx context.Context,
	caller user.User,
	permissions repository.PermissionRepository,
	items []domainaudit.Entry,
) error {
	callerTeams := mapset.NewSet[int64]()
	if !caller.IsSuperuser {
		var err error
		callerTeams, err = permissions.GetUserTeamIDs(ctx, caller.ID)
		if err != nil {
			return err
		}
	}
	for i := range items {
		entry := &items[i]
		entry.DetailsStatus = domainaudit.DetailsStatusAvailable
		allowed := caller.IsSuperuser
		for _, teamID := range entry.OwnerTeams {
			if callerTeams.Contains(teamID) {
				allowed = true
				break
			}
		}
		if allowed {
			continue
		}
		entry.DetailsStatus = domainaudit.DetailsStatusForbidden
		entry.Diff = nil
		if entry.Job != nil {
			entry.Job.Arguments = nil
		}
	}
	return nil
}

func (s *Service) GetByID(ctx context.Context, caller user.User, id int64) (res domainaudit.Entry, err error) {
	err = s.withUoW(ctx, func(uow UoW) error {
		entry, err := uow.AuditRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireAnyTeam(ctx, uow.PermissionRepo(), caller, entry.OwnerTeams...); err != nil {
			return err
		}
		res = entry
		return nil
	})
	return res, err
}
