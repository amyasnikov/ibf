//go:build integration

package entrypoints_test

import (
	"context"
	"fmt"
	"net"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/infrabuf/internal/entrypoints"
	"github.com/amyasnikov/infrabuf/tests/integration/helpers"
)

type RunAllSuite struct {
	helpers.DBSuite
}

func (s *RunAllSuite) TestRunAndShutdown() {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	s.Require().NoError(err)
	port := listener.Addr().(*net.TCPAddr).Port
	s.Require().NoError(listener.Close())

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	cfg := entrypoints.RunAllConfig{
		WebServer: entrypoints.WebServerConfig{
			Host:        "127.0.0.1",
			Port:        port,
			DBString:    s.DBURL,
			DisableAuth: true,
		},
		Worker: entrypoints.WorkerConfig{
			DBString:    s.DBURL,
			MaxParallel: 1,
			SyncConfig: entrypoints.SyncConfig{
				FileBatchSize: 1,
				TmpDir:        os.TempDir(),
			},
		},
	}
	go func() { errCh <- cfg.Run(ctx) }()

	baseURL := fmt.Sprintf("http://127.0.0.1:%d", port)
	s.Require().NoError(waitForHealthy(baseURL+"/api/v1/health", 5*time.Second))
	cancel()

	select {
	case err := <-errCh:
		s.Require().NoError(err)
	case <-time.After(5 * time.Second):
		s.Fail("runall did not stop after cancellation")
	}
}

func TestRunAllSuite(t *testing.T) {
	suite.Run(t, new(RunAllSuite))
}
