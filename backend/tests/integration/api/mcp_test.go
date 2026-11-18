//go:build integration

package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/amyasnikov/infrabuf/internal/service/auth"
)

type bearerTransport struct {
	base  http.RoundTripper
	token string
}

func (t bearerTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	request = request.Clone(request.Context())
	request.Header.Set("Authorization", "Bearer "+t.token)
	return t.base.RoundTrip(request)
}

func (s *AuthAPISuite) mcpToken(
	username string,
	superuser bool,
	grants auth.TokenGrantsDTO,
) auth.ApiTokenCreateResponse {
	s.CreateUser(context.Background(), username, username+"@example.com", "password123", superuser)
	client := s.LoginAs(username, "password123")
	response := s.PostJSONWithClient(client, "/api/apitokens", auth.ApiTokenCreateRequest{
		Name: username + "-mcp", Grants: grants,
	})
	defer response.Body.Close()
	s.Require().Equal(http.StatusCreated, response.StatusCode)
	var token auth.ApiTokenCreateResponse
	s.Require().NoError(json.NewDecoder(response.Body).Decode(&token))
	return token
}

func (s *AuthAPISuite) mcpConnect(token string) *sdk.ClientSession {
	client := sdk.NewClient(&sdk.Implementation{Name: "integration-test", Version: "1.0.0"}, nil)
	transport := &sdk.StreamableClientTransport{
		Endpoint: s.BaseURL + "/mcp", DisableStandaloneSSE: true,
		HTTPClient: &http.Client{Transport: bearerTransport{base: http.DefaultTransport, token: token}},
	}
	session, err := client.Connect(context.Background(), transport, nil)
	s.Require().NoError(err)
	return session
}

func (s *AuthAPISuite) mcpCall(session *sdk.ClientSession, name string, arguments map[string]any) *sdk.CallToolResult {
	result, err := session.CallTool(context.Background(), &sdk.CallToolParams{Name: name, Arguments: arguments})
	s.Require().NoError(err)
	return result
}

func mcpStructured[T any](s *AuthAPISuite, result *sdk.CallToolResult) T {
	s.Require().False(result.IsError)
	data, err := json.Marshal(result.StructuredContent)
	s.Require().NoError(err)
	var value T
	s.Require().NoError(json.Unmarshal(data, &value))
	return value
}

func (s *AuthAPISuite) TestMCPDiscoveryAndExecution() {
	token := s.mcpToken("mcp-admin", true, auth.TokenGrantsDTO{Write: true, Workflows: true, Apply: true})
	session := s.mcpConnect(token.Token)
	defer session.Close()

	tools, err := session.ListTools(context.Background(), nil)
	s.Require().NoError(err)
	s.Require().Len(tools.Tools, 4)
	for _, tool := range tools.Tools {
		s.Contains([]string{"infrabuf_search", "infrabuf_describe", "infrabuf_execute", "infrabuf_docs"}, tool.Name)
	}
	resources, err := session.ListResources(context.Background(), nil)
	s.Require().NoError(err)
	s.Len(resources.Resources, 4)

	docs := s.mcpCall(session, "infrabuf_docs", map[string]any{"topic": "overview"})
	s.Contains(mcpStructured[map[string]any](s, docs)["content"], "team")
	search := s.mcpCall(session, "infrabuf_search", map[string]any{"query": "create team"})
	results := mcpStructured[struct {
		Results []struct {
			Operation string `json:"operation"`
		} `json:"results"`
	}](s, search)
	s.Require().NotEmpty(results.Results)
	s.Equal("teams.create", results.Results[0].Operation)
	description := s.mcpCall(session, "infrabuf_describe", map[string]any{"operation": "teams.create"})
	s.Contains(mcpStructured[map[string]any](s, description)["body"], "schema")

	created := s.mcpCall(session, "infrabuf_execute", map[string]any{
		"operation": "teams.create", "body": map[string]any{"short_name": "MCP", "full_name": "MCP Team"},
	})
	team := mcpStructured[auth.TeamCreateResponse](s, created)
	s.NotZero(team.ID)
	listed := s.mcpCall(session, "infrabuf_execute", map[string]any{
		"operation": "teams.list", "query": map[string]any{"short_name": "MCP", "page": 1, "size": 5},
	})
	list := mcpStructured[listResponse[auth.TeamDTO]](s, listed)
	s.Require().Len(list.Items, 1)
	s.Equal(team.ID, list.Items[0].ID)
	updated := s.mcpCall(session, "infrabuf_execute", map[string]any{
		"operation": "teams.update", "id": team.ID, "body": map[string]any{"full_name": "MCP Updated"},
	})
	s.False(updated.IsError)
	deleted := s.mcpCall(session, "infrabuf_execute", map[string]any{"operation": "teams.delete", "id": team.ID})
	s.False(deleted.IsError)

	for _, operation := range []string{"apitokens.list", "apitokens.create", "apitokens.get", "apitokens.delete"} {
		result := s.mcpCall(session, "infrabuf_execute", map[string]any{"operation": operation})
		s.True(result.IsError)
	}
}

