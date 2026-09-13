//go:build integration

package helpers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/cookiejar"
	"time"

	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/entrypoints"
	"github.com/amyasnikov/iacinator/internal/infra/db"
)

type APISuite struct {
	DBSuite
	BaseURL string
}

func (s *APISuite) SetupSuite() {
	s.DBSuite.SetupSuite()
	s.EnsureMockAuthUser()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	s.Require().NoError(err)
	port := listener.Addr().(*net.TCPAddr).Port
	s.Require().NoError(listener.Close())

	s.BaseURL = fmt.Sprintf("http://127.0.0.1:%d", port)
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
	s.Require().NoError(waitForHealthy(s.BaseURL+"/api/v1/health", 5*time.Second))
}

func (s *APISuite) TearDownSuite() {
	s.DBSuite.TearDownSuite()
}

// AuthAPISuite starts a web server with authentication enabled.
type AuthAPISuite struct {
	DBSuite
	BaseURL string
}

func (s *AuthAPISuite) SetupSuite() {
	s.DBSuite.SetupSuite()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	s.Require().NoError(err)
	port := listener.Addr().(*net.TCPAddr).Port
	s.Require().NoError(listener.Close())

	s.BaseURL = fmt.Sprintf("http://127.0.0.1:%d", port)
	cfg := entrypoints.WebServerConfig{
		Host:        "127.0.0.1",
		Port:        port,
		DBString:    s.DBURL,
		Debug:       false,
		DisableAuth: false,
	}
	go func() {
		_ = cfg.StartServer(context.Background())
	}()
	s.Require().NoError(waitForHealthy(s.BaseURL+"/api/v1/health", 5*time.Second))
}

func (s *AuthAPISuite) TearDownSuite() {
	s.DBSuite.TearDownSuite()
}

// CreateUser inserts a user directly via the repository, bypassing the API.
func (s *AuthAPISuite) CreateUser(ctx context.Context, username, email, password string, superuser bool) int64 {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	u := user.User{
		Username:       username,
		Email:          email,
		IsSuperuser:    superuser,
		IdentitySource: user.IdentitySourceLocal,
	}
	s.Require().NoError(u.SetPassword(password))

	uow := db.NewPgUoW(conn)
	created, err := uow.UserRepo().Create(ctx, u)
	s.Require().NoError(err)
	return created.Obj.ID
}

// NewCookieClient returns an http.Client with a cookie jar for session tracking.
func (s *AuthAPISuite) NewCookieClient() *http.Client {
	jar, err := cookiejar.New(nil)
	s.Require().NoError(err)
	return &http.Client{Jar: jar}
}

// LoginAs creates a cookie client, logs in with the given credentials, and returns the client.
func (s *AuthAPISuite) LoginAs(username, password string) *http.Client {
	client := s.NewCookieClient()
	resp := s.PostJSONWithClient(client, "/api/v1/login", map[string]string{
		"username": username,
		"password": password,
	})
	resp.Body.Close()
	s.Require().Equal(http.StatusOK, resp.StatusCode)
	return client
}

// PostJSON sends a POST request with JSON body without a cookie jar.
func (s *AuthAPISuite) PostJSON(path string, body any) *http.Response {
	payload, err := json.Marshal(body)
	s.Require().NoError(err)
	resp, err := http.Post(s.BaseURL+path, "application/json", bytes.NewReader(payload))
	s.Require().NoError(err)
	return resp
}

// PostJSONWithClient sends a POST request with JSON body using the given client.
func (s *AuthAPISuite) PostJSONWithClient(client *http.Client, path string, body any) *http.Response {
	var payload []byte
	if body != nil {
		var err error
		payload, err = json.Marshal(body)
		s.Require().NoError(err)
	}
	resp, err := client.Post(s.BaseURL+path, "application/json", bytes.NewReader(payload))
	s.Require().NoError(err)
	return resp
}

// PatchJSONWithClient sends a PATCH request with JSON body using the given client.
func (s *AuthAPISuite) PatchJSONWithClient(client *http.Client, path string, body any) *http.Response {
	payload, err := json.Marshal(body)
	s.Require().NoError(err)
	req, err := http.NewRequest(http.MethodPatch, s.BaseURL+path, bytes.NewReader(payload))
	s.Require().NoError(err)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	s.Require().NoError(err)
	return resp
}

// DeleteWithClient sends a DELETE request using the given client.
func (s *AuthAPISuite) DeleteWithClient(client *http.Client, path string) *http.Response {
	req, err := http.NewRequest(http.MethodDelete, s.BaseURL+path, nil)
	s.Require().NoError(err)
	resp, err := client.Do(req)
	s.Require().NoError(err)
	return resp
}

// GetWithClient sends a GET request using the given client.
func (s *AuthAPISuite) GetWithClient(client *http.Client, path string) *http.Response {
	resp, err := client.Get(s.BaseURL + path)
	s.Require().NoError(err)
	return resp
}

// GetNoAuth sends a GET request without any cookie jar.
func (s *AuthAPISuite) GetNoAuth(path string) *http.Response {
	resp, err := http.Get(s.BaseURL + path)
	s.Require().NoError(err)
	return resp
}

// HasSessionCookie checks whether the response contains a non-empty session_id cookie.
func (s *AuthAPISuite) HasSessionCookie(resp *http.Response) bool {
	for _, cookie := range resp.Cookies() {
		if cookie.Name == "session_id" && cookie.Value != "" {
			return true
		}
	}
	return false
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
