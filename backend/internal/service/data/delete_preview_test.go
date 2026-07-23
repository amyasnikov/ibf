package data

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service/authz"
)

func TestDataSourceService_DeletePreview(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var authorized bool
	impact := meta.DeletePreviewImpact{
		PreventingDeletion: meta.DeletePreviewSection{
			Entities: []meta.DeletePreviewEntity{
				{Entity: meta.EntityTypeBlockTemplate, Items: []meta.Link{{ID: 20, Name: "network"}}},
			},
		},
		CascadeDeleted: meta.DeletePreviewSection{
			Entities: []meta.DeletePreviewEntity{
				{Entity: meta.EntityTypeDataFile, Items: []meta.Link{{ID: 30, Name: "main.tf"}}},
			},
		},
	}
	repo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return meta.NewMeta(datasource.GenericDataSource{
				ID:   id,
				Name: "modules",
				Type: datasource.DataSourceTypeLocal,
			}, now, now), nil
		},
		getDeletePreviewFunc: func(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
			assert.True(t, authorized)
			assert.Equal(t, int64(10), id)
			return impact, nil
		},
	}
	uow := fakeDataSourceUoW{dataSourceRepo: repo}
	svc := NewDataSourceService(
		fakeWithDataSourceUoW(uow, nil),
		fakeWithDataSourceUoW(uow, nil),
		fakeJobRunner{},
		fakeDataAuthorizer{
			requireOwnerFunc: func(
				ctx context.Context,
				repo repository.PermissionRepository,
				caller user.User,
				entity authz.Entity,
				opts ...authz.AuthorizerOption,
			) error {
				authorized = true
				assert.Equal(t, meta.EntityTypeDataSource, entity.GetType())
				assert.Equal(t, int64(10), entity.GetID())
				return nil
			},
		},
	)

	res, err := svc.DeletePreview(ctx, superuserCaller, 10)
	assert.NoError(t, err)
	assert.Equal(t, meta.DeletePreviewTarget{Entity: meta.EntityTypeDataSource, ID: 10, Name: "modules"}, res.Target)
	assert.False(t, res.CanDelete)
	assert.Equal(t, 1, res.PreventingDeletion.Total)
	assert.Equal(t, 1, res.CascadeDeleted.Total)
}

func TestDataFileService_DeletePreview(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var authorized bool
	impact := meta.DeletePreviewImpact{
		CascadeDeleted: meta.DeletePreviewSection{
			Entities: []meta.DeletePreviewEntity{
				{Entity: meta.EntityTypeBlock, Items: []meta.Link{{ID: 20, Name: "app"}}},
			},
		},
	}
	dataFileRepo := fakeDataFileRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.DataFile], error) {
			return newDataFileMeta(datasource.DataFile{ID: id, Path: "main.tf"}, 11, now, now), nil
		},
		getDeletePreviewFunc: func(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
			assert.True(t, authorized)
			assert.Equal(t, int64(10), id)
			return impact, nil
		},
	}
	dataSourceRepo := fakeDataSourceRepo{
		getByDataFileIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			assert.Equal(t, int64(10), id)
			return meta.NewMeta(datasource.GenericDataSource{
				ID:   11,
				Name: "modules",
				Type: datasource.DataSourceTypeLocal,
			}, now, now), nil
		},
	}
	uow := fakeDataFileUoW{dataFileRepo: dataFileRepo, dataSourceRepo: dataSourceRepo}
	svc := NewDataFileService(
		fakeWithDataFileUoW(uow, nil),
		fakeWithDataFileUoW(uow, nil),
		fakeDataAuthorizer{
			requireOwnerFunc: func(
				ctx context.Context,
				repo repository.PermissionRepository,
				caller user.User,
				entity authz.Entity,
				opts ...authz.AuthorizerOption,
			) error {
				authorized = true
				assert.Equal(t, meta.EntityTypeDataFile, entity.GetType())
				assert.Equal(t, int64(10), entity.GetID())
				return nil
			},
		},
	)

	res, err := svc.DeletePreview(ctx, superuserCaller, 10)
	assert.NoError(t, err)
	assert.Equal(t, meta.DeletePreviewTarget{Entity: meta.EntityTypeDataFile, ID: 10, Name: "main.tf"}, res.Target)
	assert.True(t, res.CanDelete)
	assert.Equal(t, 0, res.PreventingDeletion.Total)
	assert.Equal(t, 1, res.CascadeDeleted.Total)
}

type fakeDataAuthorizer struct {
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

func (f fakeDataAuthorizer) RequireOwner(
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

func (f fakeDataAuthorizer) RequireAnyGrantee(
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
