//go:build integration
package repositories

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/infra/db"
	"github.com/amyasnikov/iacinator/tests/integration/helpers"
)

type JobRepositorySuite struct {
	helpers.DBSuite
}

func (s *JobRepositorySuite) SetupTest() {
	s.TruncateTables("jobs")
}

func (s *JobRepositorySuite) TestGetByID() {
	ctx := context.Background()
	jobID := s.insertJob(ctx)

	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	repo := uow.JobRepo()

	got, err := repo.GetByID(ctx, jobID)
	s.Require().NoError(err)
	s.Equal(jobID, got.ID)
	s.Equal(job.WorkflowSync, got.Workflow)
	s.Equal(job.JobStatusRunning, got.Status)
}

func (s *JobRepositorySuite) insertJob(ctx context.Context) int64 {
	startedAt := time.Now().UTC()
	finishedAt := startedAt.Add(time.Minute)
	row := s.Pool.QueryRow(
		ctx,
		`INSERT INTO jobs (workflow, status, arguments, logs, started_at, finished_at)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id`,
		job.WorkflowSync,
		job.JobStatusRunning,
		[]byte("{}"),
		[]byte("[]"),
		startedAt,
		finishedAt,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func TestJobRepositorySuite(t *testing.T) {
	suite.Run(t, new(JobRepositorySuite))
}
