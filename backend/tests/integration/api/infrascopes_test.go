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
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/infra/db"
	"github.com/amyasnikov/infrabuf/tests/integration/helpers"
)

type InfraScopeAPISuite struct {
	helpers.APISuite
	http           httpHelpers
	ownerTeamID    int64
	consumerTeamID int64
	infraID        int64
	otherInfraID   int64
}

func (s *InfraScopeAPISuite) SetupTest() {
	s.TruncateTables("infra_scopes", "providers", "jobs", "provider_types", "infras", "teams")
	s.ownerTeamID = s.createTeam("OWN", "Owner Team")
	s.consumerTeamID = s.createTeam("APP", "App Team")
	s.infraID = s.createInfra(s.ownerTeamID, "core", 3)
	s.otherInfraID = s.createInfra(s.ownerTeamID, "edge", 3)
	s.http = newHTTPHelpers(&s.Suite, s.BaseURL)
}

func (s *InfraScopeAPISuite) TestCreateScopeHappyPath() {
	body := scopeCreateRequest{
		InfraID:      s.infraID,
		Name:         "prod",
		Deduplicator: "prd",
		GrantedToID:  &s.consumerTeamID,
	}
	resp := s.http.postJSON("/api/v1/scopes", body)
	defer resp.Body.Close()

	s.Equal(http.StatusCreated, resp.StatusCode)

	var created scopeCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
	s.NotZero(created.ID)
	s.Equal(s.infraID, created.Infra.ID)
	s.Equal("prod", created.Name)

	got := s.fetchScope(created.ID)
	s.Equal("prod", got.Name)
	s.Equal("prd", got.Deduplicator)
	s.Equal(s.infraID, got.Infra.ID)
	s.Equal("core", got.Infra.Name)
	s.Equal(s.consumerTeamID, got.GrantedTo.ID)
	s.Equal("APP", got.GrantedTo.Name)
}

func (s *InfraScopeAPISuite) TestCreateScopeWithoutGrant() {
	body := map[string]any{
		"infra":        s.infraID,
		"name":         "prod",
		"deduplicator": "prd",
	}
	resp := s.http.postJSON("/api/v1/scopes", body)
	defer resp.Body.Close()
	s.Equal(http.StatusCreated, resp.StatusCode)

	var created scopeCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))

	got := s.fetchScope(created.ID)
	s.Zero(got.GrantedTo.ID)
	s.Empty(got.GrantedTo.Name)
}

func (s *InfraScopeAPISuite) TestCreateScopeWithDefaultProvider() {
	providerID := s.createProvider(s.infraID, "aws-main")
	body := scopeCreateRequest{
		InfraID:           s.infraID,
		Name:              "prod",
		Deduplicator:      "prd",
		DefaultProviderID: &providerID,
	}
	resp := s.http.postJSON("/api/v1/scopes", body)
	defer resp.Body.Close()
	s.Equal(http.StatusCreated, resp.StatusCode)

	var created scopeCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))

	got := s.fetchScope(created.ID)
	s.Equal(providerID, got.DefaultProvider.ID)
	s.Equal("aws-main", got.DefaultProvider.Name)
}

func (s *InfraScopeAPISuite) TestCreateScopeValidationFailed() {
	body := scopeCreateRequest{
		InfraID:      s.infraID,
		Name:         "prod",
		Deduplicator: "toolong",
	}
	resp := s.http.postJSON("/api/v1/scopes", body)
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertScopeError(resp, "validation")
}

func (s *InfraScopeAPISuite) TestCreateScopeRejectsInvalidGrant() {
	body := map[string]any{
		"infra":        s.infraID,
		"name":         "prod",
		"deduplicator": "prd",
		"granted_to":   0,
	}
	resp := s.http.postJSON("/api/v1/scopes", body)
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
}

func (s *InfraScopeAPISuite) TestPatchScopeClearsGrant() {
	ctx := context.Background()
	id := s.createScopeViaRepo(ctx, s.infraID, "prod", "prd", &s.consumerTeamID)

	resp := s.http.patchJSON(fmt.Sprintf("/api/v1/scopes/%d", id), map[string]any{
		"granted_to": nil,
	})
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	got := s.fetchScope(id)
	s.Zero(got.GrantedTo.ID)
	s.Empty(got.GrantedTo.Name)
}

func (s *InfraScopeAPISuite) TestPatchScopeDefaultProvider() {
	ctx := context.Background()
	id := s.createScopeViaRepo(ctx, s.infraID, "prod", "prd", nil)
	providerID := s.createProvider(s.infraID, "aws-main")

	resp := s.http.patchJSON(fmt.Sprintf("/api/v1/scopes/%d", id), map[string]any{
		"default_provider": providerID,
	})
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	got := s.fetchScope(id)
	s.Equal(providerID, got.DefaultProvider.ID)
	s.Equal("aws-main", got.DefaultProvider.Name)
}

