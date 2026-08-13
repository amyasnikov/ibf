package jobs

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	domainjob "github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/service/authz"
)

func TestJobService_DeletePreview(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	impact := meta.DeletePreviewImpact{
		CascadeDeleted: meta.DeletePreviewSection{
			Entities: []meta.DeletePreviewEntity{
				{Entity: meta.EntityTypeBlock, Items: []meta.Link{{ID: 20, Name: "network"}}},
			},
		},
	}
	repo := fakeJobRepo{
		getByIDFunc: func(ctx context.Context, id int64) (domainjob.Job, error) {
			assert.Equal(t, int64(10), id)
			return domainjob.Job{
				ID: id, Workflow: domainjob.WorkflowDSSync, Status: domainjob.JobStatusCompleted,
				OwnerTeams: []int64{9},
			}, nil
		},
		getDeletePreviewFunc: func(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
			assert.Equal(t, int64(10), id)
			return impact, nil
		},
	}
	uow := fakeJobUoW{
		jobRepo: repo,
		permissionRepo: fakeJobPermissionRepo{isUserInTeamsFunc: func(
			_ context.Context, userID int64, teamIDs ...int64,
		) (bool, error) {
			return userID == 3 && len(teamIDs) == 1 && teamIDs[0] == 9, nil
		}},
	}
	svc := NewJobService(fakeWithJobUoW(uow, nil), fakeWithJobUoW(uow, nil), authz.NewAuthorizer(false))

	res, err := svc.DeletePreview(ctx, user.User{ID: 3}, 10)
	assert.NoError(t, err)
	assert.Equal(t, meta.DeletePreviewTarget{Entity: meta.EntityTypeJob, ID: 10, Name: "datasource_sync"}, res.Target)
	assert.True(t, res.CanDelete)
	assert.Equal(t, 0, res.PreventingDeletion.Total)
	assert.Equal(t, 1, res.CascadeDeleted.Total)
}
