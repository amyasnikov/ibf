package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/amyasnikov/ibf/internal/api/rest/queryparams"
	domainjob "github.com/amyasnikov/ibf/internal/domain/job"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/domain/user"
	"github.com/amyasnikov/ibf/internal/ports/repository"
	"github.com/amyasnikov/ibf/internal/service/authz"
)

var jobSuperuserCaller = user.User{ID: 1, IsSuperuser: true}

func TestJobService_GetByID(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2026, 2, 3, 12, 0, 0, 0, time.UTC)
	argsJSON, err := json.Marshal(map[string]any{"source_id": 10})
	assert.NoError(t, err)
	outputJSON, err := json.Marshal(map[string]any{"text": "planned"})
	assert.NoError(t, err)

	repo := fakeJobRepo{
		getByIDFunc: func(ctx context.Context, id int64) (domainjob.Job, error) {
			return domainjob.Job{
				ID:        id,
				Workflow:  domainjob.WorkflowDSSync,
				Status:    domainjob.JobStatusRunning,
				Arguments: argsJSON,
				Output:    outputJSON,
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

	res, err := service.GetByID(ctx, jobSuperuserCaller, 5)
	assert.NoError(t, err)
	assert.Equal(t, int64(5), res.ID)
	assert.Equal(t, "datasource_sync", res.Workflow)
	assert.Equal(t, "running", res.Status)
	assert.Equal(t, map[string]any{"source_id": float64(10)}, res.Arguments)
	assert.Equal(t, map[string]any{"text": "planned"}, res.Output)
	if assert.Len(t, res.Logs, 1) {
		assert.Equal(t, now, res.Logs[0].Timestamp)
		assert.Equal(t, "started", res.Logs[0].Message)
		assert.Equal(t, "info", res.Logs[0].Level)
		assert.Equal(t, map[string]any{"key": "val"}, res.Logs[0].Extra)
	}
}

func TestJobService_GetByIDRequiresOwnerTeam(t *testing.T) {
	t.Parallel()

	jobRepo := fakeJobRepo{getByIDFunc: func(context.Context, int64) (domainjob.Job, error) {
		return domainjob.Job{
			ID: 5, Workflow: domainjob.WorkflowDSSync, Status: domainjob.JobStatusRunning,
			OwnerTeams: []int64{10, 20},
		}, nil
	}}
	permissionRepo := fakeJobPermissionRepo{isUserInTeamsFunc: func(
		_ context.Context, userID int64, teamIDs ...int64,
	) (bool, error) {
		assert.Equal(t, []int64{10, 20}, teamIDs)
		return userID == 7, nil
	}}
	uow := fakeJobUoW{jobRepo: jobRepo, permissionRepo: permissionRepo}
	svc := NewJobService(
		fakeWithJobUoW(uow, nil), fakeWithJobUoW(uow, nil), authz.NewAuthorizer(false),
	)

	_, err := svc.GetByID(context.Background(), user.User{ID: 7}, 5)
	assert.NoError(t, err)
	_, err = svc.GetByID(context.Background(), user.User{ID: 8}, 5)
	assert.ErrorContains(t, err, "owns the job")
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

	_, err := service.GetByID(ctx, jobSuperuserCaller, 1)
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

	_, err := service.GetByID(ctx, jobSuperuserCaller, 1)
	assert.ErrorContains(t, err, "failed to unmarshal job arguments")
}

func TestJobService_List(t *testing.T) {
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

	qset := &queryparams.JobQSet{}
	qset.Update(map[string]any{"page": 2, "size": 25})
	res, err := service.List(ctx, qset)
	assert.NoError(t, err)
	assert.Equal(t, len(items), res.Total)
	assert.True(t, res.LastPage) // page 2 * size 25 >= total 2
	assert.Len(t, res.Items, 2)
	assert.Equal(t, int64(1), res.Items[0].ID)
	assert.Equal(t, "pending", res.Items[0].Status)
	assert.Equal(t, "completed", res.Items[1].Status)

}

func TestJobService_ListPropagatesRepoError(t *testing.T) {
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

	qset := &queryparams.JobQSet{}
	qset.Update(map[string]any{"page": 1, "size": 10})
	_, err := service.List(ctx, qset)
	assert.ErrorContains(t, err, "list failed")
}

func TestJobService_ListRejectsInvalidArguments(t *testing.T) {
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

	qset := &queryparams.JobQSet{}
	qset.Update(map[string]any{"page": 1, "size": 10})
	_, err := service.List(ctx, qset)
	assert.ErrorContains(t, err, "failed to unmarshal job arguments")
}

func TestJobService_Delete(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	deletedID := int64(0)
	repo := fakeJobRepo{
		getByIDFunc: func(ctx context.Context, id int64) (domainjob.Job, error) {
			return domainjob.Job{ID: id, Status: domainjob.JobStatusCompleted, OwnerTeams: []int64{9}}, nil
		},
		deleteFunc: func(ctx context.Context, id int64) error {
			deletedID = id
			return nil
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
	service := NewJobService(fakeWithJobUoW(uow, nil), fakeWithJobUoW(uow, nil), authz.NewAuthorizer(false))

	err := service.Delete(ctx, user.User{ID: 3}, 44)
	assert.NoError(t, err)
	assert.Equal(t, int64(44), deletedID)
}

func TestJobService_DeletePropagatesError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := fakeJobRepo{
		getByIDFunc: func(ctx context.Context, id int64) (domainjob.Job, error) {
			return domainjob.Job{ID: id, Status: domainjob.JobStatusCompleted}, nil
		},
		deleteFunc: func(ctx context.Context, id int64) error {
			return errors.New("delete failed")
		},
	}
	uow := fakeJobUoW{jobRepo: repo}
	service := NewJobService(fakeWithJobUoW(uow, nil), fakeWithJobUoW(uow, nil), authz.NewAuthorizer(false))

	err := service.Delete(ctx, jobSuperuserCaller, 1)
	assert.ErrorContains(t, err, "delete failed")
}

func TestJobService_DeleteRejectsActiveJob(t *testing.T) {
	t.Parallel()

	repo := fakeJobRepo{
		getByIDFunc: func(context.Context, int64) (domainjob.Job, error) {
			return domainjob.Job{Status: domainjob.JobStatusRunning}, nil
		},
	}
	svc := NewJobService(
		fakeWithJobUoW(fakeJobUoW{jobRepo: repo}, nil),
		fakeWithJobUoW(fakeJobUoW{jobRepo: repo}, nil),
		authz.NewAuthorizer(false),
	)

	err := svc.Delete(context.Background(), jobSuperuserCaller, 1)
	assert.Error(t, err)
}

func TestJobService_CancelReleasesWorkflowLock(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		workflow  domainjob.Workflow
		arguments string
		entityID  int64
		setRepo   func(*fakeJobUoW, func(context.Context, int64, int64) (bool, error))
	}{
		{
			name:      "data source",
			workflow:  domainjob.WorkflowDSSync,
			arguments: `{"data_source_id":11}`,
			entityID:  11,
			setRepo: func(uow *fakeJobUoW, clear func(context.Context, int64, int64) (bool, error)) {
				uow.dataSourceRepo = fakeDataSourceRepo{clearFunc: clear}
			},
		},
		{
			name:      "provider type",
			workflow:  domainjob.WorkflowProviderTypeSchemaSync,
			arguments: `{"provider_type_id":12}`,
			entityID:  12,
			setRepo: func(uow *fakeJobUoW, clear func(context.Context, int64, int64) (bool, error)) {
				uow.providerTypeRepo = fakeProviderTypeRepo{clearFunc: clear}
			},
		},
		{
			name:      "provider sync",
			workflow:  domainjob.WorkflowProviderSync,
			arguments: `{"infra_id":17}`,
			entityID:  17,
			setRepo: func(uow *fakeJobUoW, clear func(context.Context, int64, int64) (bool, error)) {
				uow.infraRepo = fakeInfraRepo{clearFunc: clear}
			},
		},
		{
			name:      "scope calc diff",
			workflow:  domainjob.WorkflowCalcDiff,
			arguments: `{"scope_id":13}`,
			entityID:  13,
			setRepo: func(uow *fakeJobUoW, clear func(context.Context, int64, int64) (bool, error)) {
				uow.infraScopeRepo = fakeInfraScopeRepo{clearFunc: clear}
			},
		},
		{
			name:      "scope apply",
			workflow:  domainjob.WorkflowApplyPlanned,
			arguments: `{"scope_id":14}`,
			entityID:  14,
			setRepo: func(uow *fakeJobUoW, clear func(context.Context, int64, int64) (bool, error)) {
				uow.infraScopeRepo = fakeInfraScopeRepo{clearFunc: clear}
			},
		},
		{
			name:      "scope calc import",
			workflow:  domainjob.WorkflowCalcImport,
			arguments: `{"scope_id":15}`,
			entityID:  15,
			setRepo: func(uow *fakeJobUoW, clear func(context.Context, int64, int64) (bool, error)) {
				uow.infraScopeRepo = fakeInfraScopeRepo{clearFunc: clear}
			},
		},
		{
			name:      "scope do import",
			workflow:  domainjob.WorkflowDoImport,
			arguments: `{"scope_id":16}`,
			entityID:  16,
			setRepo: func(uow *fakeJobUoW, clear func(context.Context, int64, int64) (bool, error)) {
				uow.infraScopeRepo = fakeInfraScopeRepo{clearFunc: clear}
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			item := domainjob.Job{
				ID:         10,
				Workflow:   test.workflow,
				Status:     domainjob.JobStatusRunning,
				Arguments:  []byte(test.arguments),
				StartedBy:  meta.Link{ID: 5},
				OwnerTeams: []int64{7},
			}
			repo := fakeJobRepo{
				getByIDFunc: func(context.Context, int64) (domainjob.Job, error) { return item, nil },
			}
			uow := fakeJobUoW{
				jobRepo: repo,
				permissionRepo: fakeJobPermissionRepo{isUserInTeamsFunc: func(
					context.Context, int64, ...int64,
				) (bool, error) {
					return true, nil
				}},
				jobCanceller: fakeJobCanceller{cancelFunc: func(_ context.Context, id int64) error {
					assert.Equal(t, item.ID, id)
					return nil
				}},
			}
			test.setRepo(&uow, func(_ context.Context, entityID, jobID int64) (bool, error) {
				assert.Equal(t, test.entityID, entityID)
				assert.Equal(t, item.ID, jobID)
				return true, nil
			})
			svc := NewJobService(fakeWithJobUoW(uow, nil), fakeWithJobUoW(uow, nil), authz.NewAuthorizer(false))

			err := svc.Cancel(context.Background(), user.User{ID: item.StartedBy.ID}, item.ID)
			assert.NoError(t, err)
		})
	}
}

func TestJobService_CancelOfRunningJobLeavesLockToWorker(t *testing.T) {
	t.Parallel()

	item := domainjob.Job{
		ID:         10,
		Workflow:   domainjob.WorkflowApplyPlanned,
		Status:     domainjob.JobStatusRunning,
		Arguments:  []byte(`{"scope_id":14}`),
		StartedBy:  meta.Link{ID: 5},
		OwnerTeams: []int64{7},
	}
	cancelled := false
	uow := fakeJobUoW{
		jobRepo: fakeJobRepo{getByIDFunc: func(context.Context, int64) (domainjob.Job, error) { return item, nil }},
		permissionRepo: fakeJobPermissionRepo{isUserInTeamsFunc: func(context.Context, int64, ...int64) (bool, error) {
			return true, nil
		}},
		jobCanceller: fakeJobCanceller{workerOwnsCleanup: true, cancelFunc: func(context.Context, int64) error {
			cancelled = true
			return nil
		}},
		infraScopeRepo: fakeInfraScopeRepo{clearFunc: func(context.Context, int64, int64) (bool, error) {
			t.Fatal("the worker releases the lock of a running job")
			return false, nil
		}},
	}
	svc := NewJobService(fakeWithJobUoW(uow, nil), fakeWithJobUoW(uow, nil), authz.NewAuthorizer(false))

	err := svc.Cancel(context.Background(), user.User{ID: item.StartedBy.ID}, item.ID)

	assert.NoError(t, err)
	assert.True(t, cancelled)
}

func TestJobService_CancelRejectsUnauthorizedAndTerminalJobs(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name   string
		caller user.User
		status domainjob.JobStatus
	}{
		{name: "other user", caller: user.User{ID: 6}, status: domainjob.JobStatusRunning},
		{name: "completed", caller: user.User{ID: 5}, status: domainjob.JobStatusCompleted},
		{name: "cancelled", caller: user.User{ID: 5}, status: domainjob.JobStatusCancelled},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			repo := fakeJobRepo{getByIDFunc: func(context.Context, int64) (domainjob.Job, error) {
				return domainjob.Job{
					ID: 10, Status: test.status, StartedBy: meta.Link{ID: 5}, OwnerTeams: []int64{7},
				}, nil
			}}
			uow := fakeJobUoW{
				jobRepo: repo,
				permissionRepo: fakeJobPermissionRepo{isUserInTeamsFunc: func(
					_ context.Context, userID int64, teamIDs ...int64,
				) (bool, error) {
					assert.Equal(t, []int64{7}, teamIDs)
					return userID == 5, nil
				}},
			}
			svc := NewJobService(fakeWithJobUoW(uow, nil), fakeWithJobUoW(uow, nil), authz.NewAuthorizer(false))

			err := svc.Cancel(context.Background(), test.caller, 10)
			assert.Error(t, err)
		})
	}
}