func (s *InfraScopeAPISuite) TestPatchScopeRejectsInvalidGrant() {
	ctx := context.Background()
	id := s.createScopeViaRepo(ctx, s.infraID, "prod", "prd", nil)

	resp := s.http.patchJSON(fmt.Sprintf("/api/v1/scopes/%d", id), map[string]any{
		"granted_to": 0,
	})
	defer resp.Body.Close()
	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
}

func (s *InfraScopeAPISuite) TestPatchScopeHappyPath() {
	ctx := context.Background()
	id := s.createScopeViaRepo(ctx, s.infraID, "prod", "prd", nil)

	name := "dev"
	deduplicator := "dev"
	resp := s.http.patchJSON(fmt.Sprintf("/api/v1/scopes/%d", id), scopeUpdateRequest{
		Name:         &name,
		Deduplicator: &deduplicator,
		GrantedToID:  &s.consumerTeamID,
	})
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	got := s.fetchScope(id)
	s.Equal("dev", got.Name)
	s.Equal("dev", got.Deduplicator)
	s.Equal(s.consumerTeamID, got.GrantedTo.ID)
}

func (s *InfraScopeAPISuite) TestListScopesFilterByInfraID() {
	ctx := context.Background()
	_ = s.createScopeViaRepo(ctx, s.infraID, "prod", "prd", &s.consumerTeamID)
	_ = s.createScopeViaRepo(ctx, s.infraID, "dev", "dev", nil)
	_ = s.createScopeViaRepo(ctx, s.otherInfraID, "other", "oth", nil)

	got := s.fetchScopesQuery(url.Values{
		"infra": {fmt.Sprintf("%d", s.infraID)},
		"page":  {"1"},
		"size":  {"10"},
	})
	s.Equal(2, got.Total)
	s.Len(got.Items, 2)
	for _, item := range got.Items {
		s.Equal(s.infraID, item.Infra.ID)
	}
}

func (s *InfraScopeAPISuite) TestListScopesMine() {
	ctx := context.Background()
	unrelatedTeamID := s.createTeam("OUT", "Unrelated Team")
	unrelatedInfraID := s.createInfra(unrelatedTeamID, "unrelated", 3)
	s.addUserToTeam(1, s.ownerTeamID)
	s.addUserToTeam(1, s.consumerTeamID)

	ownedID := s.createScopeViaRepo(ctx, s.infraID, "owned", "own", nil)
	grantedID := s.createScopeViaRepo(ctx, unrelatedInfraID, "granted", "grt", &s.consumerTeamID)
	bothID := s.createScopeViaRepo(ctx, s.otherInfraID, "both", "bth", &s.consumerTeamID)
	s.createScopeViaRepo(ctx, unrelatedInfraID, "unrelated", "out", nil)

	got := s.fetchScopesQuery(url.Values{"mine": {"true"}, "page": {"1"}, "size": {"10"}})
	s.Equal(3, got.Total)
	s.Require().Len(got.Items, 3)
	s.ElementsMatch([]int64{ownedID, grantedID, bothID}, scopeIDs(got.Items))

	filtered := s.fetchScopesQuery(url.Values{
		"mine":  {"true"},
		"infra": {fmt.Sprintf("%d", s.infraID)},
	})
	s.Equal(1, filtered.Total)
	s.Require().Len(filtered.Items, 1)
	s.Equal(ownedID, filtered.Items[0].ID)

	unfiltered := s.fetchScopesQuery(url.Values{"mine": {"false"}})
	s.Equal(4, unfiltered.Total)
}

func (s *InfraScopeAPISuite) TestListScopesMineRejectsInvalidBoolean() {
	resp := s.http.get("/api/v1/scopes?mine=invalid")
	defer resp.Body.Close()
	s.Equal(http.StatusBadRequest, resp.StatusCode)
	s.assertScopeError(resp, "malformed")
}

func (s *InfraScopeAPISuite) TestDeleteScopeHappyPath() {
	ctx := context.Background()
	id := s.createScopeViaRepo(ctx, s.infraID, "prod", "prd", nil)

	resp := s.http.delete(fmt.Sprintf("/api/v1/scopes/%d", id))
	defer resp.Body.Close()
	s.Equal(http.StatusNoContent, resp.StatusCode)

	check := s.http.get(fmt.Sprintf("/api/v1/scopes/%d", id))
	defer check.Body.Close()
	s.Equal(http.StatusNotFound, check.StatusCode)
}

func (s *InfraScopeAPISuite) TestCalcDiffRejectsInvalidBlockIDs() {
	ctx := context.Background()
	id := s.createScopeViaRepo(ctx, s.infraID, "prod", "prd", nil)

	resp := s.http.postJSON(fmt.Sprintf("/api/v1/scopes/%d/calcdiff", id), map[string]any{
		"block_ids": []int64{0},
	})
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertScopeError(resp, "validation")
}

func (s *InfraScopeAPISuite) TestApplyPlannedRequiresPlanJobID() {
	ctx := context.Background()
	id := s.createScopeViaRepo(ctx, s.infraID, "prod", "prd", nil)

	resp := s.http.postJSON(fmt.Sprintf("/api/v1/scopes/%d/applyplanned", id), map[string]any{})
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertScopeError(resp, "validation")
}

