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

type fakeMiddlewareJobUoW struct {
	jobRepo   repository.JobRepository
	infraRepo repository.InfraRepository
	scopeRepo repository.InfraScopeRepository
}

func (f fakeMiddlewareJobUoW) Begin(ctx context.Context) error       { return nil }
func (f fakeMiddlewareJobUoW) Commit(ctx context.Context) error      { return nil }
func (f fakeMiddlewareJobUoW) Rollback(ctx context.Context) error    { return nil }
func (f fakeMiddlewareJobUoW) JobRepo() repository.JobRepository     { return f.jobRepo }
func (f fakeMiddlewareJobUoW) InfraRepo() repository.InfraRepository { return f.infraRepo }
func (f fakeMiddlewareJobUoW) InfraScopeRepo() repository.InfraScopeRepository {
	if f.scopeRepo == nil {
		return fakeMiddlewareScopeRepo{}
	}
	return f.scopeRepo
}

type fakeMiddlewareScopeRepo struct {
	repository.InfraScopeRepository
}

func (fakeMiddlewareScopeRepo) ClearLockedByJobID(context.Context, int64, int64) (bool, error) {
	return true, nil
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
