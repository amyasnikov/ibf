//go:build integration

package helpers

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/amyasnikov/iacinator/internal/entrypoints"
)

type APISuite struct {
	DBSuite
	BaseURL string
}

func (s *APISuite) SetupSuite() {
	s.DBSuite.SetupSuite()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	s.Require().NoError(err)
	port := listener.Addr().(*net.TCPAddr).Port
	s.Require().NoError(listener.Close())

	s.BaseURL = fmt.Sprintf("http://127.0.0.1:%d", port)
	cfg := entrypoints.WebServerConfig{
		Host:     "127.0.0.1",
		Port:     port,
		DBString: s.DBURL,
		Debug:    false,
	}
	go func() {
		_ = cfg.StartServer(context.Background())
	}()
	s.Require().NoError(waitForHealthy(s.BaseURL+"/health", 5*time.Second))
}

func (s *APISuite) TearDownSuite() {
	s.DBSuite.TearDownSuite()
}

func waitForHealthy(url string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		resp, err := http.Get(url)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	return fmt.Errorf("server not healthy within %s", timeout)
}
