//go:build integration

package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/tests/integration/helpers"
)

// AuthAPISuite tests authentication with auth enabled.
type AuthAPISuite struct {
	helpers.AuthAPISuite
}

func (s *AuthAPISuite) SetupTest() {
	s.TruncateTables("sessions", "data_files", "data_sources", "jobs", "team_users", "teams", "users")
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

func (s *AuthAPISuite) TestLoginRequiresPassword() {
	for _, request := range []map[string]string{
		{"username": "alice"},
		{"username": "alice", "password": ""},
	} {
		resp := s.PostJSON("/api/v1/login", request)
		defer resp.Body.Close()
		s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
		s.False(s.HasSessionCookie(resp))
	}
}

// --- Logout tests ---

func (s *AuthAPISuite) TestLogoutHappyPath() {
	s.CreateUser(context.Background(), "alice", "alice@example.com", "password123", false)

	client := s.LoginAs("alice", "password123")

	logoutResp := s.PostJSONWithClient(client, "/api/v1/logout", nil)
	defer logoutResp.Body.Close()
	s.Equal(http.StatusOK, logoutResp.StatusCode)

	// After logout, protected routes should be 401
	getResp := s.GetWithClient(client, "/api/v1/users")
	defer getResp.Body.Close()
	s.Equal(http.StatusUnauthorized, getResp.StatusCode)
}

// --- Auth middleware tests ---

func (s *AuthAPISuite) TestProtectedRouteWithoutAuth() {
	resp := s.GetNoAuth("/api/v1/users")
	defer resp.Body.Close()

	s.Equal(http.StatusUnauthorized, resp.StatusCode)
}

func (s *AuthAPISuite) TestProtectedRouteWithValidSession() {
	s.CreateUser(context.Background(), "alice", "alice@example.com", "password123", false)

	client := s.LoginAs("alice", "password123")

	getResp := s.GetWithClient(client, "/api/v1/users")
	defer getResp.Body.Close()
	s.Equal(http.StatusOK, getResp.StatusCode)
}

func (s *AuthAPISuite) TestHealthCheckNoAuthRequired() {
	resp := s.GetNoAuth("/api/v1/health")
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
	s.Equal("authentication", errResp.Category)
}

func (s *AuthAPISuite) TestInfraConsumerCannotImportResources() {
	ctx := context.Background()
	consumerID := s.CreateUser(ctx, "consumer", "consumer@example.com", "password123", false)
	var ownerTeamID, consumerTeamID, infraID, scopeID int64
	s.Require().NoError(s.Pool.QueryRow(ctx,
		`INSERT INTO teams (short_name, full_name) VALUES ('OWN', 'Owner') RETURNING id`,
	).Scan(&ownerTeamID))
	s.Require().NoError(s.Pool.QueryRow(ctx,
		`INSERT INTO teams (short_name, full_name) VALUES ('APP', 'Consumer') RETURNING id`,
	).Scan(&consumerTeamID))
	_, err := s.Pool.Exec(ctx, `INSERT INTO team_users (user_id, team_id) VALUES ($1, $2)`, consumerID, consumerTeamID)
	s.Require().NoError(err)
	s.Require().NoError(s.Pool.QueryRow(ctx,
		`INSERT INTO infras (team_id, name, description, type, dedup_is_suffix)
		 VALUES ($1, 'core', '', 'terraform', false) RETURNING id`, ownerTeamID,
	).Scan(&infraID))
	s.Require().NoError(s.Pool.QueryRow(ctx,
		`INSERT INTO infra_scopes (infra_id, name, deduplicator, granted_to)
		 VALUES ($1, 'prod', 'prd', $2) RETURNING id`, infraID, consumerTeamID,
	).Scan(&scopeID))

	client := s.LoginAs("consumer", "password123")
	requests := []struct {
		path string
		body any
	}{
		{fmt.Sprintf("/api/v1/scopes/%d/calcimport", scopeID), map[string]any{"block_ids": []int64{1}}},
		{fmt.Sprintf("/api/v1/scopes/%d/doimport", scopeID), map[string]any{
			"import_resources": []map[string]string{{"name": "module.app.test_item.main", "id": "one"}},
		}},
	}
	for _, request := range requests {
		resp := s.PostJSONWithClient(client, request.path, request.body)
		resp.Body.Close()
		s.Equal(http.StatusForbidden, resp.StatusCode)
	}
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
	aliceID := s.CreateUser(context.Background(), "alice", "alice@example.com", "password123", false)

	var teamID int64
	err := s.Pool.QueryRow(
		context.Background(),
		"INSERT INTO teams (short_name, full_name) VALUES ($1, $2) RETURNING id",
		"PLAT",
		"Platform Engineering",
	).Scan(&teamID)
	s.Require().NoError(err)
	_, err = s.Pool.Exec(
		context.Background(),
		"INSERT INTO team_users (user_id, team_id) VALUES ($1, $2)",
		aliceID,
		teamID,
	)
	s.Require().NoError(err)

	client := s.LoginAs("admin", "password123")

	resp := s.GetWithClient(client, "/api/v1/users")
	defer resp.Body.Close()

	s.Equal(http.StatusOK, resp.StatusCode)

	var got listResponse[userResponse]
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	s.Equal(2, got.Total)
	s.True(got.LastPage)
	s.Require().Len(got.Items, 2)
	s.Empty(got.Items[0].Teams)
	s.Equal([]meta.Link{{ID: teamID, Name: "PLAT"}}, got.Items[1].Teams)
}

func (s *AuthAPISuite) TestListUsersPagination() {
	ctx := context.Background()
	s.CreateUser(ctx, "admin", "admin@example.com", "password123", true)
	s.CreateUser(ctx, "u1", "u1@example.com", "password123", false)
	s.CreateUser(ctx, "u2", "u2@example.com", "password123", false)
	s.CreateUser(ctx, "u3", "u3@example.com", "password123", false)

	client := s.LoginAs("admin", "password123")

	first := s.fetchUsers(client, url.Values{"page": {"1"}, "size": {"2"}})
	s.False(first.LastPage)
	s.Equal(4, first.Total)
	s.Len(first.Items, 2)

	second := s.fetchUsers(client, url.Values{"page": {"2"}, "size": {"2"}})
	s.True(second.LastPage)
	s.Equal(4, second.Total)
	s.Len(second.Items, 2)
}

func (s *AuthAPISuite) TestListUsersSortByUsername() {
	ctx := context.Background()
	s.CreateUser(ctx, "admin", "admin@example.com", "password123", true)
	s.CreateUser(ctx, "zebra", "zebra@example.com", "password123", false)
	s.CreateUser(ctx, "alice", "alice2@example.com", "password123", false)
	s.CreateUser(ctx, "mike", "mike@example.com", "password123", false)

	client := s.LoginAs("admin", "password123")
	got := s.fetchUsers(client, url.Values{"sort": {"username"}, "page": {"1"}, "size": {"10"}})

	s.Equal(4, got.Total)
	s.Require().Len(got.Items, 4)
	s.Equal("admin", got.Items[0].Username)
	s.Equal("alice", got.Items[1].Username)
	s.Equal("mike", got.Items[2].Username)
	s.Equal("zebra", got.Items[3].Username)
}

func (s *AuthAPISuite) TestListUsersFilterIsSuperuser() {
	ctx := context.Background()
	s.CreateUser(ctx, "admin", "admin@example.com", "password123", true)
	s.CreateUser(ctx, "alice", "alice@example.com", "password123", false)
	s.CreateUser(ctx, "bob", "bob@example.com", "password123", false)

	client := s.LoginAs("admin", "password123")

	superOnly := s.fetchUsers(client, url.Values{"is_superuser": {"true"}, "page": {"1"}, "size": {"10"}})
	s.Equal(1, superOnly.Total)
	s.Require().Len(superOnly.Items, 1)
	s.True(superOnly.Items[0].IsSuperuser)
	s.Equal("admin", superOnly.Items[0].Username)

	regularOnly := s.fetchUsers(client, url.Values{"is_superuser": {"false"}, "page": {"1"}, "size": {"10"}})
	s.Equal(2, regularOnly.Total)
	s.Require().Len(regularOnly.Items, 2)
	s.False(regularOnly.Items[0].IsSuperuser)
	s.False(regularOnly.Items[1].IsSuperuser)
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

func (s *AuthAPISuite) TestGetCurrentUser() {
	userID := s.CreateUser(context.Background(), "alice", "alice@example.com", "password123", false)

	client := s.LoginAs("alice", "password123")

	meResp := s.GetWithClient(client, "/api/v1/users/me")
	defer meResp.Body.Close()
	s.Equal(http.StatusOK, meResp.StatusCode)
	meBody, err := io.ReadAll(meResp.Body)
	s.Require().NoError(err)

	idResp := s.GetWithClient(client, fmt.Sprintf("/api/v1/users/%d", userID))
	defer idResp.Body.Close()
	s.Equal(http.StatusOK, idResp.StatusCode)
	idBody, err := io.ReadAll(idResp.Body)
	s.Require().NoError(err)

	s.JSONEq(string(idBody), string(meBody))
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

	s.Equal(http.StatusForbidden, resp.StatusCode)
}

func (s *AuthAPISuite) TestDeleteUserBySuperuser() {
	s.CreateUser(context.Background(), "admin", "admin@example.com", "password123", true)
	bobID := s.CreateUser(context.Background(), "bob", "bob@example.com", "password123", false)

	client := s.LoginAs("admin", "password123")

	resp := s.DeleteWithClient(client, fmt.Sprintf("/api/v1/users/%d", bobID))
	defer resp.Body.Close()

	s.Equal(http.StatusNoContent, resp.StatusCode)

	getResp := s.GetWithClient(client, fmt.Sprintf("/api/v1/users/%d", bobID))
	defer getResp.Body.Close()
	s.Equal(http.StatusNotFound, getResp.StatusCode)
}

func (s *AuthAPISuite) TestDeleteUserByNonSuperuserRejected() {
	s.CreateUser(context.Background(), "alice", "alice@example.com", "password123", false)
	bobID := s.CreateUser(context.Background(), "bob", "bob@example.com", "password123", false)

	client := s.LoginAs("alice", "password123")

	resp := s.DeleteWithClient(client, fmt.Sprintf("/api/v1/users/%d", bobID))
	defer resp.Body.Close()

	s.Equal(http.StatusForbidden, resp.StatusCode)

	getResp := s.GetWithClient(client, fmt.Sprintf("/api/v1/users/%d", bobID))
	defer getResp.Body.Close()
	s.Equal(http.StatusOK, getResp.StatusCode)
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
	ID          int64       `json:"id"`
	Username    string      `json:"username"`
	Email       string      `json:"email"`
	IsSuperuser bool        `json:"is_superuser"`
	Teams       []meta.Link `json:"teams"`
}

func (s *AuthAPISuite) fetchUsers(client *http.Client, q url.Values) listResponse[userResponse] {
	path := "/api/v1/users"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	resp := s.GetWithClient(client, path)
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var got listResponse[userResponse]
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func TestAuthAPISuite(t *testing.T) {
	suite.Run(t, new(AuthAPISuite))
}
