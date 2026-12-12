package worker

import (
	"context"
	"errors"
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/stretchr/testify/assert"

	domainjob "github.com/amyasnikov/ibf/internal/domain/job"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/ports/repository"
)

func TestJobLogMiddlewareAddsJobIDToContext(t *testing.T) {
	t.Parallel()

	repo := &fakeMiddlewareJobRepo{
		jb: domainjob.Job{
			ID:        55,
			Workflow:  domainjob.WorkflowApplyPlanned,
			Arguments: []byte(`{"scope_id":99}`),
			Status:    domainjob.JobStatusPending,
		},
	}
	transactions := 0
	m := NewJobLogMiddleware(func(ctx context.Context, fn func(JobUoW) error) error {
		transactions++
		return fn(fakeMiddlewareJobUoW{jobRepo: repo})
	})
	var gotJobID int64

	err := m.Work(
		context.Background(),
		&rivertype.JobRow{Kind: string(domainjob.WorkflowApplyPlanned), EncodedArgs: []byte(`{"job_id":55}`)},
		func(ctx context.Context) error {
			gotJobID = domainjob.JobIDFromContext(ctx)
			ctx.Value(keeperContextKey).(*domainjob.JobKeeper).SetOutput(map[string]string{"result": "ok"})
			return nil
		},
	)

	assert.NoError(t, err)
	if assert.NotNil(t, gotJobID) {
		assert.Equal(t, int64(55), gotJobID)
	}
	assert.Equal(t, 2, transactions)
	assert.Equal(t, domainjob.JobStatusCompleted, repo.jb.Status)
	assert.JSONEq(t, `{"result":"ok"}`, string(repo.jb.Output))
	assert.Equal(t, [][]repository.JobField{
		{repository.JobFieldStatus, repository.JobFieldStartedAt},
		{
			repository.JobFieldStatus,
			repository.JobFieldLogs,
			repository.JobFieldFinishedAt,
			repository.JobFieldOutput,
		},
	}, repo.updates)
}

func TestJobLogMiddlewareCompletesPartially(t *testing.T) {
	t.Parallel()

	repo := &fakeMiddlewareJobRepo{
		jb: domainjob.Job{
			ID:        55,
			Workflow:  domainjob.WorkflowDoImport,
			Arguments: []byte(`{"scope_id":99}`),
			Status:    domainjob.JobStatusPending,
		},
	}
	m := NewJobLogMiddleware(func(ctx context.Context, fn func(JobUoW) error) error {
		return fn(fakeMiddlewareJobUoW{jobRepo: repo})
	})

	err := m.Work(
		context.Background(),
		&rivertype.JobRow{Kind: string(domainjob.WorkflowDoImport), EncodedArgs: []byte(`{"job_id":55}`)},
		func(ctx context.Context) error {
			keeper := ctx.Value(keeperContextKey).(*domainjob.JobKeeper)
			keeper.SetOutput(map[string]string{"result": "partial"})
			keeper.MarkPartiallyCompleted()
			return nil
		},
	)

	assert.NoError(t, err)
	assert.Equal(t, domainjob.JobStatusPartiallyCompleted, repo.jb.Status)
	assert.JSONEq(t, `{"result":"partial"}`, string(repo.jb.Output))
}

func TestJobLogMiddlewarePersistsFailedOutput(t *testing.T) {
	t.Parallel()

	repo := &fakeMiddlewareJobRepo{
		jb: domainjob.Job{
			ID:        55,
			Workflow:  domainjob.WorkflowDoImport,
			Arguments: []byte(`{"scope_id":99}`),
			Status:    domainjob.JobStatusPending,
		},
	}
	m := NewJobLogMiddleware(func(ctx context.Context, fn func(JobUoW) error) error {
		return fn(fakeMiddlewareJobUoW{jobRepo: repo})
	})

	err := m.Work(
		context.Background(),
		&rivertype.JobRow{Kind: string(domainjob.WorkflowDoImport), EncodedArgs: []byte(`{"job_id":55}`)},
		func(ctx context.Context) error {
			ctx.Value(keeperContextKey).(*domainjob.JobKeeper).SetOutput(map[string]string{"result": "failed"})
			return errors.New("boom")
		},
	)

	assert.NoError(t, err)
	assert.Equal(t, domainjob.JobStatusFailed, repo.jb.Status)
	assert.JSONEq(t, `{"result":"failed"}`, string(repo.jb.Output))
}

