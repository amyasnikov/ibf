package auth

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/team"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/service/authz"
)

func TestUserService_DeletePreviewEmpty(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	repo := fakeUserRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[user.User], error) {
			assert.Equal(t, int64(10), id)
			return meta.NewMeta(user.User{ID: id, Username: "alice"}, now, now), nil
		},
	}
	uow := fakeUserUoW{userRepo: repo}
	svc := NewUserService(fakeWithUserUoW(uow, nil), fakeWithUserUoW(uow, nil), authz.NewAuthorizer(false))

	res, err := svc.DeletePreview(ctx, user.User{ID: 1, IsSuperuser: true}, 10)
	assert.NoError(t, err)
	assert.Equal(t, meta.DeletePreviewTarget{
		Entity: meta.EntityTypeUser,
		ID:     10,
		Name:   "alice",
	}, res.Target)
	assert.True(t, res.CanDelete)
	assert.Equal(t, 0, res.PreventingDeletion.Total)
	assert.Empty(t, res.PreventingDeletion.Entities)
	assert.Equal(t, 0, res.CascadeDeleted.Total)
	assert.Empty(t, res.CascadeDeleted.Entities)
}

func TestTeamService_DeletePreview(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	impact := meta.DeletePreviewImpact{
		PreventingDeletion: meta.DeletePreviewSection{
			Entities: []meta.DeletePreviewEntity{
				{
					Entity: meta.EntityTypeInfra,
					Items:  []meta.Link{{ID: 20, Name: "core"}},
				},
			},
		},
		CascadeDeleted: meta.DeletePreviewSection{
			Entities: []meta.DeletePreviewEntity{
				{
					Entity: meta.EntityTypeUser,
					Items:  []meta.Link{{ID: 30, Name: "bob"}, {ID: 31, Name: "eve"}},
				},
			},
		},
	}
	repo := fakeTeamRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[team.Team], error) {
			assert.Equal(t, int64(10), id)
			return meta.NewMeta(team.Team{ID: id, ShortName: "PLAT", FullName: "Platform"}, now, now), nil
		},
		getDeletePreviewFunc: func(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
			assert.Equal(t, int64(10), id)
			return impact, nil
		},
	}
	uow := fakeTeamUoW{teamRepo: repo}
	svc := NewTeamService(fakeWithTeamUoW(uow, nil), fakeWithTeamUoW(uow, nil), authz.NewAuthorizer(false))

	res, err := svc.DeletePreview(ctx, teamSuperuserCaller, 10)
	assert.NoError(t, err)
	assert.Equal(t, meta.DeletePreviewTarget{
		Entity: meta.EntityTypeTeam,
		ID:     10,
		Name:   "PLAT",
	}, res.Target)
	assert.False(t, res.CanDelete)
	assert.Equal(t, 1, res.PreventingDeletion.Total)
	assert.Equal(t, 1, res.PreventingDeletion.Entities[0].Total)
	assert.Equal(t, 2, res.CascadeDeleted.Total)
	assert.Equal(t, 2, res.CascadeDeleted.Entities[0].Total)
}
