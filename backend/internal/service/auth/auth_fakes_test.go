package auth

import (
	"context"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/team"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	portsauth "github.com/amyasnikov/infrabuf/internal/ports/auth"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
)

type fakeIdentityProvider func(context.Context, string, string) (portsauth.Identity, error)

func (f fakeIdentityProvider) AuthenticatePassword(
	ctx context.Context,
	username, password string,
) (portsauth.Identity, error) {
	return f(ctx, username, password)
}

func (f fakeIdentityProvider) GetName() string { return "ldap" }

// --- Fake UserRepository ---

type fakeUserRepo struct {
	countFunc         func(ctx context.Context, opts ...repository.QueryOption) (int, error)
	getListFunc       func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[user.User], error)
	getByIDFunc       func(ctx context.Context, id int64) (meta.WithMeta[user.User], error)
	getByUsernameFunc func(ctx context.Context, username string) (meta.WithMeta[user.User], error)
	createFunc        func(ctx context.Context, u user.User) (meta.WithMeta[user.User], error)
	updateFunc        func(ctx context.Context, u user.User, fields ...repository.UserField) error
	deleteFunc        func(ctx context.Context, id int64) error
}

func (f fakeUserRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	if f.countFunc != nil {
		return f.countFunc(ctx, opts...)
	}
	panic("Count not implemented")
}

func (f fakeUserRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[user.User]], error) {
	if f.getListFunc != nil {
		items, err := f.getListFunc(ctx, opts...)
		if err != nil {
			return repository.PaginatedList[meta.WithMeta[user.User]]{}, err
		}
		spec := repository.NewQuerySpec(opts...)
		return repository.PaginatedList[meta.WithMeta[user.User]]{
			Page:     spec.Page,
			PageSize: spec.PageSize,
			Items:    items,
		}, nil
	}
	panic("GetList not implemented")
}

func (f fakeUserRepo) GetByID(ctx context.Context, id int64) (meta.WithMeta[user.User], error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeUserRepo) GetByUsername(ctx context.Context, username string) (meta.WithMeta[user.User], error) {
	if f.getByUsernameFunc != nil {
		return f.getByUsernameFunc(ctx, username)
	}
	panic("GetByUsername not implemented")
}

func (f fakeUserRepo) Create(ctx context.Context, u user.User) (meta.WithMeta[user.User], error) {
	if f.createFunc != nil {
		return f.createFunc(ctx, u)
	}
	panic("Create not implemented")
}

func (f fakeUserRepo) Update(ctx context.Context, u user.User, fields ...repository.UserField) error {
	if f.updateFunc != nil {
		return f.updateFunc(ctx, u, fields...)
	}
	panic("Update not implemented")
}

func (f fakeUserRepo) Delete(ctx context.Context, id int64) error {
	if f.deleteFunc != nil {
		return f.deleteFunc(ctx, id)
	}
	panic("Delete not implemented")
}

// --- Fake SessionRepository ---

type fakeSessionRepo struct {
	getByIDFunc      func(ctx context.Context, id string) (user.Session, error)
	createFunc       func(ctx context.Context, session user.Session) error
	deleteFunc       func(ctx context.Context, id string) error
	deleteByUserFunc func(ctx context.Context, userID int64) error
	deleteExpFunc    func(ctx context.Context) (int64, error)
}

func (f fakeSessionRepo) GetByID(ctx context.Context, id string) (user.Session, error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeSessionRepo) Create(ctx context.Context, session user.Session) error {
	if f.createFunc != nil {
		return f.createFunc(ctx, session)
	}
	panic("Create not implemented")
}

func (f fakeSessionRepo) Delete(ctx context.Context, id string) error {
	if f.deleteFunc != nil {
		return f.deleteFunc(ctx, id)
	}
	panic("Delete not implemented")
}

func (f fakeSessionRepo) DeleteByUserID(ctx context.Context, userID int64) error {
	if f.deleteByUserFunc != nil {
		return f.deleteByUserFunc(ctx, userID)
	}
	panic("DeleteByUserID not implemented")
}

func (f fakeSessionRepo) DeleteExpired(ctx context.Context) (int64, error) {
	if f.deleteExpFunc != nil {
		return f.deleteExpFunc(ctx)
	}
	panic("DeleteExpired not implemented")
}

// --- Fake AuthUoW ---

type fakeAuthUoW struct {
	userRepo     repository.UserRepository
	sessionRepo  repository.SessionRepository
	apiTokenRepo repository.ApiTokenRepository
	teamRepo     repository.TeamRepository
	settingsRepo repository.SettingsRepository
}

func (u fakeAuthUoW) Begin(ctx context.Context) error    { return nil }
func (u fakeAuthUoW) Commit(ctx context.Context) error   { return nil }
func (u fakeAuthUoW) Rollback(ctx context.Context) error { return nil }

func (u fakeAuthUoW) UserRepo() repository.UserRepository         { return u.userRepo }
func (u fakeAuthUoW) SessionRepo() repository.SessionRepository   { return u.sessionRepo }
func (u fakeAuthUoW) ApiTokenRepo() repository.ApiTokenRepository { return u.apiTokenRepo }
func (u fakeAuthUoW) TeamRepo() repository.TeamRepository         { return u.teamRepo }
func (u fakeAuthUoW) SettingsRepo() repository.SettingsRepository { return u.settingsRepo }

func fakeWithAuthUoW(uow AuthUoW, err error) withAuthUoW {
	return func(ctx context.Context, fn func(AuthUoW) error) error {
		if err != nil {
			return err
		}
		return fn(uow)
	}
}

// --- Fake UserUoW ---

type fakeUserUoW struct {
	userRepo repository.UserRepository
	teamRepo repository.TeamRepository
}

