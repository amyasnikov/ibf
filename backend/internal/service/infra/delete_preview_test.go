package infra

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service/authz"
)

func TestInfraService_DeletePreview(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var authorized bool
	impact := meta.DeletePreviewImpact{
		PreventingDeletion: meta.DeletePreviewSection{
			Entities: []meta.DeletePreviewEntity{
				{Entity: meta.EntityTypeProviderType, Items: []meta.Link{{ID: 20, Name: "aws"}}},
			},
		},
		CascadeDeleted: meta.DeletePreviewSection{
			Entities: []meta.DeletePreviewEntity{
				{Entity: meta.EntityTypeInfraTenant, Items: []meta.Link{{ID: 30, Name: "prod"}}},
			},
		},
	}
	repo := fakeInfraRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.Infra], error) {
			return meta.NewMeta(domaininfra.Infra{ID: id, Name: "core"}, now, now), nil
		},
		getDeletePreviewFunc: func(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
			assert.True(t, authorized)
			assert.Equal(t, int64(10), id)
			return impact, nil
		},
	}
	uow := fakeInfraUoW{infraRepo: repo}
	svc := NewInfraService(
		fakeWithInfraUoW(uow, nil),
		fakeWithInfraUoW(uow, nil),
		fakeTenantAuthorizer{
			requireOwnerFunc: func(
				ctx context.Context,
				repo repository.PermissionRepository,
				caller user.User,
				entity authz.Entity,
				opts ...authz.AuthorizerOption,
			) error {
				authorized = true
				assert.Equal(t, meta.EntityTypeInfra, entity.GetType())
				assert.Equal(t, int64(10), entity.GetID())
				return nil
			},
		},
	)

	res, err := svc.DeletePreview(ctx, infraSuperuserCaller, 10)
	assert.NoError(t, err)
	assert.Equal(t, meta.DeletePreviewTarget{Entity: meta.EntityTypeInfra, ID: 10, Name: "core"}, res.Target)
	assert.False(t, res.CanDelete)
	assert.Equal(t, 1, res.PreventingDeletion.Total)
	assert.Equal(t, 1, res.CascadeDeleted.Total)
}

func TestInfraTenantService_DeletePreview(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var authorized bool
	impact := meta.DeletePreviewImpact{
		CascadeDeleted: meta.DeletePreviewSection{
			Entities: []meta.DeletePreviewEntity{
				{Entity: meta.EntityTypeBlock, Items: []meta.Link{{ID: 20, Name: "app"}, {ID: 21, Name: "db"}}},
			},
		},
	}
	repo := fakeInfraTenantRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraTenant], error) {
			return meta.NewMeta(domaininfra.InfraTenant{ID: id, Name: "prod"}, now, now), nil
		},
		getDeletePreviewFunc: func(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
			assert.True(t, authorized)
			assert.Equal(t, int64(10), id)
			return impact, nil
		},
	}
	uow := fakeInfraTenantUoW{tenantRepo: repo}
	svc := NewInfraTenantService(
		fakeWithInfraTenantUoW(uow, nil),
		fakeWithInfraTenantUoW(uow, nil),
		nil,
		fakeTenantAuthorizer{
			requireOwnerFunc: func(
				ctx context.Context,
				repo repository.PermissionRepository,
				caller user.User,
				entity authz.Entity,
				opts ...authz.AuthorizerOption,
			) error {
				authorized = true
				assert.Equal(t, meta.EntityTypeInfraTenant, entity.GetType())
				assert.Equal(t, int64(10), entity.GetID())
				return nil
			},
		},
	)

	res, err := svc.DeletePreview(ctx, infraTenantCaller, 10)
	assert.NoError(t, err)
	assert.Equal(t, meta.DeletePreviewTarget{Entity: meta.EntityTypeInfraTenant, ID: 10, Name: "prod"}, res.Target)
	assert.True(t, res.CanDelete)
	assert.Equal(t, 0, res.PreventingDeletion.Total)
	assert.Equal(t, 2, res.CascadeDeleted.Total)
	assert.Equal(t, 2, res.CascadeDeleted.Entities[0].Total)
}
