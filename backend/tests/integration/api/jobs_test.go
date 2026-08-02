//go:build integration

package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/infra/db"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/tests/integration/helpers"
)

type JobAPISuite struct {
	helpers.APISuite
	starterUserID int64
}

func (s *JobAPISuite) SetupTest() {
	s.TruncateTables("jobs", "users")
	s.EnsureMockAuthUser()
	s.starterUserID = s.createUser("job-starter")
}

func (s *JobAPISuite) TestGetJobByID() {
	ctx := context.Background()
	expected := s.insertJob(ctx)

	resp, err := http.Get(fmt.Sprintf("%s/api/v1/jobs/%d", s.BaseURL, expected.ID))
	s.Require().NoError(err)
	defer resp.Body.Close()

	s.Equal(http.StatusOK, resp.StatusCode)

	var got jobResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	s.assertJobEqual(expected, got)
}

func (s *JobAPISuite) TestListJobsPagination() {
	ctx := context.Background()
	var jobIDs []int64
	s.withRepo(ctx, func(repo repository.JobRepository) {
		for range 4 {
			created, err := repo.StartNew(ctx, s.starterUserID, job.WorkflowDSSync, []byte(`{"seed":1}`))
			s.Require().NoError(err)
			jobIDs = append(jobIDs, created.ID)
			time.Sleep(10 * time.Millisecond)
		}
	})

	firstPage := s.fetchJobsPage(1, 2)
	secondPage := s.fetchJobsPage(2, 2)

	s.False(firstPage.LastPage)
	s.Equal(4, firstPage.Total)
	s.Len(firstPage.Items, 2)

	s.True(secondPage.LastPage)
	s.Equal(4, secondPage.Total)
	s.Len(secondPage.Items, 2)

	s.assertDistinctPages(firstPage.Items, secondPage.Items)
	s.assertJobsPresent(append(firstPage.Items, secondPage.Items...), jobIDs)
}

func (s *JobAPISuite) TestListJobsFilterByWorkflow() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.JobRepository) {
		_, err := repo.StartNew(ctx, s.starterUserID, job.WorkflowDSSync, []byte(`{"a":1}`))
		s.Require().NoError(err)
		_, err = repo.StartNew(ctx, s.starterUserID, job.WorkflowProviderTypeSchemaSync, []byte(`{}`))
		s.Require().NoError(err)
	})

	got := s.fetchJobsQuery(url.Values{"workflow": {"datasource_sync"}, "page": {"1"}, "size": {"10"}})
	s.Equal(1, got.Total)
	s.Require().Len(got.Items, 1)
	s.Equal("datasource_sync", got.Items[0].Workflow)
}

func (s *JobAPISuite) TestCancelPendingJob() {
	ctx := context.Background()
	jobID := s.insertCancellableJob(ctx, job.JobStatusPending)

	resp, err := http.Post(fmt.Sprintf("%s/api/v1/jobs/%d/cancel", s.BaseURL, jobID), "application/json", nil)
	s.Require().NoError(err)
	defer resp.Body.Close()

	s.Equal(http.StatusOK, resp.StatusCode)
	var body struct {
		Message string `json:"message"`
	}
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&body))
	s.Equal(fmt.Sprintf("job %d cancelled", jobID), body.Message)

	var status string
	var finishedAt *time.Time
	s.Require().
		NoError(s.Pool.QueryRow(ctx, "SELECT status, finished_at FROM jobs WHERE id = $1", jobID).Scan(&status, &finishedAt))
	s.Equal(string(job.JobStatusCancelled), status)
	s.NotNil(finishedAt)

	var riverStatus string
	s.Require().NoError(s.Pool.QueryRow(
		ctx,
		"SELECT state FROM river_job WHERE id = (SELECT river_job_id FROM jobs WHERE id = $1)",
		jobID,
	).Scan(&riverStatus))
	s.Equal("cancelled", riverStatus)
}

type jobResponse struct {
	ID         int64            `json:"id"`
	Workflow   string           `json:"workflow"`
	Status     string           `json:"status"`
	Arguments  map[string]any   `json:"arguments"`
	Logs       []jobLogResponse `json:"logs"`
	StartedAt  *time.Time       `json:"started_at"`
	FinishedAt *time.Time       `json:"finished_at"`
	StartedBy  jsonLink         `json:"started_by"`
}

type jobLogResponse struct {
	Timestamp time.Time      `json:"timestamp"`
	Message   string         `json:"message"`
	Level     string         `json:"level"`
	Extra     map[string]any `json:"extra,omitempty"`
}

type expectedJob struct {
	ID         int64
	Workflow   string
	Status     string
	Arguments  map[string]any
	Logs       []jobLogResponse
	StartedAt  *time.Time
	FinishedAt *time.Time
}

