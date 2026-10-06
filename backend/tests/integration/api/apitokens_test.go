//go:build integration

package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/service"
	"github.com/amyasnikov/infrabuf/internal/service/auth"
)

func (s *AuthAPISuite) TestApiTokenLifecycle() {
	ctx := context.Background()
	aliceID := s.CreateUser(ctx, "alice", "alice@example.com", "password123", false)
	bobID := s.CreateUser(ctx, "bob", "bob@example.com", "password123", false)
	adminID := s.CreateUser(ctx, "admin", "admin@example.com", "password123", true)
	alice := s.LoginAs("alice", "password123")
	bob := s.LoginAs("bob", "password123")
	admin := s.LoginAs("admin", "password123")

	resp := s.PostJSONWithClient(alice, "/api/v1/apitokens", auth.ApiTokenCreateRequest{Name: "alice-token"})
	defer resp.Body.Close()
	s.Require().Equal(http.StatusCreated, resp.StatusCode)
	var created auth.ApiTokenCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
	parsed, err := user.ParseToken(created.Token)
	s.Require().NoError(err)
	s.Equal(parsed.ID, created.ID)
	s.Equal(aliceID, created.User.ID)
	s.False(created.CreatedAt.IsZero())
	s.Nil(created.ExpiresAt)
	s.False(created.ReadOnly)
	header := "Bearer " + created.Token

	resp = s.apiTokenRequest(http.DefaultClient, http.MethodGet, "/api/v1/users/me", header, nil)
	defer resp.Body.Close()
	s.Require().Equal(http.StatusOK, resp.StatusCode)
	var me auth.UserDTO
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&me))
	s.Equal(aliceID, me.ID)
	resp = s.apiTokenRequest(http.DefaultClient, http.MethodGet, "/api/v1/users/me", "bearer "+created.Token, nil)
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)
	wrongSecret := user.GenerateToken()
	wrongSecret.ID = created.ID
	resp = s.apiTokenRequest(alice, http.MethodGet, "/api/v1/users/me", "Bearer "+wrongSecret.RawToken(), nil)
	defer resp.Body.Close()
	s.Equal(http.StatusUnauthorized, resp.StatusCode)
	resp = s.apiTokenRequest(http.DefaultClient, http.MethodPost, "/api/v1/apitokens", header,
		auth.ApiTokenCreateRequest{Name: "replacement"})
	defer resp.Body.Close()
	s.Require().Equal(http.StatusCreated, resp.StatusCode)
	var replacement auth.ApiTokenCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&replacement))
	s.Equal(aliceID, replacement.User.ID)
	replacementHeader := "Bearer " + replacement.Token
	resp = s.apiTokenRequest(http.DefaultClient, http.MethodGet, "/api/v1/users/me", replacementHeader, nil)
	defer resp.Body.Close()
	s.Require().Equal(http.StatusOK, resp.StatusCode)
	resp = s.apiTokenRequest(http.DefaultClient, http.MethodDelete,
		fmt.Sprintf("/api/v1/apitokens/%d", replacement.ID), replacementHeader, nil)
	defer resp.Body.Close()
	s.Require().Equal(http.StatusNoContent, resp.StatusCode)

	resp = s.PostJSONWithClient(bob, "/api/v1/apitokens", auth.ApiTokenCreateRequest{Name: "bob-token", ReadOnly: true})
	defer resp.Body.Close()
	s.Require().Equal(http.StatusCreated, resp.StatusCode)
	var bobsToken auth.ApiTokenCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&bobsToken))
	resp = s.PostJSONWithClient(admin, "/api/v1/apitokens", auth.ApiTokenCreateRequest{Name: "z-admin-token"})
	defer resp.Body.Close()
	s.Require().Equal(http.StatusCreated, resp.StatusCode)

	for _, tc := range []struct {
		client *http.Client
		path   string
		total  int
		items  int
		last   bool
		userID int64
	}{
		{alice, "/api/v1/apitokens", 1, 1, true, aliceID},
		{alice, "/api/v1/apitokens?q=bob", 0, 0, true, 0},
		{admin, "/api/v1/apitokens?read_only=true", 1, 1, true, bobID},
		{admin, "/api/v1/apitokens?read_only=false", 2, 2, true, 0},
		{admin, "/api/v1/apitokens?read_only=false&size=1&sort=name", 2, 1, false, aliceID},
		{admin, "/api/v1/apitokens?read_only=true&mine=true", 0, 0, true, 0},
		{admin, fmt.Sprintf("/api/v1/apitokens?read_only=true&user=%d", bobID), 1, 1, true, bobID},
		{alice, "/api/v1/apitokens?read_only=true", 0, 0, true, 0},
		{alice, "/api/v1/apitokens?read_only=false", 1, 1, true, aliceID},
		{bob, "/api/v1/apitokens?read_only=true&name=bob-token", 1, 1, true, bobID},
		{admin, "/api/v1/apitokens?size=1&sort=name", 3, 1, false, aliceID},
		{admin, "/api/v1/apitokens?size=1&page=2&sort=name", 3, 1, false, bobID},
		{admin, "/api/v1/apitokens?name=bob-token", 1, 1, true, bobID},
		{admin, fmt.Sprintf("/api/v1/apitokens?user=%d", bobID), 1, 1, true, bobID},
		{alice, fmt.Sprintf("/api/v1/apitokens?user=%d", aliceID), 1, 1, true, aliceID},
		{alice, fmt.Sprintf("/api/v1/apitokens?user=%d", bobID), 0, 0, true, 0},
		{admin, "/api/v1/apitokens?mine=true", 1, 1, true, adminID},
		{admin, "/api/v1/apitokens?mine=false", 3, 3, true, 0},
		{admin, "/api/v1/apitokens", 3, 3, true, 0},
		{admin, fmt.Sprintf("/api/v1/apitokens?mine=true&user=%d", aliceID), 0, 0, true, 0},
		{alice, "/api/v1/apitokens?mine=true", 1, 1, true, aliceID},
		{alice, "/api/v1/apitokens?mine=false", 1, 1, true, aliceID},
	} {
		resp = s.GetWithClient(tc.client, tc.path)
		defer resp.Body.Close()
		s.Require().Equal(http.StatusOK, resp.StatusCode)
		body, err := io.ReadAll(resp.Body)
		s.Require().NoError(err)
		s.NotContains(string(body), created.Token)
		s.NotContains(string(body), "token_hash")
		var listed service.ListContainer[auth.ApiTokenDTO]
		s.Require().NoError(json.Unmarshal(body, &listed))
		s.Equal(tc.total, listed.Total)
		s.Len(listed.Items, tc.items)
		s.Equal(tc.last, listed.LastPage)
		for _, token := range listed.Items {
			if strings.Contains(tc.path, "read_only=") {
				s.Equal(strings.Contains(tc.path, "read_only=true"), token.ReadOnly)
			}
			if tc.userID != 0 {
				s.Equal(tc.userID, token.User.ID)
			}
		}
	}
	resp = s.DeleteWithClient(alice, fmt.Sprintf("/api/v1/apitokens/%d", bobsToken.ID))
	defer resp.Body.Close()
	s.Equal(http.StatusForbidden, resp.StatusCode)
	resp = s.DeleteWithClient(admin, fmt.Sprintf("/api/v1/apitokens/%d", created.ID))
	defer resp.Body.Close()
	s.Equal(http.StatusNoContent, resp.StatusCode)
	resp = s.apiTokenRequest(http.DefaultClient, http.MethodGet, "/api/v1/users/me", header, nil)
	defer resp.Body.Close()
	s.Equal(http.StatusUnauthorized, resp.StatusCode)
	resp = s.DeleteWithClient(bob, fmt.Sprintf("/api/v1/apitokens/%d", bobsToken.ID))
	defer resp.Body.Close()
	s.Equal(http.StatusNoContent, resp.StatusCode)
}

