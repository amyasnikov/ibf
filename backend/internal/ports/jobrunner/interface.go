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
	RunJob(ctx context.Context, startedByUserID int64, args JobArgs) (job.Job, error)
}

type JobCanceller interface {
	CancelJob(ctx context.Context, jobID int64) error
}


type JobGovernor interface {
	JobRunner
	JobCanceller
}
