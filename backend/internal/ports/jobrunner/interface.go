package jobrunner

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/amyasnikov/iacinator/internal/domain/job"
)

type JobArgs interface {
	Kind() string
	SetJobID(id int64)
}

type JobRunner interface {
	ScheduleInTx(ctx context.Context, tx pgx.Tx, startedByUserID int64, args JobArgs) (job.Job, error)
}
