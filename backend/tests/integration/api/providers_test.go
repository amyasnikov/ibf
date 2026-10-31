//go:build integration

package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	domaininfra "github.com/amyasnikov/infrabuf/internal/domain/infra"
	"github.com/amyasnikov/infrabuf/internal/domain/provider"
	"github.com/amyasnikov/infrabuf/internal/infra/db"
	"github.com/amyasnikov/infrabuf/tests/integration/helpers"
)

type ProviderAPISuite struct {
	helpers.APISuite
	http           httpHelpers
	teamID         int64
	infraID        int64
	providerTypeID int64
}

func (s *ProviderAPISuite) SetupTest() {
	s.TruncateTables("providers", "jobs", "provider_types", "infras", "teams")
	s.teamID = s.createTeam()
	s.infraID = s.createInfra("core")
	s.providerTypeID = s.createProviderType(provider.ProviderType{
		Name:            "aws",
		Link:            "hashicorp/aws",
		Version:         "1.2.3",
		SecretOverrides: []string{"/token"},
		Schema: provider.ProviderSchema{Provider: json.RawMessage(`{
			"type":"object",
			"properties":{
				"region":{"type":"string"},
				"token":{"type":"string"}
			}
		}`)},
	})
	s.http = newHTTPHelpers(&s.Suite, s.BaseURL)
}

func (s *ProviderAPISuite) TestCreateProviderValidationFailed() {
	body := providerCreateRequest{
		Name:           "Invalid Name",
		ProviderTypeID: s.providerTypeID,
		Values:         json.RawMessage(`{}`),
	}
	resp := s.http.postJSON(fmt.Sprintf("/api/infras/%d/providers", s.infraID), body)
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertProviderError(resp, "validation")
}

func (s *ProviderAPISuite) TestCreateProviderHappyPath() {
	body := providerCreateRequest{
		Name:           "my-provider",
		ProviderTypeID: s.providerTypeID,
		Values:         json.RawMessage(`{"region":"us-east-1"}`),
	}
	resp := s.http.postJSON(fmt.Sprintf("/api/infras/%d/providers", s.infraID), body)
	defer resp.Body.Close()

	s.Equal(http.StatusCreated, resp.StatusCode)

	var created providerCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
	s.NotZero(created.ID)
	s.Equal(s.infraID, created.Infra.ID)
	s.Equal("my-provider", created.Name)

	got := s.fetchProvider(created.ID)
	s.Equal("my-provider", got.Name)
	s.JSONEq(`{"region":"us-east-1"}`, string(got.Values))
	s.Empty(got.DefinedSecrets)
	s.NotNil(got.DefinedSecrets)
	s.Equal(s.providerTypeID, got.ProviderType.ID)
	s.Equal("aws", got.ProviderType.Name)
}

func (s *ProviderAPISuite) TestGetProviderByID() {
	ctx := context.Background()
	id := s.createProviderViaRepo(
		ctx,
		"my-provider",
		json.RawMessage(`{"region":"us-east-1","token":"secret"}`),
	)

	got := s.fetchProvider(id)
	s.Equal("my-provider", got.Name)
	s.JSONEq(`{"region":"us-east-1"}`, string(got.Values))
	s.Equal(s.providerTypeID, got.ProviderType.ID)
	s.Equal("aws", got.ProviderType.Name)
	s.Equal(s.infraID, got.Infra.ID)
	s.Equal([]string{"/token"}, got.DefinedSecrets)
}

func (s *ProviderAPISuite) TestUpdateProviderValuesPreservesSecret() {
	ctx := context.Background()
	id := s.createProviderViaRepo(
		ctx,
		"my-provider",
		json.RawMessage(`{"region":"old","token":"secret"}`),
	)
	values := json.RawMessage(`{"region":"new"}`)

	resp := s.http.patchJSON(
		fmt.Sprintf("/api/providers/%d", id),
		providerUpdateRequest{Values: &values},
	)
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	got := s.fetchProvider(id)
	s.JSONEq(`{"region":"new"}`, string(got.Values))
	stored := s.fetchStoredProvider(ctx, id)
	s.JSONEq(`{"region":"new","token":"secret"}`, string(stored.Values))
}

func (s *ProviderAPISuite) TestUpdateProviderValidationFailed() {
	ctx := context.Background()
	id := s.createProviderViaRepo(ctx, "my-provider", json.RawMessage(`{}`))

	resp := s.http.patchJSON(fmt.Sprintf("/api/providers/%d", id), providerUpdateRequest{})
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertProviderError(resp, "validation")
}

func (s *ProviderAPISuite) TestUpdateProviderHappyPath() {
	ctx := context.Background()
	id := s.createProviderViaRepo(ctx, "my-provider", json.RawMessage(`{}`))

	values := json.RawMessage(`{"region":"eu-west-1"}`)
	resp := s.http.patchJSON(
		fmt.Sprintf("/api/providers/%d", id),
		providerUpdateRequest{Values: &values},
	)
	defer resp.Body.Close()

	s.Equal(http.StatusOK, resp.StatusCode)

	got := s.fetchProvider(id)
	s.Equal("my-provider", got.Name)
	s.JSONEq(`{"region":"eu-west-1"}`, string(got.Values))
}

func (s *ProviderAPISuite) TestUpdateProviderRejectsRename() {
	ctx := context.Background()
	id := s.createProviderViaRepo(ctx, "my-provider", json.RawMessage(`{}`))

	newName := "renamed"
	resp := s.http.patchJSON(
		fmt.Sprintf("/api/providers/%d", id),
		providerUpdateRequest{Name: &newName},
	)
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertProviderError(resp, "validation")
	s.Equal("my-provider", s.fetchProvider(id).Name)
}

