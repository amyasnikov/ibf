package block

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	domblock "github.com/amyasnikov/iacinator/internal/domain/block"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service/authz"
)

func TestBlockTemplateService_DeletePreview(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var authorized bool
	impact := meta.DeletePreviewImpact{
		PreventingDeletion: meta.DeletePreviewSection{
			Entities: []meta.DeletePreviewEntity{
				{Entity: meta.EntityTypeBlock, Items: []meta.Link{{ID: 20, Name: "network"}}},
			},
		},
	}
	repo := fakeBlockTemplateRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domblock.BlockTemplate], error) {
			tmpl := validDomainBlockTemplate()
			tmpl.ID = id
			return meta.NewMeta(tmpl, now, now), nil
		},
		getDeletePreviewFunc: func(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
			assert.True(t, authorized)
			assert.Equal(t, int64(10), id)
			return impact, nil
		},
	}
	svc := newBlockTemplateService(
		fakeBlockTemplateUoW{blockTemplateRepo: repo},
		fakeBlockTemplateAuthorizer{
			requireOwnerFunc: func(
				ctx context.Context,
				repo repository.PermissionRepository,
				caller user.User,
				entity authz.Entity,
				opts ...authz.AuthorizerOption,
			) error {
				authorized = true
				assert.Equal(t, meta.EntityTypeBlockTemplate, entity.GetType())
				assert.Equal(t, int64(10), entity.GetID())
				return nil
			},
		},
	)

	res, err := svc.DeletePreview(ctx, blockTemplateCaller, 10)
	assert.NoError(t, err)
	assert.Equal(t, meta.DeletePreviewTarget{Entity: meta.EntityTypeBlockTemplate, ID: 10, Name: "network"}, res.Target)
	assert.False(t, res.CanDelete)
	assert.Equal(t, 1, res.PreventingDeletion.Total)
	assert.Equal(t, 0, res.CascadeDeleted.Total)
}

func TestBlockService_DeletePreview(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var authorized bool
	impact := meta.DeletePreviewImpact{
		CascadeDeleted: meta.DeletePreviewSection{
			Entities: []meta.DeletePreviewEntity{
				{Entity: meta.EntityTypeJob, Items: []meta.Link{{ID: 20, Name: "deploy"}}},
			},
		},
	}
	repo := fakeBlockRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domblock.Block], error) {
			blk := validDomainBlock()
			blk.ID = id
			return meta.NewMeta(blk, now, now), nil
		},
		getDeletePreviewFunc: func(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
			assert.True(t, authorized)
			assert.Equal(t, int64(10), id)
			return impact, nil
		},
	}
	svc := newBlockService(
		fakeBlockUoW{blockRepo: repo},
		fakeBlockAuthorizer{
			requireTenantGranteeFunc: func(
				ctx context.Context,
				repo repository.PermissionRepository,
				caller user.User,
				entity authz.Entity,
				opts ...authz.AuthorizerOption,
			) error {
				authorized = true
				assert.Equal(t, meta.EntityTypeBlock, entity.GetType())
				assert.Equal(t, int64(10), entity.GetID())
				return nil
			},
		},
	)

	res, err := svc.DeletePreview(ctx, blockCaller, 10)
	assert.NoError(t, err)
	assert.Equal(t, meta.DeletePreviewTarget{Entity: meta.EntityTypeBlock, ID: 10, Name: "prd_network"}, res.Target)
	assert.True(t, res.CanDelete)
	assert.Equal(t, 0, res.PreventingDeletion.Total)
	assert.Equal(t, 1, res.CascadeDeleted.Total)
}
