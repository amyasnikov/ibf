package provider

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	domainprovider "github.com/amyasnikov/iacinator/internal/domain/provider"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service/authz"
)

func TestProviderService_DeletePreview(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var authorized bool
	impact := meta.DeletePreviewImpact{
		CascadeDeleted: meta.DeletePreviewSection{
			Entities: []meta.DeletePreviewEntity{
				{Entity: meta.EntityTypeBlock, Items: []meta.Link{{ID: 20, Name: "network"}}},
			},
		},
	}
	repo := fakeProviderRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.Provider], error) {
			return meta.NewMeta(domainprovider.Provider{ID: id, Name: "aws-main"}, now, now), nil
		},
		getDeletePreviewFunc: func(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
			assert.True(t, authorized)
			assert.Equal(t, int64(10), id)
			return impact, nil
		},
	}
	uow := fakeProviderUoW{providerRepo: repo}
	svc := NewProviderService(
		fakeWithProviderUoW(uow, nil),
		fakeWithProviderUoW(uow, nil),
		fakeAuthorizer{
			requireOwnerFunc: func(
				ctx context.Context,
				repo repository.PermissionRepository,
				caller user.User,
				entity authz.Entity,
				opts ...authz.AuthorizerOption,
			) error {
				authorized = true
				assert.Equal(t, meta.EntityTypeProvider, entity.GetType())
				assert.Equal(t, int64(10), entity.GetID())
				return nil
			},
		},
	)

	res, err := svc.DeletePreview(ctx, providerCaller, 10)
	assert.NoError(t, err)
	assert.Equal(t, meta.DeletePreviewTarget{Entity: meta.EntityTypeProvider, ID: 10, Name: "aws-main"}, res.Target)
	assert.True(t, res.CanDelete)
	assert.Equal(t, 0, res.PreventingDeletion.Total)
	assert.Equal(t, 1, res.CascadeDeleted.Total)
}

func TestProviderTypeService_DeletePreview(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var authorized bool
	impact := meta.DeletePreviewImpact{
		PreventingDeletion: meta.DeletePreviewSection{
			Entities: []meta.DeletePreviewEntity{
				{Entity: meta.EntityTypeProvider, Items: []meta.Link{{ID: 20, Name: "aws-main"}}},
			},
		},
	}
	repo := fakeProviderTypeRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error) {
			return meta.NewMeta(domainprovider.ProviderType{ID: id, Name: "aws"}, now, now), nil
		},
		getDeletePreviewFunc: func(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
			assert.True(t, authorized)
			assert.Equal(t, int64(10), id)
			return impact, nil
		},
	}
	uow := fakeProviderTypeUoW{providerTypeRepo: repo}
	svc := NewProviderTypeService(
		fakeWithProviderTypeUoW(uow, nil),
		fakeWithProviderTypeUoW(uow, nil),
		fakeJobRunner{},
		fakeAuthorizer{
			requireOwnerFunc: func(
				ctx context.Context,
				repo repository.PermissionRepository,
				caller user.User,
				entity authz.Entity,
				opts ...authz.AuthorizerOption,
			) error {
				authorized = true
				assert.Equal(t, meta.EntityTypeProviderType, entity.GetType())
				assert.Equal(t, int64(10), entity.GetID())
				return nil
			},
		},
	)

	res, err := svc.DeletePreview(ctx, providerSuperuserCaller, 10)
	assert.NoError(t, err)
	assert.Equal(t, meta.DeletePreviewTarget{Entity: meta.EntityTypeProviderType, ID: 10, Name: "aws"}, res.Target)
	assert.False(t, res.CanDelete)
	assert.Equal(t, 1, res.PreventingDeletion.Total)
	assert.Equal(t, 0, res.CascadeDeleted.Total)
}
