package provider

import (
	"context"

	domainjob "github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	domainprovider "github.com/amyasnikov/iacinator/internal/domain/provider"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	portsjobrunner "github.com/amyasnikov/iacinator/internal/ports/jobrunner"
	portslogger "github.com/amyasnikov/iacinator/internal/ports/logger"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service/authz"
)

type fakeProviderTypeRepo struct {
	countFunc        func(ctx context.Context, opts ...repository.QueryOption) (int, error)
	getListFunc      func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[domainprovider.ProviderType], error)
	getByIDFunc      func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error)
	createFunc       func(ctx context.Context, infraID int64, pt domainprovider.ProviderType) (meta.WithMeta[domainprovider.ProviderType], error)
	updateFunc       func(ctx context.Context, pt domainprovider.ProviderType) error
	updateFieldsFunc func(ctx context.Context, id int64, fields ...repository.Field) error
	deleteFunc       func(ctx context.Context, id int64) error
}

func (f fakeProviderTypeRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	if f.countFunc != nil {
		return f.countFunc(ctx, opts...)
	}
	panic("Count not implemented")
}

func (f fakeProviderTypeRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) ([]meta.WithMeta[domainprovider.ProviderType], error) {
	if f.getListFunc != nil {
		return f.getListFunc(ctx, opts...)
	}
	panic("GetList not implemented")
}

func (f fakeProviderTypeRepo) GetByID(
	ctx context.Context,
	id int64,
) (meta.WithMeta[domainprovider.ProviderType], error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeProviderTypeRepo) Create(
	ctx context.Context,
	infraID int64,
	pt domainprovider.ProviderType,
) (meta.WithMeta[domainprovider.ProviderType], error) {
	if f.createFunc != nil {
		return f.createFunc(ctx, infraID, pt)
	}
	panic("Create not implemented")
}

func (f fakeProviderTypeRepo) Update(ctx context.Context, pt domainprovider.ProviderType) error {
	if f.updateFunc != nil {
		return f.updateFunc(ctx, pt)
	}
	panic("Update not implemented")
}

func (f fakeProviderTypeRepo) UpdateFields(ctx context.Context, id int64, fields ...repository.Field) error {
	if f.updateFieldsFunc != nil {
		return f.updateFieldsFunc(ctx, id, fields...)
	}
	panic("UpdateFields not implemented")
}

func (f fakeProviderTypeRepo) Delete(ctx context.Context, id int64) error {
	if f.deleteFunc != nil {
		return f.deleteFunc(ctx, id)
	}
	panic("Delete not implemented")
}

type fakeProviderTypeUoW struct {
	providerTypeRepo repository.ProviderTypeRepository
	permissionRepo   repository.PermissionRepository
}

func (u fakeProviderTypeUoW) Begin(ctx context.Context) error    { return nil }
func (u fakeProviderTypeUoW) Commit(ctx context.Context) error   { return nil }
func (u fakeProviderTypeUoW) Rollback(ctx context.Context) error { return nil }

func (u fakeProviderTypeUoW) ProviderTypeRepo() repository.ProviderTypeRepository {
	return u.providerTypeRepo
}

func (u fakeProviderTypeUoW) PermissionRepo() repository.PermissionRepository {
	return u.permissionRepo
}

func withProviderTypeUoW(uow ProviderTypeUoW, err error) WithProviderTypeUoW {
	return func(ctx context.Context, fn func(ProviderTypeUoW) error) error {
		if err != nil {
			return err
		}
		return fn(uow)
	}
}

type fakeJobRunner struct {
	runJobFunc func(ctx context.Context, args portsjobrunner.JobArgs) (domainjob.Job, error)
}

func (f fakeJobRunner) RunJob(ctx context.Context, args portsjobrunner.JobArgs) (domainjob.Job, error) {
	if f.runJobFunc != nil {
		return f.runJobFunc(ctx, args)
	}
	panic("RunJob not implemented")
}

type fakeLogger struct {
	infos    []string
	warnings []string
	errors   []string
}

func (l *fakeLogger) Info(message string, extra ...any) {
	l.infos = append(l.infos, message)
}

func (l *fakeLogger) Warning(message string, extra ...any) {
	l.warnings = append(l.warnings, message)
}

func (l *fakeLogger) Error(message string, extra ...any) {
	l.errors = append(l.errors, message)
}

type fakeAuthorizer struct {
	requireOwnerFunc func(
		ctx context.Context,
		repo repository.PermissionRepository,
		caller user.User,
		entity authz.Entity,
		opts ...authz.AuthorizerOption,
	) error
	requireAnyGranteeFunc func(
		ctx context.Context,
		repo repository.PermissionRepository,
		caller user.User,
		entity authz.Entity,
		opts ...authz.AuthorizerOption,
	) error
}

func (f fakeAuthorizer) RequireOwner(
	ctx context.Context,
	repo repository.PermissionRepository,
	caller user.User,
	entity authz.Entity,
	opts ...authz.AuthorizerOption,
) error {
	if f.requireOwnerFunc != nil {
		return f.requireOwnerFunc(ctx, repo, caller, entity, opts...)
	}
	return nil
}

func (f fakeAuthorizer) RequireAnyGrantee(
	ctx context.Context,
	repo repository.PermissionRepository,
	caller user.User,
	entity authz.Entity,
	opts ...authz.AuthorizerOption,
) error {
	if f.requireAnyGranteeFunc != nil {
		return f.requireAnyGranteeFunc(ctx, repo, caller, entity, opts...)
	}
	return nil
}

var _ portslogger.Logger = (*fakeLogger)(nil)
