package auth

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/team"
	"github.com/amyasnikov/infrabuf/internal/service/authz"
)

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