func (s *AuthAPISuite) TestMCPAuthenticationAndTokenWithoutGrants() {
	token := s.mcpToken("mcp-no-grants", true, auth.TokenGrantsDTO{})
	for _, invalid := range []string{"", "invalid"} {
		client := sdk.NewClient(&sdk.Implementation{Name: "integration-test", Version: "1.0.0"}, nil)
		transport := &sdk.StreamableClientTransport{
			Endpoint: s.BaseURL + "/mcp", DisableStandaloneSSE: true,
			HTTPClient: &http.Client{Transport: bearerTransport{base: http.DefaultTransport, token: invalid}},
		}
		_, err := client.Connect(context.Background(), transport, nil)
		s.Error(err)
	}
	cookieClient := s.LoginAs("mcp-no-grants", "password123")
	client := sdk.NewClient(&sdk.Implementation{Name: "integration-test", Version: "1.0.0"}, nil)
	_, err := client.Connect(context.Background(), &sdk.StreamableClientTransport{
		Endpoint: s.BaseURL + "/mcp", DisableStandaloneSSE: true, HTTPClient: cookieClient,
	}, nil)
	s.Error(err)

	session := s.mcpConnect(token.Token)
	defer session.Close()
	s.False(s.mcpCall(session, "infrabuf_search", map[string]any{"query": "users"}).IsError)
	s.False(s.mcpCall(session, "infrabuf_docs", map[string]any{}).IsError)
	me := s.mcpCall(session, "infrabuf_execute", map[string]any{"operation": "users.me"})
	s.False(me.IsError)
	for _, operation := range []string{"teams.create", "scopes.calcdiff", "scopes.applyplanned", "jobs.cancel"} {
		result := s.mcpCall(session, "infrabuf_execute", map[string]any{
			"operation": operation, "id": 1, "body": map[string]any{},
		})
		s.Require().True(result.IsError)
		var apiError errorResponse
		data, err := json.Marshal(result.StructuredContent)
		s.Require().NoError(err)
		s.Require().NoError(json.Unmarshal(data, &apiError))
		s.Equal("authorization", apiError.Category)
	}
}

