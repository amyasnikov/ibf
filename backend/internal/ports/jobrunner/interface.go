package jobrunner

import (
	"context"

	"github.com/amyasnikov/ibf/internal/domain/job"
	"github.com/amyasnikov/ibf/internal/domain/meta"
)

type JobArgs interface {
	Kind() string
	SetJobID(id int64)
}

type JobRunner interface {
	RunJob(ctx context.Context, startedBy meta.Link, ownerTeams []int64, args JobArgs) (job.Job, error)
}

type JobCanceller interface {
	CancelJob(ctx context.Context, jobID int64) (awaitWorker bool, err error)
}

type JobGovernor interface {
	JobRunner
	JobCanceller
}
