package jobrunner

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/job"
)

type JobArgs interface {
	Kind() string
	SetJobID(id int64)
}

type JobRunner interface {
	RunJob(ctx context.Context, args JobArgs) (job.Job, error)
}