func (s *AuthAPISuite) TestMCPNestedDTOOptionalJobAndSecretRedaction() {
	token := s.mcpToken("mcp-workflows", true, auth.TokenGrantsDTO{Write: true, Workflows: true})
	session := s.mcpConnect(token.Token)
	defer session.Close()
	ctx := context.Background()

	client := s.LoginAs("mcp-workflows", "password123")
	response := s.PatchJSONWithClient(client, "/api/settings", map[string]any{"ldap": map[string]any{
		"enabled": false, "bind_dn": "cn=admin,dc=example,dc=com", "bind_password": "top-secret",
	}})
	response.Body.Close()
	s.Require().Equal(http.StatusOK, response.StatusCode)
	updated := s.mcpCall(session, "infrabuf_execute", map[string]any{
		"operation": "settings.update", "body": map[string]any{"ldap": map[string]any{"enabled": false}},
	})
	s.True(updated.IsError)
	settingsResult := s.mcpCall(session, "infrabuf_execute", map[string]any{"operation": "settings.get"})
	settingsBody := mcpStructured[map[string]any](s, settingsResult)
	s.NotContains(fmt.Sprint(settingsBody), "top-secret")

	infraResult := s.mcpCall(session, "infrabuf_execute", map[string]any{
		"operation": "infras.create", "body": map[string]any{
			"team": 1, "name": "mcp-infra", "executable": "terraform", "type": "terraform", "dedup_length": 3,
		},
	})
	s.True(infraResult.IsError)

	teamResult := s.mcpCall(session, "infrabuf_execute", map[string]any{
		"operation": "teams.create", "body": map[string]any{"short_name": "WF", "full_name": "Workflow Team"},
	})
	team := mcpStructured[auth.TeamCreateResponse](s, teamResult)
	infraResult = s.mcpCall(session, "infrabuf_execute", map[string]any{
		"operation": "infras.create", "body": map[string]any{
			"team":         team.ID,
			"name":         "mcp-infra",
			"executable":   "/usr/bin/terraform",
			"type":         "terraform",
			"dedup_length": 3,
		},
	})
	infra := mcpStructured[struct {
		ID int64 `json:"id"`
	}](s, infraResult)
	scopeResult := s.mcpCall(session, "infrabuf_execute", map[string]any{
		"operation": "scopes.create", "body": map[string]any{
			"infra": infra.ID, "name": "prod", "deduplicator": "prd",
		},
	})
	scope := mcpStructured[struct {
		ID int64 `json:"id"`
	}](s, scopeResult)
	jobResult := s.mcpCall(session, "infrabuf_execute", map[string]any{"operation": "scopes.calcdiff", "id": scope.ID})
	job := mcpStructured[struct {
		ID int64 `json:"id"`
	}](s, jobResult)
	s.NotZero(job.ID)
	var count int
	s.Require().NoError(s.Pool.QueryRow(ctx, "SELECT count(*) FROM jobs WHERE id = $1", job.ID).Scan(&count))
	s.Equal(1, count)
}

func (s *AuthAPISuite) TestMCPRevokedTokenAndAuthorization() {
	ctx := context.Background()
	token := s.mcpToken("mcp-revoked", true, auth.TokenGrantsDTO{Write: true, Workflows: true, Apply: true})
	client := s.LoginAs("mcp-revoked", "password123")
	response := s.DeleteWithClient(client, fmt.Sprintf("/api/apitokens/%d", token.ID))
	response.Body.Close()
	s.Require().Equal(http.StatusNoContent, response.StatusCode)
	mcpClient := sdk.NewClient(&sdk.Implementation{Name: "integration-test", Version: "1.0.0"}, nil)
	_, err := mcpClient.Connect(ctx, &sdk.StreamableClientTransport{
		Endpoint: s.BaseURL + "/mcp", DisableStandaloneSSE: true,
		HTTPClient: &http.Client{Transport: bearerTransport{base: http.DefaultTransport, token: token.Token}},
	}, nil)
	s.Error(err)

	ordinary := s.mcpToken("mcp-ordinary", false, auth.TokenGrantsDTO{Write: true, Workflows: true, Apply: true})
	session := s.mcpConnect(ordinary.Token)
	defer session.Close()
	result := s.mcpCall(session, "infrabuf_execute", map[string]any{"operation": "settings.get"})
	s.True(result.IsError)
}

type forwardedTransport struct {
	base  http.RoundTripper
	proto string
	host  string
}

func (t forwardedTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	request = request.Clone(request.Context())
	request.Header.Set("X-Forwarded-Proto", t.proto)
	request.Header.Set("X-Forwarded-Host", t.host)
	return t.base.RoundTrip(request)
}