func (s *AuthAPISuite) TestApiTokenCreateForUser() {
	ctx := context.Background()
	aliceID := s.CreateUser(ctx, "alice", "alice@example.com", "password123", false)
	bobID := s.CreateUser(ctx, "bob", "bob@example.com", "password123", false)
	s.CreateUser(ctx, "admin", "admin@example.com", "password123", true)
	alice := s.LoginAs("alice", "password123")
	admin := s.LoginAs("admin", "password123")

	resp := s.PostJSONWithClient(alice, "/api/v1/apitokens", auth.ApiTokenCreateRequest{
		Name: "for-bob", UserID: &bobID,
	})
	defer resp.Body.Close()
	s.Require().Equal(http.StatusForbidden, resp.StatusCode)
	var count int
	s.Require().NoError(s.Pool.QueryRow(ctx, "SELECT count(*) FROM api_tokens").Scan(&count))
	s.Zero(count)

	resp = s.PostJSONWithClient(admin, "/api/v1/apitokens", auth.ApiTokenCreateRequest{
		Name: "for-alice", UserID: &aliceID,
	})
	defer resp.Body.Close()
	s.Require().Equal(http.StatusCreated, resp.StatusCode)
	var created auth.ApiTokenCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
	s.Equal(aliceID, created.User.ID)

	resp = s.apiTokenRequest(http.DefaultClient, http.MethodGet, "/api/v1/users/me", "Bearer "+created.Token, nil)
	defer resp.Body.Close()
	s.Require().Equal(http.StatusOK, resp.StatusCode)
	var me auth.UserDTO
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&me))
	s.Equal(aliceID, me.ID)
	s.False(me.IsSuperuser)
}

