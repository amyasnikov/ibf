//go:build integration

package entrypoints_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/infrabuf/internal/entrypoints"
	"github.com/amyasnikov/infrabuf/tests/integration/helpers"
)

type WebServerSuite struct {
	helpers.DBSuite
}

func (s *WebServerSuite) TestStartServerAndPublicRoutes() {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	s.Require().NoError(err)
	port := listener.Addr().(*net.TCPAddr).Port
	s.Require().NoError(listener.Close())

	cfg := entrypoints.WebServerConfig{
		Host:        "127.0.0.1",
		Port:        port,
		DBString:    s.DBURL,
		Debug:       false,
		DisableAuth: true,
	}
	go func() {
		_ = cfg.StartServer(context.Background())
	}()

	baseURL := fmt.Sprintf("http://127.0.0.1:%d", port)
	s.Require().NoError(waitForHealthy(baseURL+"/api/v1/health", 5*time.Second))

	resp, err := http.Get(baseURL + "/api/v1/health")
	s.Require().NoError(err)
	defer resp.Body.Close()

	s.Equal(http.StatusOK, resp.StatusCode)

	var body map[string]any
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&body))
	s.Equal(true, body["healthy"])

	swaggerResp, err := http.Get(baseURL + "/api/v1/swagger/openapi.json")
	s.Require().NoError(err)
	defer swaggerResp.Body.Close()
	s.Equal(http.StatusOK, swaggerResp.StatusCode)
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

func TestWebServerSuite(t *testing.T) {
	suite.Run(t, new(WebServerSuite))
}
