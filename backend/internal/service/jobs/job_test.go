package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	domainjob "github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service/authz"
)

var jobSuperuserCaller = user.User{ID: 1, IsSuperuser: true}

func TestJobService_GetByID(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2026, 2, 3, 12, 0, 0, 0, time.UTC)
	argsJSON, err := json.Marshal(map[string]any{"source_id": 10})
	assert.NoError(t, err)

	repo := fakeJobRepo{
		getByIDFunc: func(ctx context.Context, id int64) (domainjob.Job, error) {
			return domainjob.Job{
				ID:        id,
				Workflow:  domainjob.WorkflowDSSync,
				Status:    domainjob.JobStatusRunning,
				Arguments: argsJSON,
				Logs: []domainjob.LogMessage{
					{
						Timestamp: now,
						Message:   "started",
						Level:     domainjob.LogLevelInfo,
						Extra:     map[string]any{"key": "val"},
					},
				},
			}, nil
		},
	}
	uow := fakeJobUoW{jobRepo: repo}
	service := NewJobService(fakeWithJobUoW(uow, nil), fakeWithJobUoW(uow, nil), authz.NewAuthorizer(false))

	res, err := service.GetByID(ctx, 5)
	assert.NoError(t, err)
	assert.Equal(t, int64(5), res.ID)
	assert.Equal(t, "datasource_sync", res.Workflow)
	assert.Equal(t, "running", res.Status)
	assert.Equal(t, map[string]any{"source_id": float64(10)}, res.Arguments)
	if assert.Len(t, res.Logs, 1) {
		assert.Equal(t, now, res.Logs[0].Timestamp)
		assert.Equal(t, "started", res.Logs[0].Message)
		assert.Equal(t, "info", res.Logs[0].Level)
		assert.Equal(t, map[string]any{"key": "val"}, res.Logs[0].Extra)
	}
}

func TestJobService_GetByIDPropagatesRepoError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := fakeJobRepo{
		getByIDFunc: func(ctx context.Context, id int64) (domainjob.Job, error) {
			return domainjob.Job{}, errors.New("get failed")
		},
	}
	uow := fakeJobUoW{jobRepo: repo}
	service := NewJobService(fakeWithJobUoW(uow, nil), fakeWithJobUoW(uow, nil), authz.NewAuthorizer(false))

	_, err := service.GetByID(ctx, 1)
	assert.ErrorContains(t, err, "get failed")
}

func TestJobService_GetByIDRejectsInvalidArguments(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := fakeJobRepo{
		getByIDFunc: func(ctx context.Context, id int64) (domainjob.Job, error) {
			return domainjob.Job{
				ID:        id,
				Workflow:  domainjob.WorkflowDSSync,
				Status:    domainjob.JobStatusPending,
				Arguments: []byte("{bad"),
			}, nil
		},
	}
	uow := fakeJobUoW{jobRepo: repo}
	service := NewJobService(fakeWithJobUoW(uow, nil), fakeWithJobUoW(uow, nil), authz.NewAuthorizer(false))

	_, err := service.GetByID(ctx, 1)
	assert.ErrorContains(t, err, "failed to unmarshal job arguments")
}

func TestJobService_GetAllPage(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	argsJSON, err := json.Marshal(map[string]any{"source_id": 10})
	assert.NoError(t, err)

	items := []domainjob.Job{
		{ID: 1, Workflow: domainjob.WorkflowDSSync, Status: domainjob.JobStatusPending, Arguments: argsJSON},
		{ID: 2, Workflow: domainjob.WorkflowDSSync, Status: domainjob.JobStatusCompleted, Arguments: argsJSON},
	}
	repo := fakeJobRepo{
		getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]domainjob.Job, error) {
			return items, nil
		},
		countFunc: func(ctx context.Context, opts ...repository.QueryOption) (int, error) {
			return len(items), nil
		},
	}
	uow := fakeJobUoW{jobRepo: repo}
	service := NewJobService(fakeWithJobUoW(uow, nil), fakeWithJobUoW(uow, nil), authz.NewAuthorizer(false))

	res, err := service.GetAllPage(ctx, repository.WithPage(2), repository.WithPageSize(25))
	assert.NoError(t, err)
	assert.Equal(t, len(items), res.Total)
	assert.True(t, res.LastPage) // page 2 * size 25 >= total 2
	assert.Len(t, res.Items, 2)
	assert.Equal(t, int64(1), res.Items[0].ID)
	assert.Equal(t, "pending", res.Items[0].Status)
	assert.Equal(t, "completed", res.Items[1].Status)

}

func TestJobService_GetAllPagePropagatesRepoError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := fakeJobRepo{
		getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]domainjob.Job, error) {
			return nil, errors.New("list failed")
		},
		countFunc: func(ctx context.Context, opts ...repository.QueryOption) (int, error) {
			return 0, nil
		},
	}
	uow := fakeJobUoW{jobRepo: repo}
	service := NewJobService(fakeWithJobUoW(uow, nil), fakeWithJobUoW(uow, nil), authz.NewAuthorizer(false))

	_, err := service.GetAllPage(ctx, repository.WithPage(1), repository.WithPageSize(10))
	assert.ErrorContains(t, err, "list failed")
}

func TestJobService_GetAllPageRejectsInvalidArguments(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	items := []domainjob.Job{
		{ID: 1, Workflow: domainjob.WorkflowDSSync, Status: domainjob.JobStatusPending, Arguments: []byte("{bad")},
	}
	repo := fakeJobRepo{
		getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]domainjob.Job, error) {
			return items, nil
		},
		countFunc: func(ctx context.Context, opts ...repository.QueryOption) (int, error) {
			return len(items), nil
		},
	}
	uow := fakeJobUoW{jobRepo: repo}
	service := NewJobService(fakeWithJobUoW(uow, nil), fakeWithJobUoW(uow, nil), authz.NewAuthorizer(false))

	_, err := service.GetAllPage(ctx, repository.WithPage(1), repository.WithPageSize(10))
	assert.ErrorContains(t, err, "failed to unmarshal job arguments")
}

func TestJobService_Delete(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	deletedID := int64(0)
	repo := fakeJobRepo{
		deleteFunc: func(ctx context.Context, id int64) error {
			deletedID = id
			return nil
		},
	}
	uow := fakeJobUoW{jobRepo: repo}
	service := NewJobService(fakeWithJobUoW(uow, nil), fakeWithJobUoW(uow, nil), authz.NewAuthorizer(false))

	err := service.Delete(ctx, jobSuperuserCaller, 44)
	assert.NoError(t, err)
	assert.Equal(t, int64(44), deletedID)
}

func TestJobService_DeletePropagatesError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := fakeJobRepo{
		deleteFunc: func(ctx context.Context, id int64) error {
			return errors.New("delete failed")
		},
	}
	uow := fakeJobUoW{jobRepo: repo}
	service := NewJobService(fakeWithJobUoW(uow, nil), fakeWithJobUoW(uow, nil), authz.NewAuthorizer(false))

	err := service.Delete(ctx, jobSuperuserCaller, 1)
	assert.ErrorContains(t, err, "delete failed")
}