func (s *InfraScopeAPISuite) TestCalcImportRequiresBlockIDs() {
	ctx := context.Background()
	id := s.createScopeViaRepo(ctx, s.infraID, "prod", "prd", nil)

	resp := s.http.postJSON(fmt.Sprintf("/api/v1/scopes/%d/calcimport", id), map[string]any{})
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertScopeError(resp, "validation")
}

func (s *InfraScopeAPISuite) TestDoImportRequiresResources() {
	ctx := context.Background()
	id := s.createScopeViaRepo(ctx, s.infraID, "prod", "prd", nil)

	resp := s.http.postJSON(fmt.Sprintf("/api/v1/scopes/%d/doimport", id), map[string]any{})
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertScopeError(resp, "validation")
}

type scopeCreateRequest struct {
	InfraID           int64  `json:"infra"`
	Name              string `json:"name"`
	Deduplicator      string `json:"deduplicator"`
	GrantedToID       *int64 `json:"granted_to,omitempty"`
	DefaultProviderID *int64 `json:"default_provider,omitempty"`
}

type scopeUpdateRequest struct {
	Name              *string `json:"name,omitempty"`
	Deduplicator      *string `json:"deduplicator,omitempty"`
	GrantedToID       *int64  `json:"granted_to,omitempty"`
	DefaultProviderID *int64  `json:"default_provider,omitempty"`
}

type scopeCreateResponse struct {
	ID    int64    `json:"id"`
	Infra jsonLink `json:"infra"`
	Name  string   `json:"name"`
}

type scopeResponse struct {
	ID              int64     `json:"id"`
	Infra           jsonLink  `json:"infra"`
	GrantedTo       jsonLink  `json:"granted_to"`
	DefaultProvider jsonLink  `json:"default_provider"`
	Name            string    `json:"name"`
	Deduplicator    string    `json:"deduplicator"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (s *InfraScopeAPISuite) fetchScope(id int64) scopeResponse {
	resp := s.http.get(fmt.Sprintf("/api/v1/scopes/%d", id))
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var got scopeResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *InfraScopeAPISuite) fetchScopesQuery(q url.Values) listResponse[scopeResponse] {
	resp := s.http.get("/api/v1/scopes?" + q.Encode())
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var got listResponse[scopeResponse]
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *InfraScopeAPISuite) assertScopeError(resp *http.Response, expected string) {
	var errResp errorResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&errResp))
	s.Equal(expected, errResp.Category)
}

func (s *InfraScopeAPISuite) createScopeViaRepo(
	ctx context.Context,
	infraID int64,
	name string,
	deduplicator string,
	grantedToID *int64,
) int64 {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	scope := domaininfra.InfraScope{
		Infra:        domaininfra.Infra{ID: infraID},
		Name:         name,
		Deduplicator: deduplicator,
	}
	if grantedToID != nil {
		scope.GrantedTo = meta.Link{ID: *grantedToID}
	}
	created, err := uow.InfraScopeRepo().Create(ctx, scope)
	s.Require().NoError(err)
	return created.Obj.ID
}

func (s *InfraScopeAPISuite) createTeam(shortName, fullName string) int64 {
	row := s.Pool.QueryRow(
		s.Ctx,
		"INSERT INTO teams (short_name, full_name) VALUES ($1, $2) RETURNING id",
		shortName,
		fullName,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *InfraScopeAPISuite) addUserToTeam(userID, teamID int64) {
	_, err := s.Pool.Exec(s.Ctx, "INSERT INTO team_users (user_id, team_id) VALUES ($1, $2)", userID, teamID)
	s.Require().NoError(err)
}

func scopeIDs(scopes []scopeResponse) []int64 {
	ids := make([]int64, 0, len(scopes))
	for _, scope := range scopes {
		ids = append(ids, scope.ID)
	}
	return ids
}

func (s *InfraScopeAPISuite) createInfra(teamID int64, name string, dedupLength int) int64 {
	row := s.Pool.QueryRow(
		s.Ctx,
		`INSERT INTO infras (team_id, name, description, type, dedup_is_suffix, dedup_length)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id`,
		teamID,
		name,
		name+" infra",
		domaininfra.InfraTypeTerraform,
		false,
		dedupLength,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *InfraScopeAPISuite) createProvider(infraID int64, name string) int64 {
	providerTypeID := s.createProviderType(infraID, name+"-type")
	row := s.Pool.QueryRow(
		s.Ctx,
		`INSERT INTO providers (infra_id, provider_type_id, name, values)
		 VALUES ($1, $2, $3, '{}'::jsonb)
		 RETURNING id`,
		infraID,
		providerTypeID,
		name,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *InfraScopeAPISuite) createProviderType(infraID int64, name string) int64 {
	row := s.Pool.QueryRow(
		s.Ctx,
		`INSERT INTO provider_types (infra_id, name, link, version)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id`,
		infraID,
		name,
		"hashicorp/"+name,
		"1.0.0",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func TestInfraScopeAPISuite(t *testing.T) {
	suite.Run(t, new(InfraScopeAPISuite))
}
