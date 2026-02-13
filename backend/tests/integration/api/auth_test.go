//go:build integration

package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/iacinator/tests/integration/helpers"
)

// AuthAPISuite tests authentication with auth enabled.
type AuthAPISuite struct {
	helpers.AuthAPISuite
}

func (s *AuthAPISuite) SetupTest() {
	s.TruncateTables("sessions", "data_files", "data_sources", "jobs", "users")
}

// --- Login tests ---

func (s *AuthAPISuite) TestLoginHappyPath() {
	s.CreateUser(context.Background(), "alice", "alice@example.com", "password123", false)

	client := s.NewCookieClient()
	resp := s.PostJSONWithClient(client, "/api/v1/login", map[string]string{
		"username": "alice",
		"password": "password123",
	})
	defer resp.Body.Close()

	s.Equal(http.StatusOK, resp.StatusCode)

	var got loginResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	s.Equal("alice", got.Username)
	s.NotZero(got.ID)

	s.Require().True(s.HasSessionCookie(resp))
}

func (s *AuthAPISuite) TestLoginWrongPassword() {
	s.CreateUser(context.Background(), "alice", "alice@example.com", "password123", false)

	resp := s.PostJSON("/api/v1/login", map[string]string{
		"username": "alice",
		"password": "wrongpassword",
	})
	defer resp.Body.Close()

	s.Equal(http.StatusUnauthorized, resp.StatusCode)
}

func (s *AuthAPISuite) TestLoginUserNotFound() {
	resp := s.PostJSON("/api/v1/login", map[string]string{
		"username": "nonexistent",
		"password": "password123",
	})
	defer resp.Body.Close()

	s.Equal(http.StatusUnauthorized, resp.StatusCode)
}

// --- Logout tests ---

func (s *AuthAPISuite) TestLogoutHappyPath() {
	s.CreateUser(context.Background(), "alice", "alice@example.com", "password123", false)

	client := s.LoginAs("alice", "password123")

	logoutResp := s.PostJSONWithClient(client, "/api/v1/logout", nil)
	defer logoutResp.Body.Close()
	s.Equal(http.StatusOK, logoutResp.StatusCode)

	// After logout, protected routes should be 401
	getResp := s.GetWithClient(client, "/api/v1/datasources")
	defer getResp.Body.Close()
	s.Equal(http.StatusUnauthorized, getResp.StatusCode)
}

// --- Auth middleware tests ---

func (s *AuthAPISuite) TestProtectedRouteWithoutAuth() {
	resp := s.GetNoAuth("/api/v1/datasources")
	defer resp.Body.Close()

	s.Equal(http.StatusUnauthorized, resp.StatusCode)
}

func (s *AuthAPISuite) TestProtectedRouteWithValidSession() {
	s.CreateUser(context.Background(), "alice", "alice@example.com", "password123", false)

	client := s.LoginAs("alice", "password123")

	getResp := s.GetWithClient(client, "/api/v1/datasources")
	defer getResp.Body.Close()
	s.Equal(http.StatusOK, getResp.StatusCode)
}

func (s *AuthAPISuite) TestHealthCheckNoAuthRequired() {
	resp := s.GetNoAuth("/health")
	defer resp.Body.Close()

	s.Equal(http.StatusOK, resp.StatusCode)
}

func (s *AuthAPISuite) TestLoginNoAuthRequired() {
	resp := s.PostJSON("/api/v1/login", map[string]string{
		"username": "nobody",
		"password": "badpassword",
	})
	defer resp.Body.Close()

	// Should get 401 from invalid credentials, NOT from auth middleware
	s.Equal(http.StatusUnauthorized, resp.StatusCode)
	var errResp errorResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&errResp))
	s.Equal("authentication failed", errResp.Error)
}

// --- User CRUD tests ---

func (s *AuthAPISuite) TestCreateUserBySuperuser() {
	s.CreateUser(context.Background(), "admin", "admin@example.com", "password123", true)

	client := s.LoginAs("admin", "password123")

	resp := s.PostJSONWithClient(client, "/api/v1/users", map[string]any{
		"username": "bob",
		"email":    "bob@example.com",
		"password": "securepassword",
	})
	defer resp.Body.Close()

	s.Equal(http.StatusCreated, resp.StatusCode)

	var got userCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	s.NotZero(got.ID)
	s.Equal("bob", got.Username)
}

func (s *AuthAPISuite) TestCreateUserByNonSuperuserRejected() {
	s.CreateUser(context.Background(), "alice", "alice@example.com", "password123", false)

	client := s.LoginAs("alice", "password123")

	resp := s.PostJSONWithClient(client, "/api/v1/users", map[string]any{
		"username": "bob",
		"email":    "bob@example.com",
		"password": "securepassword",
	})
	defer resp.Body.Close()

	s.Equal(http.StatusForbidden, resp.StatusCode)
}

func (s *AuthAPISuite) TestListUsers() {
	s.CreateUser(context.Background(), "admin", "admin@example.com", "password123", true)
	s.CreateUser(context.Background(), "alice", "alice@example.com", "password123", false)

	client := s.LoginAs("admin", "password123")

	resp := s.GetWithClient(client, "/api/v1/users")
	defer resp.Body.Close()

	s.Equal(http.StatusOK, resp.StatusCode)

	var got listResponse[userResponse]
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	s.Equal(2, got.Total)
	s.Len(got.Items, 2)
}

func (s *AuthAPISuite) TestGetUserByID() {
	userID := s.CreateUser(context.Background(), "admin", "admin@example.com", "password123", true)

	client := s.LoginAs("admin", "password123")

	resp := s.GetWithClient(client, fmt.Sprintf("/api/v1/users/%d", userID))
	defer resp.Body.Close()

	s.Equal(http.StatusOK, resp.StatusCode)

	var got userResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	s.Equal("admin", got.Username)
	s.Equal("admin@example.com", got.Email)
}

func (s *AuthAPISuite) TestUpdateUserSelf() {
	userID := s.CreateUser(context.Background(), "alice", "alice@example.com", "password123", false)

	client := s.LoginAs("alice", "password123")

	resp := s.PatchJSONWithClient(client, fmt.Sprintf("/api/v1/users/%d", userID), map[string]any{
		"email": "newalice@example.com",
	})
	defer resp.Body.Close()

	s.Equal(http.StatusOK, resp.StatusCode)

	getResp := s.GetWithClient(client, fmt.Sprintf("/api/v1/users/%d", userID))
	defer getResp.Body.Close()
	var got userResponse
	s.Require().NoError(json.NewDecoder(getResp.Body).Decode(&got))
	s.Equal("newalice@example.com", got.Email)
}

func (s *AuthAPISuite) TestUpdateOtherUserByNonSuperuserRejected() {
	s.CreateUser(context.Background(), "alice", "alice@example.com", "password123", false)
	bobID := s.CreateUser(context.Background(), "bob", "bob@example.com", "password123", false)

	client := s.LoginAs("alice", "password123")

	resp := s.PatchJSONWithClient(client, fmt.Sprintf("/api/v1/users/%d", bobID), map[string]any{
		"email": "hacked@example.com",
	})
	defer resp.Body.Close()

	s.Equal(http.StatusBadRequest, resp.StatusCode)
}

// --- Types ---

type loginResponse struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

type userCreateResponse struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}

type userResponse struct {
	ID          int64  `json:"id"`
	Username    string `json:"username"`
	Email       string `json:"email"`
	IsSuperuser bool   `json:"is_superuser"`
}

func TestAuthAPISuite(t *testing.T) {
	suite.Run(t, new(AuthAPISuite))
}
