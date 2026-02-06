//go:build integration

package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/tests/integration/helpers"
)

type JobAPISuite struct {
	helpers.APISuite
}

func (s *JobAPISuite) SetupTest() {
	s.TruncateTables("jobs")
}

func (s *JobAPISuite) TestGetJobByID() {
	ctx := context.Background()
	jobID := s.insertJob(ctx)

	resp, err := http.Get(fmt.Sprintf("%s/api/v1/jobs/%d", s.BaseURL, jobID))
	s.Require().NoError(err)
	defer resp.Body.Close()

	s.Equal(http.StatusOK, resp.StatusCode)

	var got jobResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	s.Equal(jobID, got.ID)
	s.Equal(string(job.WorkflowSync), got.Workflow)
	s.Equal(string(job.JobStatusRunning), got.Status)
}

type jobResponse struct {
	ID       int64  `json:"ID"`
	Workflow string `json:"Workflow"`
	Status   string `json:"Status"`
}

func (s *JobAPISuite) insertJob(ctx context.Context) int64 {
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

func TestJobAPISuite(t *testing.T) {
	suite.Run(t, new(JobAPISuite))
}
