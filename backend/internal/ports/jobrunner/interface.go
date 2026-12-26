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
	// CancelJob cancels a pending job at once. For a running job it only requests cancellation and returns
	// workerOwnsCleanup: the worker finishes the job and releases its entity lock when it returns.
	CancelJob(ctx context.Context, jobID int64) (workerOwnsCleanup bool, err error)
}

type JobGovernor interface {
	JobRunner
	JobCanceller
}
