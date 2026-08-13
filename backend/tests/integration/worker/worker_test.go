//go:build integration

package worker

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/entrypoints"
	"github.com/amyasnikov/iacinator/internal/infra/db"
	infraworker "github.com/amyasnikov/iacinator/internal/infra/worker"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/tests/integration/helpers"
)

type WorkerIntegrationSuite struct {
	helpers.DBSuite
	workerCancel  context.CancelFunc
	tmpDir        string
	starterUserID int64
}

func (s *WorkerIntegrationSuite) SetupSuite() {
	s.DBSuite.SetupSuite()
	s.tmpDir = filepath.Join(os.TempDir(), "iacinator_worker_test")
	s.Require().NoError(os.MkdirAll(s.tmpDir, 0o755))

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	cfg := entrypoints.WorkerConfig{
		DBString:    s.DBURL,
		MaxParallel: 1,
		SyncConfig: entrypoints.SyncConfig{
			FileBatchSize: 1,
			TmpDir:        s.tmpDir,
		},
	}
	go func() {
		errCh <- cfg.Run(ctx)
	}()
	select {
	case err := <-errCh:
		s.Require().NoError(err)
	case <-time.After(200 * time.Millisecond):
	}
	s.workerCancel = cancel
}

func (s *WorkerIntegrationSuite) TearDownSuite() {
	if s.workerCancel != nil {
		s.workerCancel()
	}
	s.DBSuite.TearDownSuite()
}

func (s *WorkerIntegrationSuite) SetupTest() {
	s.TruncateTables("jobs", "users")
	s.starterUserID = s.createUser("worker-starter")
}

func (s *WorkerIntegrationSuite) TestSampleJobRunsAndCompletes() {
	ctx := context.Background()
	created, err := s.enqueueSampleJob(ctx, "hello", false)
	s.Require().NoError(err)
	s.NotZero(created.ID)
	s.Require().NotNil(created.RiverJobID)

	s.True(
		created.Status == job.JobStatusPending,
		"unexpected initial status: %s",
		created.Status,
	)

	completed := s.waitForJobStatus(ctx, created.ID, job.JobStatusCompleted, 5*time.Second)
	s.Equal(job.JobStatusCompleted, completed.Status)
	s.NotNil(completed.FinishedAt)
}

func (s *WorkerIntegrationSuite) TestSampleJobLogsWritten() {
	ctx := context.Background()
	created, err := s.enqueueSampleJob(ctx, "hello", false)
	s.Require().NoError(err)

	completed := s.waitForJobStatus(ctx, created.ID, job.JobStatusCompleted, 5*time.Second)
	s.True(
		logContainsMessage(completed.Logs, "Sample job started"),
		"expected SampleWorker log entry to be present",
	)
}

func (s *WorkerIntegrationSuite) TestSampleJobFails() {
	ctx := context.Background()
	created, err := s.enqueueSampleJob(ctx, "hello", true)
	s.Require().NoError(err)

	failed := s.waitForJobStatus(ctx, created.ID, job.JobStatusFailed, 5*time.Second)
	s.Equal(job.JobStatusFailed, failed.Status)
	s.NotNil(failed.FinishedAt)
	s.True(
		logContainsMessage(failed.Logs, "Sample job started"),
		"expected SampleWorker log entry to be present",
	)
	s.True(
		logContainsMessage(failed.Logs, "sample job was supposed to fail"),
		"expected failure log entry to be present",
	)
}

func (s *WorkerIntegrationSuite) TestScheduledJobRollsBackWithUnitOfWork() {
	ctx := context.Background()
	client, err := infraworker.NewRiverClient(s.Pool, nil)
	s.Require().NoError(err)

	withUoW := db.WithPgUoW(s.Pool, true, func(conn *pgxpool.Conn) *db.PgUoW {
		return db.NewPgUoWWithJobRunner(conn, client)
	})
	rollbackErr := errors.New("rollback")
	err = withUoW(ctx, func(uow *db.PgUoW) error {
		_, scheduleErr := uow.JobRunner().RunJob(
			ctx,
			meta.Link{ID: s.starterUserID, Name: "worker-starter"},
			[]int64{1},
			&infraworker.SampleArgs{Message: "rollback"},
		)
		s.Require().NoError(scheduleErr)
		return rollbackErr
	})
	s.Require().ErrorIs(err, rollbackErr)

	var count int
	withReadUoW := db.WithPgUoW(s.Pool, false, db.NewPgUoW)
	s.Require().NoError(withReadUoW(ctx, func(uow *db.PgUoW) error {
		count, err = uow.JobRepo().Count(ctx)
		return err
	}))
	s.Zero(count)
}

func (s *WorkerIntegrationSuite) enqueueSampleJob(
	ctx context.Context,
	message string,
	fail bool,
) (job.Job, error) {
	client, err := infraworker.NewRiverClient(s.Pool, nil)
	if err != nil {
		return job.Job{}, err
	}
	var created job.Job
	withUoW := db.WithPgUoW(s.Pool, true, func(conn *pgxpool.Conn) *db.PgUoW {
		return db.NewPgUoWWithJobRunner(conn, client)
	})
	err = withUoW(ctx, func(uow *db.PgUoW) error {
		created, err = uow.JobRunner().RunJob(
			ctx,
			meta.Link{ID: s.starterUserID, Name: "worker-starter"},
			[]int64{1},
			&infraworker.SampleArgs{Message: message, Fail: fail},
		)
		return err
	})
	return created, err
}

func (s *WorkerIntegrationSuite) waitForJobStatus(
	ctx context.Context,
	jobID int64,
	status job.JobStatus,
	timeout time.Duration,
) job.Job {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		got := s.getJob(ctx, jobID)
		if got.Status == status {
			return got
		}
		time.Sleep(150 * time.Millisecond)
	}
	s.Require().Fail("job was not updated to expected status in time")
	return job.Job{}
}

func (s *WorkerIntegrationSuite) getJob(ctx context.Context, jobID int64) job.Job {
	var got job.Job
	s.withRepo(ctx, func(repo repository.JobRepository) {
		var err error
		got, err = repo.GetByID(ctx, jobID)
		s.Require().NoError(err)
	})
	return got
}

func (s *WorkerIntegrationSuite) withRepo(
	ctx context.Context,
	fn func(repo repository.JobRepository),
) {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	fn(uow.JobRepo())
}

func logContainsMessage(logs []job.LogMessage, message string) bool {
	for _, entry := range logs {
		if entry.Message == message {
			return true
		}
	}
	return false
}

func TestWorkerIntegrationSuite(t *testing.T) {
	suite.Run(t, new(WorkerIntegrationSuite))
}

func (s *WorkerIntegrationSuite) createUser(username string) int64 {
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
