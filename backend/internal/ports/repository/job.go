package repository

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/job"
)

type JobRepository interface {
	Count(ctx context.Context) (int, error)
	GetAllPage(ctx context.Context, page int, pageSize int) ([]job.Job, error)
	GetByID(ctx context.Context, id int64) (job.Job, error)
	Update(ctx context.Context, jb job.Job) error
	StartNew(ctx context.Context, wf job.Workflow, arguments []byte) (job.Job, error)
	Delete(ctx context.Context, id int64) error
}
