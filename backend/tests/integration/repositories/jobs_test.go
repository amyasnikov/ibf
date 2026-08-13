//go:build integration

package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/infra/db"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/tests/integration/helpers"
)

type JobRepositorySuite struct {
	helpers.DBSuite
	starterUserID int64
}

func (s *JobRepositorySuite) SetupTest() {
	s.TruncateTables("jobs", "users")
	s.starterUserID = s.createUser("job-starter")
}

func (s *JobRepositorySuite) TestGetByID() {
	ctx := context.Background()
	created := s.insertJob(ctx, job.WorkflowDSSync, []byte(`{"foo":"bar"}`))

	s.withRepo(ctx, func(repo repository.JobRepository) {
		got, err := repo.GetByID(ctx, created.ID)
		s.Require().NoError(err)
		s.Equal(created.ID, got.ID)
		s.Equal(job.WorkflowDSSync, got.Workflow)
		s.Equal(job.JobStatusRunning, got.Status)
		s.Equal(created.RiverJobID, got.RiverJobID)
		s.Equal([]int64{10, 20}, got.OwnerTeams)
		s.Equal(s.starterUserID, got.StartedBy.ID)
		s.Equal("job-starter", got.StartedBy.Name)
	})
}

func (s *JobRepositorySuite) TestStartedBySurvivesUserDeletion() {
	ctx := context.Background()
	created := s.insertJob(ctx, job.WorkflowDSSync, nil)
	s.Require().NoError(s.Pool.QueryRow(
		ctx,
		"DELETE FROM users WHERE id = $1 RETURNING id",
		s.starterUserID,
	).Scan(new(int64)))

	s.withRepo(ctx, func(repo repository.JobRepository) {
		got, err := repo.GetByID(ctx, created.ID)
		s.Require().NoError(err)
		s.Zero(got.StartedBy.ID)
		s.Equal("job-starter", got.StartedBy.Name)
	})
}

func (s *JobRepositorySuite) TestGetList() {
	ctx := context.Background()
	first := s.insertJob(ctx, job.WorkflowDSSync, nil)
	second := s.insertJob(ctx, job.WorkflowDSSync, []byte(`{"bar":1}`))
	s.withRepo(ctx, func(repo repository.JobRepository) {
		list, err := repo.GetList(ctx, repository.WithPage(1), repository.WithPageSize(10))
		s.Require().NoError(err)
		s.Len(list.Items, 2)
		s.Equal(10, list.PageSize)
		s.containsJobIDs(list.Items, []int64{first.ID, second.ID})
	})
}

func (s *JobRepositorySuite) TestGetByIDPreservesArguments() {
	ctx := context.Background()
	created := s.insertJob(ctx, job.WorkflowDSSync, []byte(`{"a":1}`))
	s.withRepo(ctx, func(repo repository.JobRepository) {
		got, err := repo.GetByID(ctx, created.ID)
		s.Require().NoError(err)
		var args struct {
			A int `json:"a"`
		}
		s.Require().NoError(json.Unmarshal(got.Arguments, &args))
		s.Equal(1, args.A)
	})
}

func (s *JobRepositorySuite) TestUpdate() {
	ctx := context.Background()
	created := s.insertJob(ctx, job.WorkflowDSSync, []byte(`{"a":1}`))
	s.withRepo(ctx, func(repo repository.JobRepository) {
		finishedAt := time.Now().UTC()
		created.Status = job.JobStatusCompleted
		created.FinishedAt = &finishedAt
		created.Output = []byte(`{"text":"planned"}`)
		err := repo.Update(
			ctx,
			created,
			repository.JobFieldStatus,
			repository.JobFieldFinishedAt,
			repository.JobFieldOutput,
		)
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, created.ID)
		s.Require().NoError(err)
		s.Equal(job.JobStatusCompleted, got.Status)
		s.NotNil(got.FinishedAt)
		s.JSONEq(`{"a":1}`, string(got.Arguments))
		s.JSONEq(`{"text":"planned"}`, string(got.Output))
	})
}

func (s *JobRepositorySuite) TestDelete() {
	ctx := context.Background()
	created := s.insertJob(ctx, job.WorkflowDSSync, nil)
	s.withRepo(ctx, func(repo repository.JobRepository) {
		err := repo.Delete(ctx, created.ID)
		s.Require().NoError(err)

		_, err = repo.GetByID(ctx, created.ID)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *JobRepositorySuite) TestGetDeletePreviewIsEmpty() {
	ctx := context.Background()
	created := s.insertJob(ctx, job.WorkflowDSSync, nil)
	s.withRepo(ctx, func(repo repository.JobRepository) {
		preview, err := repo.GetDeletePreview(ctx, created.ID)
		s.Require().NoError(err)
		s.Equal(0, preview.PreventingDeletion.Total)
		s.Empty(preview.PreventingDeletion.Entities)
		s.Equal(0, preview.CascadeDeleted.Total)
		s.Empty(preview.CascadeDeleted.Entities)
	})
}

func (s *JobRepositorySuite) insertJob(ctx context.Context, workflow job.Workflow, arguments []byte) job.Job {
	if len(arguments) == 0 {
		arguments = []byte(`{}`)
	}
	var riverJobID int64
	s.Require().NoError(s.Pool.QueryRow(
		ctx,
		"INSERT INTO river_job (args, kind, max_attempts) VALUES ('{}'::jsonb, $1, 1) RETURNING id",
		workflow,
	).Scan(&riverJobID))
	var result job.Job
	s.Require().NoError(s.Pool.QueryRow(
		ctx,
		`INSERT INTO jobs (workflow, status, river_job_id, arguments, started_at, started_by, owner_teams)
		 VALUES ($1, $2, $3, $4, NOW(), (SELECT username FROM users WHERE id = $5), '{10,20}')
		 RETURNING id, started_at`,
		workflow,
		job.JobStatusRunning,
		riverJobID,
		arguments,
		s.starterUserID,
	).Scan(&result.ID, &result.StartedAt))
	result.RiverJobID = riverJobID
	result.Workflow = workflow
	result.Status = job.JobStatusRunning
	result.Arguments = arguments
	return result
}

func (s *JobRepositorySuite) withRepo(ctx context.Context, fn func(repo repository.JobRepository)) {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	fn(uow.JobRepo())
}

func (s *JobRepositorySuite) containsJobIDs(items []job.Job, ids []int64) {
	seen := make(map[int64]struct{}, len(items))
	for _, item := range items {
		seen[item.ID] = struct{}{}
	}
	for _, id := range ids {
		_, ok := seen[id]
		s.Require().True(ok)
	}
}

func (s *JobRepositorySuite) createUser(username string) int64 {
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

func TestJobRepositorySuite(t *testing.T) {
	suite.Run(t, new(JobRepositorySuite))
}