func (s *AuthAPISuite) TestApiTokenDetail() {
	ctx := context.Background()
	aliceID := s.CreateUser(ctx, "alice", "alice@example.com", "password123", false)
	s.CreateUser(ctx, "bob", "bob@example.com", "password123", false)
	s.CreateUser(ctx, "admin", "admin@example.com", "password123", true)
	alice := s.LoginAs("alice", "password123")
	bob := s.LoginAs("bob", "password123")
	admin := s.LoginAs("admin", "password123")
	expiresAt := time.Now().UTC().Add(time.Hour).Truncate(time.Second)
	resp := s.PostJSONWithClient(alice, "/api/v1/apitokens", auth.ApiTokenCreateRequest{
		Name: "integration", ExpiresAt: &expiresAt,
	})
	defer resp.Body.Close()
	s.Require().Equal(http.StatusCreated, resp.StatusCode)
	var created auth.ApiTokenCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
	path := fmt.Sprintf("/api/v1/apitokens/%d", created.ID)
	for _, tc := range []struct {
		client *http.Client
		path   string
		status int
	}{
		{alice, path, http.StatusOK},
		{admin, path, http.StatusOK},
		{bob, path, http.StatusForbidden},
		{http.DefaultClient, path, http.StatusUnauthorized},
		{alice, fmt.Sprintf("/api/v1/apitokens/%d", user.GenerateToken().ID), http.StatusNotFound},
		{alice, "/api/v1/apitokens/invalid", http.StatusBadRequest},
	} {
		resp = s.GetWithClient(tc.client, tc.path)
		defer resp.Body.Close()
		s.Require().Equal(tc.status, resp.StatusCode)
		if tc.status != http.StatusOK {
			continue
		}
		body, err := io.ReadAll(resp.Body)
		s.Require().NoError(err)
		s.NotContains(string(body), created.Token)
		s.NotContains(string(body), `"token"`)
		s.NotContains(string(body), `"token_hash"`)
		var got auth.ApiTokenDTO
		s.Require().NoError(json.Unmarshal(body, &got))
		s.Equal(created.ID, got.ID)
		s.Equal("integration", got.Name)
		s.Equal(aliceID, got.User.ID)
		s.Equal("alice", got.User.Name)
		s.Require().NotNil(got.ExpiresAt)
		s.True(expiresAt.Equal(*got.ExpiresAt))
		s.WithinDuration(created.CreatedAt, got.CreatedAt, time.Microsecond)
	}
	resp = s.apiTokenRequest(http.DefaultClient, http.MethodGet, path, "Bearer "+created.Token, nil)
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)
}

