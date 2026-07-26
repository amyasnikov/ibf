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
	startedByUserID int64
}

func (s *JobRepositorySuite) SetupTest() {
	s.TruncateTables("jobs", "users")
	s.startedByUserID = s.createUser("job-starter")
}

func (s *JobRepositorySuite) TestGetByID() {
	ctx := context.Background()
	var jobID int64
	s.withRepo(ctx, func(repo repository.JobRepository) {
		created, err := repo.StartNew(ctx, s.startedByUserID, job.WorkflowDSSync, []byte(`{"foo":"bar"}`))
		s.Require().NoError(err)
		jobID = created.ID
	})

	s.withRepo(ctx, func(repo repository.JobRepository) {
		got, err := repo.GetByID(ctx, jobID)
		s.Require().NoError(err)
		s.Equal(jobID, got.ID)
		s.Equal(job.WorkflowDSSync, got.Workflow)
		s.Equal(job.JobStatusRunning, got.Status)
		s.Equal(s.startedByUserID, got.StartedByUserID)
		s.Equal("job-starter", got.StartedByUsername)
	})
}

func (s *JobRepositorySuite) TestGetList() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.JobRepository) {
		first, err := repo.StartNew(ctx, s.startedByUserID, job.WorkflowDSSync, nil)
		s.Require().NoError(err)
		second, err := repo.StartNew(ctx, s.startedByUserID, job.WorkflowDSSync, []byte(`{"bar":1}`))
		s.Require().NoError(err)

		list, err := repo.GetList(ctx, repository.WithPage(1), repository.WithPageSize(10))
		s.Require().NoError(err)
		s.Len(list.Items, 2)
		s.Equal(10, list.PageSize)
		s.containsJobIDs(list.Items, []int64{first.ID, second.ID})
	})
}

func (s *JobRepositorySuite) TestStartNew() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.JobRepository) {
		created, err := repo.StartNew(ctx, s.startedByUserID, job.WorkflowDSSync, []byte(`{"a":1}`))
		s.Require().NoError(err)
		s.NotZero(created.ID)
		s.Equal(job.JobStatusRunning, created.Status)
		s.NotNil(created.StartedAt)
		s.Equal(s.startedByUserID, created.StartedByUserID)

		got, err := repo.GetByID(ctx, created.ID)
		s.Require().NoError(err)
		s.Equal(s.startedByUserID, got.StartedByUserID)
		s.Equal("job-starter", got.StartedByUsername)
		var args struct {
			A int `json:"a"`
		}
		s.Require().NoError(json.Unmarshal(got.Arguments, &args))
		s.Equal(1, args.A)
	})
}

func (s *JobRepositorySuite) TestUpdate() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.JobRepository) {
		created, err := repo.StartNew(ctx, s.startedByUserID, job.WorkflowDSSync, []byte(`{"a":1}`))
		s.Require().NoError(err)

		finishedAt := time.Now().UTC()
		created.Status = job.JobStatusCompleted
		created.FinishedAt = &finishedAt
		err = repo.Update(ctx, created)
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, created.ID)
		s.Require().NoError(err)
		s.Equal(job.JobStatusCompleted, got.Status)
		s.NotNil(got.FinishedAt)
	})
}

func (s *JobRepositorySuite) TestDelete() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.JobRepository) {
		created, err := repo.StartNew(ctx, s.startedByUserID, job.WorkflowDSSync, nil)
		s.Require().NoError(err)

		err = repo.Delete(ctx, created.ID)
		s.Require().NoError(err)

		_, err = repo.GetByID(ctx, created.ID)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *JobRepositorySuite) TestGetDeletePreviewIsEmpty() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.JobRepository) {
		created, err := repo.StartNew(ctx, s.startedByUserID, job.WorkflowDSSync, nil)
		s.Require().NoError(err)

		preview, err := repo.GetDeletePreview(ctx, created.ID)
		s.Require().NoError(err)
		s.Equal(0, preview.PreventingDeletion.Total)
		s.Empty(preview.PreventingDeletion.Entities)
		s.Equal(0, preview.CascadeDeleted.Total)
		s.Empty(preview.CascadeDeleted.Entities)
	})
}

func (s *JobRepositorySuite) withRepo(ctx context.Context, fn func(repo repository.JobRepository)) {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	fn(uow.JobRepo())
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

func TestJobRepositorySuite(t *testing.T) {
	suite.Run(t, new(JobRepositorySuite))
}