func TestJobLogMiddlewareCancelsRemoteJob(t *testing.T) {
	t.Parallel()

	repo := &fakeMiddlewareJobRepo{
		jb: domainjob.Job{
			ID:        55,
			Workflow:  domainjob.WorkflowApplyPlanned,
			Arguments: []byte(`{"scope_id":99}`),
			Status:    domainjob.JobStatusCancelled,
		},
	}
	transactions := 0
	m := NewJobLogMiddleware(func(ctx context.Context, fn func(JobUoW) error) error {
		transactions++
		return fn(fakeMiddlewareJobUoW{jobRepo: repo})
	})
	err := m.Work(
		context.Background(),
		&rivertype.JobRow{Kind: string(domainjob.WorkflowApplyPlanned), EncodedArgs: []byte(`{"job_id":55}`)},
		func(context.Context) error {
			t.Fatal("cancelled application job must not execute")
			return nil
		},
	)

	assert.Error(t, err)
	assert.True(t, errors.Is(err, river.ErrJobCancelledRemotely))
	assert.Equal(t, domainjob.JobStatusCancelled, repo.jb.Status)
	assert.Equal(t, 2, transactions)
}

func TestJobLogMiddlewareDoesNotOverwriteCancellationDuringWork(t *testing.T) {
	t.Parallel()

	repo := &fakeMiddlewareJobRepo{
		jb: domainjob.Job{
			ID:        55,
			Workflow:  domainjob.WorkflowApplyPlanned,
			Arguments: []byte(`{"scope_id":99}`),
			Status:    domainjob.JobStatusPending,
		},
	}
	transactions := 0
	m := NewJobLogMiddleware(func(ctx context.Context, fn func(JobUoW) error) error {
		transactions++
		err := fn(fakeMiddlewareJobUoW{jobRepo: repo})
		if transactions == 1 {
			repo.jb.Status = domainjob.JobStatusCancelled
		}
		return err
	})
	innerRan := false

	err := m.Work(
		context.Background(),
		&rivertype.JobRow{Kind: string(domainjob.WorkflowApplyPlanned), EncodedArgs: []byte(`{"job_id":55}`)},
		func(context.Context) error {
			innerRan = true
			return nil
		},
	)

	assert.ErrorIs(t, err, river.ErrJobCancelledRemotely)
	assert.True(t, innerRan)
	assert.Equal(t, 2, transactions)
	assert.Equal(t, [][]repository.JobField{
		{repository.JobFieldStatus, repository.JobFieldStartedAt},
	}, repo.updates)
}

func TestJobLogMiddlewareReleasesLockWhenFinishingJob(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		workflow  domainjob.Workflow
		arguments string
		released  []releasedLock
	}{
		{domainjob.WorkflowDSSync, `{"data_source_id":11}`, []releasedLock{{"data_source", 11, 55}}},
		{domainjob.WorkflowProviderTypeSchemaSync, `{"provider_type_id":12}`, []releasedLock{{"provider_type", 12, 55}}},
		{domainjob.WorkflowProviderSync, `{"infra_id":13}`, []releasedLock{{"infra", 13, 55}}},
		{domainjob.WorkflowApplyPlanned, `{"scope_id":14}`, []releasedLock{{"scope", 14, 55}}},
		{"sample", `{"message":"hello"}`, nil},
	} {
		t.Run(string(test.workflow), func(t *testing.T) {
			t.Parallel()
			repo := &fakeMiddlewareJobRepo{jb: domainjob.Job{
				ID: 55, Workflow: test.workflow, Arguments: []byte(test.arguments), Status: domainjob.JobStatusPending,
			}}
			locks := &fakeMiddlewareLocks{}
			m := NewJobLogMiddleware(func(ctx context.Context, fn func(JobUoW) error) error {
				return fn(fakeMiddlewareJobUoW{jobRepo: repo, locks: locks})
			})

			err := m.Work(
				context.Background(),
				&rivertype.JobRow{Kind: string(test.workflow), EncodedArgs: []byte(`{"job_id":55}`)},
				func(context.Context) error {
					assert.Empty(t, locks.released, "the lock must be held while the job runs")
					return nil
				},
			)

			assert.NoError(t, err)
			assert.Equal(t, domainjob.JobStatusCompleted, repo.jb.Status)
			assert.Equal(t, test.released, locks.released)
		})
	}
}

func TestJobLogMiddlewareCancelsRunningJobAfterWorkerReturns(t *testing.T) {
	t.Parallel()

	repo := &fakeMiddlewareJobRepo{jb: domainjob.Job{
		ID: 55, Workflow: domainjob.WorkflowProviderSync, Arguments: []byte(`{"infra_id":13}`),
		Status: domainjob.JobStatusPending,
	}}
	locks := &fakeMiddlewareLocks{}
	m := NewJobLogMiddleware(func(ctx context.Context, fn func(JobUoW) error) error {
		return fn(fakeMiddlewareJobUoW{jobRepo: repo, locks: locks})
	})
	ctx, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)

	err := m.Work(
		ctx,
		&rivertype.JobRow{Kind: string(domainjob.WorkflowProviderSync), EncodedArgs: []byte(`{"job_id":55}`)},
		func(ctx context.Context) error {
			cancel(river.ErrJobCancelledRemotely)
			<-ctx.Done()
			assert.Empty(t, locks.released, "a cancelled job keeps its lock until the worker returns")
			return ctx.Err()
		},
	)

	assert.ErrorIs(t, err, river.ErrJobCancelledRemotely)
	assert.Equal(t, domainjob.JobStatusCancelled, repo.jb.Status)
	assert.NotNil(t, repo.jb.FinishedAt)
	assert.Equal(t, []releasedLock{{"infra", 13, 55}}, locks.released)
}

