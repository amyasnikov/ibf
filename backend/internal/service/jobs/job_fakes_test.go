package jobs

import (
	"context"

	domainjob "github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type fakeJobRepo struct {
	countFunc      func(ctx context.Context) (int, error)
	getAllPageFunc func(ctx context.Context, page int, pageSize int) ([]domainjob.Job, error)
	getByIDFunc    func(ctx context.Context, id int64) (domainjob.Job, error)
	updateFunc     func(ctx context.Context, jb domainjob.Job) error
	startNewFunc   func(ctx context.Context, wf domainjob.Workflow, arguments []byte) (domainjob.Job, error)
	deleteFunc     func(ctx context.Context, id int64) error
}

func (f fakeJobRepo) Count(ctx context.Context) (int, error) {
	if f.countFunc != nil {
		return f.countFunc(ctx)
	}
	panic("Count not implemented")
}

func (f fakeJobRepo) GetAllPage(ctx context.Context, page, pageSize int) ([]domainjob.Job, error) {
	if f.getAllPageFunc != nil {
		return f.getAllPageFunc(ctx, page, pageSize)
	}
	panic("GetAllPage not implemented")
}

func (f fakeJobRepo) GetByID(ctx context.Context, id int64) (domainjob.Job, error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeJobRepo) Update(ctx context.Context, jb domainjob.Job) error {
	if f.updateFunc != nil {
		return f.updateFunc(ctx, jb)
	}
	panic("Update not implemented")
}

func (f fakeJobRepo) StartNew(ctx context.Context, wf domainjob.Workflow, arguments []byte) (domainjob.Job, error) {
	if f.startNewFunc != nil {
		return f.startNewFunc(ctx, wf, arguments)
	}
	panic("StartNew not implemented")
}

func (f fakeJobRepo) Delete(ctx context.Context, id int64) error {
	if f.deleteFunc != nil {
		return f.deleteFunc(ctx, id)
	}
	panic("Delete not implemented")
}

type fakeJobUoW struct {
	jobRepo      repository.JobRepository
	beginFunc    func(ctx context.Context) error
	commitFunc   func(ctx context.Context) error
	rollbackFunc func(ctx context.Context) error
}

func (u fakeJobUoW) Begin(ctx context.Context) error {
	if u.beginFunc != nil {
		return u.beginFunc(ctx)
	}
	return nil
}

func (u fakeJobUoW) Commit(ctx context.Context) error {
	if u.commitFunc != nil {
		return u.commitFunc(ctx)
	}
	return nil
}

func (u fakeJobUoW) Rollback(ctx context.Context) error {
	if u.rollbackFunc != nil {
		return u.rollbackFunc(ctx)
	}
	return nil
}

func (u fakeJobUoW) JobRepo() repository.JobRepository {
	return u.jobRepo
}

func withJobUoW(uow JobUoW, err error) WithJobUoW {
	return func(ctx context.Context, fn func(JobUoW) error) error {
		if err != nil {
			return err
		}
		return fn(uow)
	}
}
