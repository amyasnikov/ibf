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

	"github.com/amyasnikov/ibf/internal/domain/user"
	"github.com/amyasnikov/ibf/internal/service"
	"github.com/amyasnikov/ibf/internal/service/auth"
)

func (s *AuthAPISuite) TestApiTokenLifecycle() {
	ctx := context.Background()
	aliceID := s.CreateUser(ctx, "alice", "alice@example.com", "password123", false)
	bobID := s.CreateUser(ctx, "bob", "bob@example.com", "password123", false)
	adminID := s.CreateUser(ctx, "admin", "admin@example.com", "password123", true)
	alice := s.LoginAs("alice", "password123")
	bob := s.LoginAs("bob", "password123")
	admin := s.LoginAs("admin", "password123")

	resp := s.PostJSONWithClient(alice, "/api/apitokens", auth.ApiTokenCreateRequest{
		Name: "alice-token", Grants: auth.TokenGrantsDTO{Write: true},
	})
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
	s.True(created.Grants.Write)
	s.False(created.Grants.Workflows)
	s.False(created.Grants.Apply)
	header := "Bearer " + created.Token

	resp = s.apiTokenRequest(http.DefaultClient, http.MethodGet, "/api/users/me", header, nil)
	defer resp.Body.Close()
	s.Require().Equal(http.StatusOK, resp.StatusCode)
	var me auth.UserDTO
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&me))
	s.Equal(aliceID, me.ID)
	resp = s.apiTokenRequest(http.DefaultClient, http.MethodGet, "/api/users/me", "bearer "+created.Token, nil)
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)
	wrongSecret := user.GenerateToken()
	wrongSecret.ID = created.ID
	resp = s.apiTokenRequest(alice, http.MethodGet, "/api/users/me", "Bearer "+wrongSecret.RawToken(), nil)
	defer resp.Body.Close()
	s.Equal(http.StatusUnauthorized, resp.StatusCode)
	resp = s.apiTokenRequest(http.DefaultClient, http.MethodPost, "/api/apitokens", header,
		auth.ApiTokenCreateRequest{Name: "replacement"})
	defer resp.Body.Close()
	s.Require().Equal(http.StatusForbidden, resp.StatusCode)
	resp = s.PostJSONWithClient(alice, "/api/apitokens", auth.ApiTokenCreateRequest{
		Name: "replacement", Grants: auth.TokenGrantsDTO{Write: true},
	})
	defer resp.Body.Close()
	s.Require().Equal(http.StatusCreated, resp.StatusCode)
	var replacement auth.ApiTokenCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&replacement))
	s.Equal(aliceID, replacement.User.ID)
	replacementHeader := "Bearer " + replacement.Token
	resp = s.apiTokenRequest(http.DefaultClient, http.MethodGet, "/api/users/me", replacementHeader, nil)
	defer resp.Body.Close()
	s.Require().Equal(http.StatusOK, resp.StatusCode)
	resp = s.apiTokenRequest(http.DefaultClient, http.MethodDelete,
		fmt.Sprintf("/api/apitokens/%d", replacement.ID), replacementHeader, nil)
	defer resp.Body.Close()
	s.Require().Equal(http.StatusNoContent, resp.StatusCode)

	resp = s.PostJSONWithClient(bob, "/api/apitokens", auth.ApiTokenCreateRequest{
		Name: "bob-token", Grants: auth.TokenGrantsDTO{Workflows: true},
	})
	defer resp.Body.Close()
	s.Require().Equal(http.StatusCreated, resp.StatusCode)
	var bobsToken auth.ApiTokenCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&bobsToken))
	resp = s.PostJSONWithClient(admin, "/api/apitokens", auth.ApiTokenCreateRequest{
		Name: "z-admin-token", Grants: auth.TokenGrantsDTO{Write: true},
	})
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
		{alice, "/api/apitokens", 1, 1, true, aliceID},
		{alice, "/api/apitokens?q=bob", 0, 0, true, 0},
		{admin, "/api/apitokens?allow_write=false", 1, 1, true, bobID},
		{admin, "/api/apitokens?allow_write=true", 2, 2, true, 0},
		{admin, "/api/apitokens?allow_write=true&size=1&sort=name", 2, 1, false, aliceID},
		{admin, "/api/apitokens?allow_write=false&mine=true", 0, 0, true, 0},
		{admin, fmt.Sprintf("/api/apitokens?allow_write=false&user=%d", bobID), 1, 1, true, bobID},
		{alice, "/api/apitokens?allow_write=false", 0, 0, true, 0},
		{alice, "/api/apitokens?allow_write=true", 1, 1, true, aliceID},
		{bob, "/api/apitokens?allow_write=false&name=bob-token", 1, 1, true, bobID},
		{admin, "/api/apitokens?allow_workflows=true", 1, 1, true, bobID},
		{admin, "/api/apitokens?allow_workflows=false&allow_apply=false", 2, 2, true, 0},
		{admin, "/api/apitokens?allow_apply=true", 0, 0, true, 0},
		{admin, "/api/apitokens?size=1&sort=name", 3, 1, false, aliceID},
		{admin, "/api/apitokens?size=1&page=2&sort=name", 3, 1, false, bobID},
		{admin, "/api/apitokens?name=bob-token", 1, 1, true, bobID},
		{admin, fmt.Sprintf("/api/apitokens?user=%d", bobID), 1, 1, true, bobID},
		{alice, fmt.Sprintf("/api/apitokens?user=%d", aliceID), 1, 1, true, aliceID},
		{alice, fmt.Sprintf("/api/apitokens?user=%d", bobID), 0, 0, true, 0},
		{admin, "/api/apitokens?mine=true", 1, 1, true, adminID},
		{admin, "/api/apitokens?mine=false", 3, 3, true, 0},
		{admin, "/api/apitokens", 3, 3, true, 0},
		{admin, fmt.Sprintf("/api/apitokens?mine=true&user=%d", aliceID), 0, 0, true, 0},
		{alice, "/api/apitokens?mine=true", 1, 1, true, aliceID},
		{alice, "/api/apitokens?mine=false", 1, 1, true, aliceID},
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
			for param, value := range map[string]bool{
				"allow_write":     token.Grants.Write,
				"allow_workflows": token.Grants.Workflows,
				"allow_apply":     token.Grants.Apply,
			} {
				if strings.Contains(tc.path, param+"=") {
					s.Equal(strings.Contains(tc.path, param+"=true"), value, param)
				}
			}
			if tc.userID != 0 {
				s.Equal(tc.userID, token.User.ID)
			}
		}
	}
	resp = s.DeleteWithClient(alice, fmt.Sprintf("/api/apitokens/%d", bobsToken.ID))
	defer resp.Body.Close()
	s.Equal(http.StatusForbidden, resp.StatusCode)
	resp = s.DeleteWithClient(admin, fmt.Sprintf("/api/apitokens/%d", created.ID))
	defer resp.Body.Close()
	s.Equal(http.StatusNoContent, resp.StatusCode)
	resp = s.apiTokenRequest(http.DefaultClient, http.MethodGet, "/api/users/me", header, nil)
	defer resp.Body.Close()
	s.Equal(http.StatusUnauthorized, resp.StatusCode)
	resp = s.DeleteWithClient(bob, fmt.Sprintf("/api/apitokens/%d", bobsToken.ID))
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

	resp := s.PostJSONWithClient(alice, "/api/apitokens", auth.ApiTokenCreateRequest{
		Name: "for-bob", UserID: &bobID,
	})
	defer resp.Body.Close()
	s.Require().Equal(http.StatusForbidden, resp.StatusCode)
	var count int
	s.Require().NoError(s.Pool.QueryRow(ctx, "SELECT count(*) FROM api_tokens").Scan(&count))
	s.Zero(count)

	resp = s.PostJSONWithClient(admin, "/api/apitokens", auth.ApiTokenCreateRequest{
		Name: "for-alice", UserID: &aliceID,
	})
	defer resp.Body.Close()
	s.Require().Equal(http.StatusCreated, resp.StatusCode)
	var created auth.ApiTokenCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
	s.Equal(aliceID, created.User.ID)

	resp = s.apiTokenRequest(http.DefaultClient, http.MethodGet, "/api/users/me", "Bearer "+created.Token, nil)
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
	resp := s.PostJSONWithClient(alice, "/api/apitokens", auth.ApiTokenCreateRequest{
		Name: "integration", ExpiresAt: &expiresAt,
	})
	defer resp.Body.Close()
	s.Require().Equal(http.StatusCreated, resp.StatusCode)
	var created auth.ApiTokenCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
	path := fmt.Sprintf("/api/apitokens/%d", created.ID)
	for _, tc := range []struct {
		client *http.Client
		path   string
		status int
	}{
		{alice, path, http.StatusOK},
		{admin, path, http.StatusOK},
		{bob, path, http.StatusForbidden},
		{http.DefaultClient, path, http.StatusUnauthorized},
		{alice, fmt.Sprintf("/api/apitokens/%d", user.GenerateToken().ID), http.StatusNotFound},
		{alice, "/api/apitokens/invalid", http.StatusBadRequest},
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
	resp := s.PostJSONWithClient(client, "/api/apitokens", auth.ApiTokenCreateRequest{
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
		resp = s.apiTokenRequest(client, http.MethodGet, "/api/users/me", header, nil)
		defer resp.Body.Close()
		s.Equal(http.StatusUnauthorized, resp.StatusCode, header)
	}
	for _, name := range []string{"", strings.Repeat("a", 256)} {
		resp = s.PostJSONWithClient(client, "/api/apitokens", auth.ApiTokenCreateRequest{Name: name})
		defer resp.Body.Close()
		s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	}
	resp = s.GetWithClient(client, "/api/apitokens?sort=token_hash")
	defer resp.Body.Close()
	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
}

func (s *AuthAPISuite) TestApiTokenGrants() {
	ctx := context.Background()
	const missing = 999999
	for _, superuser := range []bool{false, true} {
		username := fmt.Sprintf("user-%t", superuser)
		userID := s.CreateUser(ctx, username, username+"@example.com", "password123", superuser)
		client := s.LoginAs(username, "password123")
		tokens := []struct {
			grant user.Grant
			token string
		}{
			{"", s.createApiToken(client, auth.ApiTokenCreateRequest{Name: "none"})},
			{user.GrantWrite, s.createApiToken(client,
				auth.ApiTokenCreateRequest{Name: "w", Grants: auth.TokenGrantsDTO{Write: true}})},
			{
				user.GrantWorkflows,
				s.createApiToken(client,
					auth.ApiTokenCreateRequest{Name: "wf", Grants: auth.TokenGrantsDTO{Workflows: true}}),
			},
			{user.GrantApply, s.createApiToken(client,
				auth.ApiTokenCreateRequest{Name: "a", Grants: auth.TokenGrantsDTO{Apply: true}})},
		}
		for _, tc := range []struct {
			method string
			path   string
			body   any
			grant  user.Grant // empty for requests every token may send
			status int        // status once the grant check passes
		}{
			{http.MethodGet, "/api/users/me", nil, "", http.StatusOK},
			{http.MethodGet, "/api/jobs", nil, "", http.StatusOK},
			{http.MethodPatch, fmt.Sprintf("/api/users/%d", userID),
				map[string]string{"email": "changed-" + username + "@example.com"}, user.GrantWrite, http.StatusOK},
			{http.MethodDelete, fmt.Sprintf("/api/jobs/%d", missing), nil, user.GrantWrite, http.StatusNotFound},
			{http.MethodPost, fmt.Sprintf("/api/jobs/%d/cancel", missing), nil, user.GrantWorkflows, http.StatusNotFound},
			{http.MethodPost, fmt.Sprintf("/api/datasources/%d/sync", missing), nil, user.GrantWorkflows,
				http.StatusNotFound},
			{http.MethodPost, fmt.Sprintf("/api/providertypes/%d/schemasync", missing), nil, user.GrantWorkflows,
				http.StatusNotFound},
			{http.MethodPatch, fmt.Sprintf("/api/infras/%d/providersync", missing), map[string]any{}, user.GrantWrite,
				http.StatusNotFound},
			{http.MethodPost, fmt.Sprintf("/api/infras/%d/providersync", missing), nil, user.GrantWorkflows,
				http.StatusNotFound},
			{http.MethodPost, fmt.Sprintf("/api/scopes/%d/calcdiff", missing), nil, user.GrantWorkflows,
				http.StatusNotFound},
			{http.MethodPost, fmt.Sprintf("/api/scopes/%d/calcimport", missing),
				map[string][]int64{"block_ids": {1}}, user.GrantWorkflows, http.StatusNotFound},
			{http.MethodPost, fmt.Sprintf("/api/scopes/%d/doimport", missing),
				map[string]any{"import_resources": []map[string]string{{"name": "a.b", "id": "c"}}},
				user.GrantWorkflows, http.StatusNotFound},
			{http.MethodPost, fmt.Sprintf("/api/scopes/%d/applyplanned", missing),
				map[string]int64{"plan_job_id": 1}, user.GrantApply, http.StatusNotFound},
		} {
			for _, token := range tokens {
				want := http.StatusForbidden
				if tc.grant == "" || tc.grant == token.grant {
					want = tc.status
				}
				resp := s.apiTokenRequest(http.DefaultClient, tc.method, tc.path, "Bearer "+token.token, tc.body)
				resp.Body.Close()
				s.Equal(want, resp.StatusCode, "%s %s with %q token, superuser=%t",
					tc.method, tc.path, token.grant, superuser)
			}
		}
	}
}

func (s *AuthAPISuite) TestApiTokenCredentialRestrictions() {
	ctx := context.Background()
	adminID := s.CreateUser(ctx, "admin", "admin@example.com", "password123", true)
	admin := s.LoginAs("admin", "password123")
	full := "Bearer " + s.createApiToken(admin, auth.ApiTokenCreateRequest{
		Name: "full", Grants: auth.TokenGrantsDTO{Write: true, Workflows: true, Apply: true},
	})
	writeOnly := "Bearer " + s.createApiToken(admin,
		auth.ApiTokenCreateRequest{Name: "write", Grants: auth.TokenGrantsDTO{Write: true}})
	newUser := func(name string) auth.UserCreateRequest {
		return auth.UserCreateRequest{Username: name, Email: name + "@example.com", Password: "password123"}
	}
	for _, tc := range []struct {
		header string
		method string
		path   string
		body   any
		status int
	}{
		{full, http.MethodPost, "/api/apitokens",
			auth.ApiTokenCreateRequest{Name: "minted", Grants: auth.TokenGrantsDTO{Apply: true}},
			http.StatusForbidden},
		{full, http.MethodPatch, fmt.Sprintf("/api/users/%d", adminID), map[string]string{"password": "changed123"},
			http.StatusForbidden},
		{writeOnly, http.MethodPost, "/api/users", newUser("limited"), http.StatusForbidden},
		{full, http.MethodPost, "/api/users", newUser("provisioned"), http.StatusCreated},
	} {
		resp := s.apiTokenRequest(http.DefaultClient, tc.method, tc.path, tc.header, tc.body)
		resp.Body.Close()
		s.Equal(tc.status, resp.StatusCode, "%s %s", tc.method, tc.path)
	}
	s.LoginAs("admin", "password123")
	var tokens, limitedUsers int
	s.Require().NoError(s.Pool.QueryRow(ctx, "SELECT count(*) FROM api_tokens").Scan(&tokens))
	s.Equal(2, tokens)
	s.Require().NoError(s.Pool.QueryRow(ctx, "SELECT count(*) FROM users WHERE username = 'limited'").
		Scan(&limitedUsers))
	s.Zero(limitedUsers)
}

func (s *AuthAPISuite) createApiToken(client *http.Client, request auth.ApiTokenCreateRequest) string {
	resp := s.PostJSONWithClient(client, "/api/apitokens", request)
	defer resp.Body.Close()
	s.Require().Equal(http.StatusCreated, resp.StatusCode)
	var created auth.ApiTokenCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
	return created.Token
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