// mcpChangelogLink returns the changelog link appended to an execute result, or "" when there is none.
func (s *AuthAPISuite) mcpChangelogLink(result *sdk.CallToolResult) string {
	s.Require().False(result.IsError)
	s.Require().NotEmpty(result.Content)
	if len(result.Content) == 1 {
		return ""
	}
	s.Require().Len(result.Content, 2)
	data, err := json.Marshal(result.StructuredContent)
	s.Require().NoError(err)
	s.JSONEq(string(data), result.Content[0].(*sdk.TextContent).Text)
	note := result.Content[1].(*sdk.TextContent).Text
	start := strings.Index(note, "http")
	s.Require().GreaterOrEqual(start, 0, note)
	return strings.Fields(note[start:])[0]
}

func (s *AuthAPISuite) mcpUserID(username string) int64 {
	var id int64
	s.Require().NoError(s.Pool.QueryRow(context.Background(),
		"SELECT id FROM users WHERE username = $1", username).Scan(&id))
	return id
}

func (s *AuthAPISuite) TestMCPChangelogLink() {
	before := time.Now().Add(-time.Second)
	token := s.mcpToken("mcp-changelog", true, auth.TokenGrantsDTO{Write: true})
	session := s.mcpConnect(token.Token)
	defer session.Close()

	teamResult := s.mcpCall(session, "infrabuf_execute", map[string]any{
		"operation": "teams.create", "body": map[string]any{"short_name": "CL", "full_name": "Changelog Team"},
	})
	s.Empty(s.mcpChangelogLink(teamResult), "team changes are not audited")
	team := mcpStructured[auth.TeamCreateResponse](s, teamResult)
	infraResult := s.mcpCall(session, "infrabuf_execute", map[string]any{
		"operation": "infras.create", "body": map[string]any{
			"team": team.ID, "name": "changelog-infra", "executable": "/usr/bin/terraform",
			"type": "terraform", "dedup_length": 3,
		},
	})
	s.Contains(infraResult.Content[1].(*sdk.TextContent).Text, `token owner "mcp-changelog"`)
	link, err := url.Parse(s.mcpChangelogLink(infraResult))
	s.Require().NoError(err)
	owner := s.mcpUserID("mcp-changelog")
	s.Equal(fmt.Sprintf("%s/admin/users/%d/changelog", s.BaseURL, owner), link.Scheme+"://"+link.Host+link.Path)
	since, err := time.Parse(time.RFC3339, link.Query().Get("created_after"))
	s.Require().NoError(err)
	s.False(since.Before(before.Truncate(time.Second)))
	s.False(since.After(time.Now()))
	infra := mcpStructured[struct {
		ID int64 `json:"id"`
	}](s, infraResult)

	got := s.mcpCall(session, "infrabuf_execute", map[string]any{"operation": "infras.get", "id": infra.ID})
	s.Empty(s.mcpChangelogLink(got))
	failed := s.mcpCall(
		session,
		"infrabuf_execute",
		map[string]any{"operation": "infras.delete", "id": infra.ID + 1000},
	)
	s.True(failed.IsError)
	s.Len(failed.Content, 1)

	client := sdk.NewClient(&sdk.Implementation{Name: "integration-test", Version: "1.0.0"}, nil)
	proxied, err := client.Connect(context.Background(), &sdk.StreamableClientTransport{
		Endpoint: s.BaseURL + "/mcp", DisableStandaloneSSE: true,
		HTTPClient: &http.Client{Transport: forwardedTransport{
			base:  bearerTransport{base: http.DefaultTransport, token: token.Token},
			proto: "https", host: "infrabuf.example.com",
		}},
	}, nil)
	s.Require().NoError(err)
	defer proxied.Close()
	deleted := s.mcpCall(proxied, "infrabuf_execute", map[string]any{"operation": "infras.delete", "id": infra.ID})
	s.True(strings.HasPrefix(s.mcpChangelogLink(deleted),
		fmt.Sprintf("https://infrabuf.example.com/admin/users/%d/changelog?created_after=", owner)))
}
