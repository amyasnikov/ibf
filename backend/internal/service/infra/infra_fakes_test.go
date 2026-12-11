package infra

import (
	"context"

	domaininfra "github.com/amyasnikov/ibf/internal/domain/infra"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/ports/repository"
)

type fakeInfraRepo struct {
	repository.InfraRepository
	countFunc   func(ctx context.Context, opts ...repository.QueryOption) (int, error)
	getListFunc func(
		ctx context.Context,
		opts ...repository.QueryOption,
	) ([]meta.WithMeta[domaininfra.Infra], error)
	getByIDFunc          func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.Infra], error)
	createFunc           func(ctx context.Context, i domaininfra.Infra) (meta.WithMeta[domaininfra.Infra], error)
	updateFunc           func(ctx context.Context, i domaininfra.Infra, fields ...repository.InfraField) error
	getDeletePreviewFunc func(ctx context.Context, id int64) (meta.DeletePreviewImpact, error)
	deleteFunc           func(ctx context.Context, id int64) error
	lockForUpdateFunc    func(ctx context.Context, id int64) error
}

func (f fakeInfraRepo) FindLockedScope(context.Context, int64) (int64, meta.Link, error) {
	return 0, meta.EmptyLink, nil
}

func (f fakeInfraRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	if f.countFunc != nil {
		return f.countFunc(ctx, opts...)
	}
	panic("Count not implemented")
}

func (f fakeInfraRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[domaininfra.Infra]], error) {
	if f.getListFunc != nil {
		items, err := f.getListFunc(ctx, opts...)
		if err != nil {
			return repository.PaginatedList[meta.WithMeta[domaininfra.Infra]]{}, err
		}
		spec := repository.NewQuerySpec(opts...)
		return repository.PaginatedList[meta.WithMeta[domaininfra.Infra]]{
			Page:     spec.Page,
			PageSize: spec.PageSize,
			Items:    items,
		}, nil
	}
	panic("GetList not implemented")
}

func (f fakeInfraRepo) GetByID(ctx context.Context, id int64) (meta.WithMeta[domaininfra.Infra], error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeInfraRepo) Create(
	ctx context.Context,
	i domaininfra.Infra,
) (meta.WithMeta[domaininfra.Infra], error) {
	if f.createFunc != nil {
		return f.createFunc(ctx, i)
	}
	panic("Create not implemented")
}

func (f fakeInfraRepo) Update(
	ctx context.Context,
	i domaininfra.Infra,
	fields ...repository.InfraField,
) error {
	if f.updateFunc != nil {
		return f.updateFunc(ctx, i, fields...)
	}
	panic("Update not implemented")
}

func (f fakeInfraRepo) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	if f.getDeletePreviewFunc != nil {
		return f.getDeletePreviewFunc(ctx, id)
	}
	panic("GetDeletePreview not implemented")
}

func (f fakeInfraRepo) Delete(ctx context.Context, id int64) error {
	if f.deleteFunc != nil {
		return f.deleteFunc(ctx, id)
	}
	panic("Delete not implemented")
}

func (f fakeInfraRepo) LockForUpdate(ctx context.Context, id int64) error {
	if f.lockForUpdateFunc != nil {
		return f.lockForUpdateFunc(ctx, id)
	}
	return nil
}

func (f fakeInfraRepo) ApplyDataSourceRefCountDelta(
	ctx context.Context,
	infraID int64,
	oldRefs, newRefs []int64,
) error {
	return nil
}

type fakeInfraUoW struct {
	teamRepo       repository.TeamRepository
	infraRepo      repository.InfraRepository
	permissionRepo repository.PermissionRepository
}

func (u fakeInfraUoW) AuditRepo() repository.AuditRepository {
	return fakeScopeAuditRepo{}
}

func (u fakeInfraUoW) Begin(ctx context.Context) error    { return nil }
func (u fakeInfraUoW) Commit(ctx context.Context) error   { return nil }
func (u fakeInfraUoW) Rollback(ctx context.Context) error { return nil }

func (u fakeInfraUoW) TeamRepo() repository.TeamRepository {
	return u.teamRepo
}

func (u fakeInfraUoW) InfraRepo() repository.InfraRepository {
	return u.infraRepo
}

func (u fakeInfraUoW) PermissionRepo() repository.PermissionRepository {
	return u.permissionRepo
}

func fakeWithInfraUoW(uow InfraUoW, err error) withInfraUoW {
	return func(ctx context.Context, fn func(InfraUoW) error) error {
		if err != nil {
			return err
		}
		return fn(uow)
	}
}