type releasedLock struct {
	entity   string
	entityID int64
	jobID    int64
}

type fakeMiddlewareLocks struct {
	released []releasedLock
}

func (f *fakeMiddlewareLocks) clear(entity string, entityID, jobID int64) (bool, error) {
	f.released = append(f.released, releasedLock{entity: entity, entityID: entityID, jobID: jobID})
	return true, nil
}

type fakeMiddlewareJobUoW struct {
	jobRepo repository.JobRepository
	locks   *fakeMiddlewareLocks
}

func (f fakeMiddlewareJobUoW) Begin(ctx context.Context) error    { return nil }
func (f fakeMiddlewareJobUoW) Commit(ctx context.Context) error   { return nil }
func (f fakeMiddlewareJobUoW) Rollback(ctx context.Context) error { return nil }
func (f fakeMiddlewareJobUoW) JobRepo() repository.JobRepository  { return f.jobRepo }

func (f fakeMiddlewareJobUoW) DataSourceRepo() repository.DataSourceRepository {
	return fakeMiddlewareDataSourceRepo{locks: f.lockLog()}
}

func (f fakeMiddlewareJobUoW) ProviderTypeRepo() repository.ProviderTypeRepository {
	return fakeMiddlewareProviderTypeRepo{locks: f.lockLog()}
}

func (f fakeMiddlewareJobUoW) InfraRepo() repository.InfraRepository {
	return fakeMiddlewareInfraRepo{locks: f.lockLog()}
}

func (f fakeMiddlewareJobUoW) InfraScopeRepo() repository.InfraScopeRepository {
	return fakeMiddlewareScopeRepo{locks: f.lockLog()}
}

func (f fakeMiddlewareJobUoW) lockLog() *fakeMiddlewareLocks {
	if f.locks == nil {
		return &fakeMiddlewareLocks{}
	}
	return f.locks
}

type fakeMiddlewareDataSourceRepo struct {
	repository.DataSourceRepository
	locks *fakeMiddlewareLocks
}

func (f fakeMiddlewareDataSourceRepo) ClearLockedByJobID(_ context.Context, id, jobID int64) (bool, error) {
	return f.locks.clear("data_source", id, jobID)
}

type fakeMiddlewareProviderTypeRepo struct {
	repository.ProviderTypeRepository
	locks *fakeMiddlewareLocks
}

func (f fakeMiddlewareProviderTypeRepo) ClearLockedByJobID(_ context.Context, id, jobID int64) (bool, error) {
	return f.locks.clear("provider_type", id, jobID)
}

type fakeMiddlewareInfraRepo struct {
	repository.InfraRepository
	locks *fakeMiddlewareLocks
}

func (f fakeMiddlewareInfraRepo) ClearLockedByJobID(_ context.Context, id, jobID int64) (bool, error) {
	return f.locks.clear("infra", id, jobID)
}

type fakeMiddlewareScopeRepo struct {
	repository.InfraScopeRepository
	locks *fakeMiddlewareLocks
}

func (f fakeMiddlewareScopeRepo) ClearLockedByJobID(_ context.Context, id, jobID int64) (bool, error) {
	return f.locks.clear("scope", id, jobID)
}

type fakeMiddlewareJobRepo struct {
	jb      domainjob.Job
	updates [][]repository.JobField
}

func (f *fakeMiddlewareJobRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	panic("Count not implemented")
}

func (f *fakeMiddlewareJobRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[domainjob.Job], error) {
	panic("GetList not implemented")
}

func (f *fakeMiddlewareJobRepo) GetByID(ctx context.Context, id int64) (domainjob.Job, error) {
	return f.jb, nil
}

func (f *fakeMiddlewareJobRepo) Update(
	ctx context.Context,
	jb domainjob.Job,
	fields ...repository.JobField,
) error {
	f.updates = append(f.updates, fields)
	for _, field := range fields {
		switch field {
		case repository.JobFieldStatus:
			f.jb.Status = jb.Status
		case repository.JobFieldLogs:
			f.jb.Logs = jb.Logs
		case repository.JobFieldStartedAt:
			f.jb.StartedAt = jb.StartedAt
		case repository.JobFieldFinishedAt:
			f.jb.FinishedAt = jb.FinishedAt
		case repository.JobFieldOutput:
			f.jb.Output = jb.Output
		}
	}
	return nil
}

func (f *fakeMiddlewareJobRepo) GetDeletePreview(
	ctx context.Context,
	id int64,
) (meta.DeletePreviewImpact, error) {
	panic("GetDeletePreview not implemented")
}

func (f *fakeMiddlewareJobRepo) Delete(ctx context.Context, id int64) error {
	panic("Delete not implemented")
}