func (s *ProviderAPISuite) TestDeleteProviderHappyPath() {
	ctx := context.Background()
	id := s.createProviderViaRepo(ctx, "my-provider", json.RawMessage(`{}`))

	resp := s.http.delete(fmt.Sprintf("/api/providers/%d", id))
	defer resp.Body.Close()
	s.Equal(http.StatusNoContent, resp.StatusCode)

	check := s.http.get(fmt.Sprintf("/api/providers/%d", id))
	defer check.Body.Close()
	s.Equal(http.StatusNotFound, check.StatusCode)
}

func (s *ProviderAPISuite) TestListProvidersPagination() {
	ctx := context.Background()
	_ = s.createProviderViaRepo(ctx, "alpha", json.RawMessage(`{}`))
	_ = s.createProviderViaRepo(ctx, "beta", json.RawMessage(`{}`))
	_ = s.createProviderViaRepo(ctx, "gamma", json.RawMessage(`{}`))

	firstPage := s.fetchProvidersPage(1, 2)
	secondPage := s.fetchProvidersPage(2, 2)

	s.False(firstPage.LastPage)
	s.Equal(3, firstPage.Total)
	s.Len(firstPage.Items, 2)

	s.True(secondPage.LastPage)
	s.Equal(3, secondPage.Total)
	s.Len(secondPage.Items, 1)
}

func (s *ProviderAPISuite) TestListProvidersSearchByName() {
	ctx := context.Background()
	_ = s.createProviderViaRepo(ctx, "alpha-prod", json.RawMessage(`{}`))
	_ = s.createProviderViaRepo(ctx, "beta-prod", json.RawMessage(`{}`))

	got := s.fetchProvidersQuery(url.Values{"q": {"alpha"}, "page": {"1"}, "size": {"10"}})
	s.Equal(1, got.Total)
	s.Require().Len(got.Items, 1)
	s.Equal("alpha-prod", got.Items[0].Name)
}

// --- request/response types ---

type providerCreateRequest struct {
	Name           string          `json:"name"`
	ProviderTypeID int64           `json:"provider_type"`
	Values         json.RawMessage `json:"values"`
}

type providerUpdateRequest struct {
	Name   *string          `json:"name,omitempty"`
	Values *json.RawMessage `json:"values,omitempty"`
}

type providerCreateResponse struct {
	ID    int64    `json:"id"`
	Infra jsonLink `json:"infra"`
	Name  string   `json:"name"`
}

type providerResponse struct {
	ID             int64           `json:"id"`
	Infra          jsonLink        `json:"infra"`
	ProviderType   jsonLink        `json:"provider_type"`
	Name           string          `json:"name"`
	Values         json.RawMessage `json:"values"`
	DefinedSecrets []string        `json:"defined_secrets"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

// --- helpers ---

func (s *ProviderAPISuite) fetchProvider(id int64) providerResponse {
	resp := s.http.get(fmt.Sprintf("/api/providers/%d", id))
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var got providerResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *ProviderAPISuite) fetchProvidersPage(page, size int) listResponse[providerResponse] {
	resp := s.http.get(fmt.Sprintf("/api/infras/%d/providers?page=%d&size=%d", s.infraID, page, size))
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var got listResponse[providerResponse]
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *ProviderAPISuite) fetchProvidersQuery(q url.Values) listResponse[providerResponse] {
	path := fmt.Sprintf("/api/infras/%d/providers?%s", s.infraID, q.Encode())
	resp := s.http.get(path)
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var got listResponse[providerResponse]
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *ProviderAPISuite) assertProviderError(resp *http.Response, expected string) {
	var errResp errorResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&errResp))
	s.Equal(expected, errResp.Category)
}

func (s *ProviderAPISuite) createProviderViaRepo(ctx context.Context, name string, values json.RawMessage) int64 {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	p := provider.Provider{
		Name:   name,
		Values: values,
		Type:   provider.ProviderType{ID: s.providerTypeID},
	}
	created, err := uow.ProviderRepo().Create(ctx, s.infraID, p)
	s.Require().NoError(err)
	return created.Obj.ID
}

func (s *ProviderAPISuite) fetchStoredProvider(ctx context.Context, id int64) provider.Provider {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	stored, err := uow.ProviderRepo().GetByID(ctx, id)
	s.Require().NoError(err)
	return stored.Obj
}

func (s *ProviderAPISuite) createTeam() int64 {
	row := s.Pool.QueryRow(
		s.Ctx,
		"INSERT INTO teams (short_name, full_name) VALUES ($1, $2) RETURNING id",
		"TST",
		"Test Team",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *ProviderAPISuite) createInfra(name string) int64 {
	row := s.Pool.QueryRow(
		s.Ctx,
		`INSERT INTO infras (team_id, name, description, type)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id`,
		s.teamID,
		name,
		name+" infra",
		domaininfra.InfraTypeTerraform,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *ProviderAPISuite) createProviderType(pt provider.ProviderType) int64 {
	conn, err := s.Pool.Acquire(s.Ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	created, err := uow.ProviderTypeRepo().Create(s.Ctx, s.infraID, pt)
	s.Require().NoError(err)
	return created.Obj.ID
}

func TestProviderAPISuite(t *testing.T) {
	suite.Run(t, new(ProviderAPISuite))
}
