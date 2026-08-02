package worker

import (
	"context"
	"errors"
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/stretchr/testify/assert"

	domainjob "github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

func TestJobLogMiddlewareAddsJobIDToContext(t *testing.T) {
	t.Parallel()

	repo := &fakeMiddlewareJobRepo{
		jb: domainjob.Job{ID: 55, Workflow: domainjob.WorkflowApply, Status: domainjob.JobStatusPending},
	}
	m := NewJobLogMiddleware(func(ctx context.Context, fn func(JobUoW) error) error {
		return fn(fakeMiddlewareJobUoW{jobRepo: repo})
	})
	var gotJobID int64

	err := m.Work(
		context.Background(),
		&rivertype.JobRow{Kind: string(domainjob.WorkflowApply), EncodedArgs: []byte(`{"job_id":55}`)},
		func(ctx context.Context) error {
			gotJobID = domainjob.JobIDFromContext(ctx)
			return nil
		},
	)

	assert.NoError(t, err)
	if assert.NotNil(t, gotJobID) {
		assert.Equal(t, int64(55), gotJobID)
	}
}

func TestJobLogMiddlewareCancelsRemoteJob(t *testing.T) {
	t.Parallel()

	repo := &fakeMiddlewareJobRepo{
		jb: domainjob.Job{ID: 55, Workflow: domainjob.WorkflowApply, Status: domainjob.JobStatusPending},
	}
	m := NewJobLogMiddleware(func(ctx context.Context, fn func(JobUoW) error) error {
		return fn(fakeMiddlewareJobUoW{jobRepo: repo})
	})
	ctx, cancel := context.WithCancelCause(context.Background())
	cancel(river.ErrJobCancelledRemotely)

	err := m.Work(
		ctx,
		&rivertype.JobRow{Kind: string(domainjob.WorkflowApply), EncodedArgs: []byte(`{"job_id":55}`)},
		func(context.Context) error {
			return context.Canceled
		},
	)

	assert.Error(t, err)
	assert.True(t, errors.Is(err, river.ErrJobCancelledRemotely))
	assert.Equal(t, domainjob.JobStatusCancelled, repo.jb.Status)
}

type fakeMiddlewareJobUoW struct {
	jobRepo repository.JobRepository
}

func (f fakeMiddlewareJobUoW) Begin(ctx context.Context) error    { return nil }
func (f fakeMiddlewareJobUoW) Commit(ctx context.Context) error   { return nil }
func (f fakeMiddlewareJobUoW) Rollback(ctx context.Context) error { return nil }
func (f fakeMiddlewareJobUoW) JobRepo() repository.JobRepository  { return f.jobRepo }

type fakeMiddlewareJobRepo struct {
	jb domainjob.Job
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

func (f *fakeMiddlewareJobRepo) Update(ctx context.Context, jb domainjob.Job) error {
	f.jb = jb
	return nil
}

func (f *fakeMiddlewareJobRepo) Cancel(ctx context.Context, id int64) (bool, error) {
	f.jb.Cancel()
	return true, nil
}

func (f *fakeMiddlewareJobRepo) StartNew(
	ctx context.Context,
	_ int64,
	wf domainjob.Workflow,
	arguments []byte,
) (domainjob.Job, error) {
	panic("StartNew not implemented")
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
