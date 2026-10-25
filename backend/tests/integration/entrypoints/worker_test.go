//go:build integration

package entrypoints_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/infrabuf/internal/entrypoints"
	"github.com/amyasnikov/infrabuf/tests/integration/helpers"
)

type WorkerSuite struct {
	helpers.DBSuite
}

func (s *WorkerSuite) TestRunStopsCleanlyWhenCanceledDuringStartup() {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	cfg := entrypoints.WorkerConfig{
		DBString:    s.DBURL,
		MaxParallel: 1,
		SyncConfig: entrypoints.SyncConfig{
			FileBatchSize: 1,
			TmpDir:        s.T().TempDir(),
		},
	}
	s.NoError(cfg.Run(ctx))
}

func TestWorkerSuite(t *testing.T) {
	suite.Run(t, new(WorkerSuite))
}
