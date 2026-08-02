package repository

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

type JobRepository interface {
	Count(ctx context.Context, opts ...QueryOption) (int, error)
	GetList(ctx context.Context, opts ...QueryOption) (PaginatedList[job.Job], error)
	GetByID(ctx context.Context, id int64) (job.Job, error)
	Update(ctx context.Context, jb job.Job) error
	Cancel(ctx context.Context, id int64) (bool, error)
	StartNew(ctx context.Context, startedByUserID int64, wf job.Workflow, arguments []byte) (job.Job, error)
	GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error)
	Delete(ctx context.Context, id int64) error
}