func (u fakeUserUoW) Begin(ctx context.Context) error    { return nil }
func (u fakeUserUoW) Commit(ctx context.Context) error   { return nil }
func (u fakeUserUoW) Rollback(ctx context.Context) error { return nil }

func (u fakeUserUoW) UserRepo() repository.UserRepository { return u.userRepo }
func (u fakeUserUoW) TeamRepo() repository.TeamRepository { return u.teamRepo }

func fakeWithUserUoW(uow UserUoW, err error) withUserUoW {
	return func(ctx context.Context, fn func(UserUoW) error) error {
		if err != nil {
			return err
		}
		return fn(uow)
	}
}

// --- Fake TeamRepository ---

type fakeTeamRepo struct {
	countFunc                 func(ctx context.Context, opts ...repository.QueryOption) (int, error)
	getListFunc               func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[team.Team], error)
	getByIDFunc               func(ctx context.Context, id int64) (meta.WithMeta[team.Team], error)
	createFunc                func(ctx context.Context, t team.Team) (meta.WithMeta[team.Team], error)
	updateFunc                func(ctx context.Context, t team.Team, fields ...repository.TeamField) error
	getDeletePreviewFunc      func(ctx context.Context, id int64) (meta.DeletePreviewImpact, error)
	deleteFunc                func(ctx context.Context, id int64) error
	getMembersFunc            func(ctx context.Context, teamID int64) ([]meta.WithMeta[user.User], error)
	addMembersFunc            func(ctx context.Context, memberships []repository.TeamMembership) error
	removeMembersFunc         func(ctx context.Context, memberships []repository.TeamMembership) error
	getTeamLinksByUserIDsFunc func(ctx context.Context, userIDs []int64) (map[int64][]meta.Link, error)
	bulkCreateFunc            func(ctx context.Context, teams []team.Team) error
}

func (f fakeTeamRepo) BulkCreate(ctx context.Context, teams []team.Team) error {
	if f.bulkCreateFunc != nil {
		return f.bulkCreateFunc(ctx, teams)
	}
	panic("BulkCreate not implemented")
}

func (f fakeTeamRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	if f.countFunc != nil {
		return f.countFunc(ctx, opts...)
	}
	panic("Count not implemented")
}

func (f fakeTeamRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[team.Team]], error) {
	if f.getListFunc != nil {
		items, err := f.getListFunc(ctx, opts...)
		if err != nil {
			return repository.PaginatedList[meta.WithMeta[team.Team]]{}, err
		}
		spec := repository.NewQuerySpec(opts...)
		return repository.PaginatedList[meta.WithMeta[team.Team]]{
			Page:     spec.Page,
			PageSize: spec.PageSize,
			Items:    items,
		}, nil
	}
	panic("GetList not implemented")
}

func (f fakeTeamRepo) GetByID(ctx context.Context, id int64) (meta.WithMeta[team.Team], error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeTeamRepo) Create(ctx context.Context, t team.Team) (meta.WithMeta[team.Team], error) {
	if f.createFunc != nil {
		return f.createFunc(ctx, t)
	}
	panic("Create not implemented")
}

func (f fakeTeamRepo) Update(ctx context.Context, t team.Team, fields ...repository.TeamField) error {
	if f.updateFunc != nil {
		return f.updateFunc(ctx, t, fields...)
	}
	panic("Update not implemented")
}

func (f fakeTeamRepo) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	if f.getDeletePreviewFunc != nil {
		return f.getDeletePreviewFunc(ctx, id)
	}
	panic("GetDeletePreview not implemented")
}

func (f fakeTeamRepo) Delete(ctx context.Context, id int64) error {
	if f.deleteFunc != nil {
		return f.deleteFunc(ctx, id)
	}
	panic("Delete not implemented")
}

func (f fakeTeamRepo) GetMembers(ctx context.Context, teamID int64) ([]meta.WithMeta[user.User], error) {
	if f.getMembersFunc != nil {
		return f.getMembersFunc(ctx, teamID)
	}
	panic("GetMembers not implemented")
}

func (f fakeTeamRepo) AddMembers(ctx context.Context, memberships []repository.TeamMembership) error {
	if f.addMembersFunc != nil {
		return f.addMembersFunc(ctx, memberships)
	}
	panic("AddMembers not implemented")
}

func (f fakeTeamRepo) RemoveMembers(ctx context.Context, memberships []repository.TeamMembership) error {
	if f.removeMembersFunc != nil {
		return f.removeMembersFunc(ctx, memberships)
	}
	panic("RemoveMembers not implemented")
}

func (f fakeTeamRepo) GetTeamLinksByUserIDs(
	ctx context.Context,
	userIDs []int64,
) (map[int64][]meta.Link, error) {
	if f.getTeamLinksByUserIDsFunc != nil {
		return f.getTeamLinksByUserIDsFunc(ctx, userIDs)
	}
	panic("GetTeamLinksByUserIDs not implemented")
}

// --- Fake TeamUoW ---

type fakeTeamUoW struct {
	teamRepo repository.TeamRepository
}

func (u fakeTeamUoW) Begin(ctx context.Context) error    { return nil }
func (u fakeTeamUoW) Commit(ctx context.Context) error   { return nil }
func (u fakeTeamUoW) Rollback(ctx context.Context) error { return nil }

func (u fakeTeamUoW) TeamRepo() repository.TeamRepository { return u.teamRepo }

func fakeWithTeamUoW(uow TeamUoW, err error) withTeamUoW {
	return func(ctx context.Context, fn func(TeamUoW) error) error {
		if err != nil {
			return err
		}
		return fn(uow)
	}
}