func (s *JobAPISuite) insertJob(ctx context.Context) expectedJob {
	var expected expectedJob
	s.withRepo(ctx, func(repo repository.JobRepository) {
		args := map[string]any{"flag": true, "note": "ok"}
		argsJSON, err := json.Marshal(args)
		s.Require().NoError(err)

		created, err := repo.StartNew(ctx, s.starterUserID, job.WorkflowDSSync, argsJSON)
		s.Require().NoError(err)
		logTime := time.Now().UTC().Truncate(time.Millisecond)
		completedAt := logTime.Add(time.Second)
		created.Logs = []job.LogMessage{
			{
				Timestamp: logTime,
				Message:   "done",
				Level:     job.LogLevelInfo,
				Extra: map[string]any{
					"source": "api_test",
				},
			},
		}
		created.Status = job.JobStatusCompleted
		created.FinishedAt = &completedAt
		created.Arguments = argsJSON

		err = repo.Update(ctx, created)
		s.Require().NoError(err)

		expected = expectedJob{
			ID:         created.ID,
			Workflow:   string(job.WorkflowDSSync),
			Status:     string(job.JobStatusCompleted),
			Arguments:  args,
			Logs:       s.mapLogs(created.Logs),
			StartedAt:  created.StartedAt,
			FinishedAt: created.FinishedAt,
		}
	})
	return expected
}

func (s *JobAPISuite) insertCancellableJob(ctx context.Context, status job.JobStatus) int64 {
	row := s.Pool.QueryRow(
		ctx,
		`INSERT INTO jobs (workflow, status, arguments, started_by_user_id)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id`,
		job.WorkflowDSSync,
		status,
		[]byte(`{"data_source_id":1}`),
		s.starterUserID,
	)
	var jobID int64
	s.Require().NoError(row.Scan(&jobID))

	row = s.Pool.QueryRow(
		ctx,
		`INSERT INTO river_job (args, kind, max_attempts)
		 VALUES (jsonb_build_object('job_id', $1::bigint), $2, 1)
		 RETURNING id`,
		jobID,
		job.WorkflowDSSync,
	)
	var riverJobID int64
	s.Require().NoError(row.Scan(&riverJobID))
	_, err := s.Pool.Exec(ctx, "UPDATE jobs SET river_job_id = $2 WHERE id = $1", jobID, riverJobID)
	s.Require().NoError(err)
	return jobID
}

func (s *JobAPISuite) fetchJobsPage(page, size int) listResponse[jobResponse] {
	resp, err := http.Get(fmt.Sprintf("%s/api/v1/jobs?page=%d&size=%d", s.BaseURL, page, size))
	s.Require().NoError(err)
	defer resp.Body.Close()

	s.Equal(http.StatusOK, resp.StatusCode)

	var got listResponse[jobResponse]
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *JobAPISuite) fetchJobsQuery(q url.Values) listResponse[jobResponse] {
	resp, err := http.Get(s.BaseURL + "/api/v1/jobs?" + q.Encode())
	s.Require().NoError(err)
	defer resp.Body.Close()

	s.Equal(http.StatusOK, resp.StatusCode)

	var got listResponse[jobResponse]
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *JobAPISuite) assertDistinctPages(first, second []jobResponse) {
	seen := make(map[int64]struct{}, len(first))
	for _, item := range first {
		seen[item.ID] = struct{}{}
	}
	for _, item := range second {
		_, ok := seen[item.ID]
		s.Require().False(ok)
	}
}

func (s *JobAPISuite) assertJobsPresent(items []jobResponse, jobIDs []int64) {
	seen := make(map[int64]struct{}, len(items))
	for _, item := range items {
		seen[item.ID] = struct{}{}
	}
	for _, id := range jobIDs {
		_, ok := seen[id]
		s.Require().True(ok)
	}
}

func (s *JobAPISuite) assertJobEqual(expected expectedJob, got jobResponse) {
	s.Equal(expected.ID, got.ID)
	s.Equal(expected.Workflow, got.Workflow)
	s.Equal(expected.Status, got.Status)
	s.Equal(expected.Arguments, got.Arguments)
	s.Equal(expected.Logs, got.Logs)
	s.Require().NotNil(expected.StartedAt)
	s.Require().NotNil(expected.FinishedAt)
	s.Require().NotNil(got.StartedAt)
	s.Require().NotNil(got.FinishedAt)
	s.WithinDuration(*expected.StartedAt, *got.StartedAt, 5*time.Millisecond)
	s.WithinDuration(*expected.FinishedAt, *got.FinishedAt, 5*time.Millisecond)
}

func (s *JobAPISuite) mapLogs(logs []job.LogMessage) []jobLogResponse {
	out := make([]jobLogResponse, len(logs))
	for i, log := range logs {
		out[i] = jobLogResponse{
			Timestamp: log.Timestamp,
			Message:   log.Message,
			Level:     string(log.Level),
			Extra:     log.Extra,
		}
	}
	return out
}

func (s *JobAPISuite) withRepo(ctx context.Context, fn func(repo repository.JobRepository)) {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	fn(uow.JobRepo())
}

func TestJobAPISuite(t *testing.T) {
	suite.Run(t, new(JobAPISuite))
}

func (s *JobAPISuite) createUser(username string) int64 {
	row := s.Pool.QueryRow(
		s.Ctx,
		`INSERT INTO users (username, email, password_hash)
		 VALUES ($1, $2, $3)
		 RETURNING id`,
		username,
		username+"@example.com",
		"hash",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}