func (s *AuthAPISuite) TestApiTokenInvalidCredentialsAndValidation() {
	s.CreateUser(context.Background(), "alice", "alice@example.com", "password123", false)
	client := s.LoginAs("alice", "password123")
	expired := time.Now().UTC().Add(-time.Hour)
	resp := s.PostJSONWithClient(client, "/api/v1/apitokens", auth.ApiTokenCreateRequest{
		Name: "expired", ExpiresAt: &expired,
	})
	defer resp.Body.Close()
	s.Require().Equal(http.StatusCreated, resp.StatusCode)
	var created auth.ApiTokenCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
	for _, header := range []string{
		"Bearer " + created.Token, "Bearer " + user.GenerateToken().RawToken(),
		"bearer invalid", "Bearer", "Bearer invalid extra", "Basic credentials", "",
	} {
		resp = s.apiTokenRequest(client, http.MethodGet, "/api/v1/users/me", header, nil)
		defer resp.Body.Close()
		s.Equal(http.StatusUnauthorized, resp.StatusCode, header)
	}
	for _, name := range []string{"", strings.Repeat("a", 256)} {
		resp = s.PostJSONWithClient(client, "/api/v1/apitokens", auth.ApiTokenCreateRequest{Name: name})
		defer resp.Body.Close()
		s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	}
	resp = s.GetWithClient(client, "/api/v1/apitokens?sort=token_hash")
	defer resp.Body.Close()
	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
}

func (s *AuthAPISuite) TestReadOnlyApiToken() {
	ctx := context.Background()
	for _, superuser := range []bool{false, true} {
		username := fmt.Sprintf("user-%t", superuser)
		userID := s.CreateUser(ctx, username, username+"@example.com", "password123", superuser)
		client := s.LoginAs(username, "password123")
		resp := s.PostJSONWithClient(client, "/api/v1/apitokens", auth.ApiTokenCreateRequest{
			Name: "read-only", ReadOnly: true,
		})
		defer resp.Body.Close()
		s.Require().Equal(http.StatusCreated, resp.StatusCode)
		var created auth.ApiTokenCreateResponse
		s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
		s.True(created.ReadOnly)
		header := "Bearer " + created.Token
		path := fmt.Sprintf("/api/v1/apitokens/%d", created.ID)

		resp = s.apiTokenRequest(http.DefaultClient, http.MethodGet, path, header, nil)
		defer resp.Body.Close()
		s.Require().Equal(http.StatusOK, resp.StatusCode)
		var detail auth.ApiTokenDTO
		s.Require().NoError(json.NewDecoder(resp.Body).Decode(&detail))
		s.True(detail.ReadOnly)

		resp = s.apiTokenRequest(http.DefaultClient, http.MethodGet, "/api/v1/apitokens?mine=true", header, nil)
		defer resp.Body.Close()
		s.Require().Equal(http.StatusOK, resp.StatusCode)
		var listed service.ListContainer[auth.ApiTokenDTO]
		s.Require().NoError(json.NewDecoder(resp.Body).Decode(&listed))
		s.Require().Len(listed.Items, 1)
		s.True(listed.Items[0].ReadOnly)

		for _, write := range []struct {
			method string
			path   string
			body   any
		}{
			{http.MethodPost, "/api/v1/apitokens", auth.ApiTokenCreateRequest{Name: "escalation"}},
			{http.MethodPatch, fmt.Sprintf("/api/v1/users/%d", userID), map[string]string{"email": "changed@example.com"}},
			{http.MethodDelete, path, nil},
		} {
			resp = s.apiTokenRequest(client, write.method, write.path, header, write.body)
			defer resp.Body.Close()
			s.Equal(http.StatusForbidden, resp.StatusCode, write.method)
		}
		resp = s.DeleteWithClient(client, path)
		defer resp.Body.Close()
		s.Require().Equal(http.StatusNoContent, resp.StatusCode)
		resp = s.apiTokenRequest(http.DefaultClient, http.MethodGet, path, header, nil)
		defer resp.Body.Close()
		s.Equal(http.StatusUnauthorized, resp.StatusCode)
	}
}

func (s *AuthAPISuite) apiTokenRequest(
	client *http.Client, method, path, header string, body any,
) *http.Response {
	var payload []byte
	if body != nil {
		var err error
		payload, err = json.Marshal(body)
		s.Require().NoError(err)
	}
	req, err := http.NewRequest(method, s.BaseURL+path, bytes.NewReader(payload))
	s.Require().NoError(err)
	req.Header.Set("Authorization", header)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	s.Require().NoError(err)
	return resp
}
