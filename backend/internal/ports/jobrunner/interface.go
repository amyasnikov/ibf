package jobrunner

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

type JobArgs interface {
	Kind() string
	SetJobID(id int64)
}

type JobRunner interface {
	RunJob(ctx context.Context, startedBy meta.Link, ownerTeams []int64, args JobArgs) (job.Job, error)
}

type JobCanceller interface {
	CancelJob(ctx context.Context, jobID int64) error
}

type JobGovernor interface {
	JobRunner
	JobCanceller
}
