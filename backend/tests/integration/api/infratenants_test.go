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

	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	"github.com/amyasnikov/iacinator/internal/infra/db"
	"github.com/amyasnikov/iacinator/tests/integration/helpers"
)

type InfraTenantAPISuite struct {
	helpers.APISuite
	http          httpHelpers
	ownerTeamID   int64
	granteeTeamID int64
	infraID       int64
	otherInfraID  int64
}

func (s *InfraTenantAPISuite) SetupTest() {
	s.TruncateTables("infra_tenants", "providers", "jobs", "provider_types", "infras", "teams")
	s.ensureMockAuthUser()
	s.ownerTeamID = s.createTeam("OWN", "Owner Team")
	s.granteeTeamID = s.createTeam("APP", "App Team")
	s.infraID = s.createInfra(s.ownerTeamID, "core", 3)
	s.otherInfraID = s.createInfra(s.ownerTeamID, "edge", 3)
	s.http = newHTTPHelpers(&s.Suite, s.BaseURL)
}

func (s *InfraTenantAPISuite) TestCreateTenantHappyPath() {
	body := tenantCreateRequest{
		InfraID:      s.infraID,
		Name:         "prod",
		Deduplicator: "prd",
		GrantedToID:  &s.granteeTeamID,
	}
	resp := s.http.postJSON("/api/v1/tenants", body)
	defer resp.Body.Close()

	s.Equal(http.StatusCreated, resp.StatusCode)

	var created tenantCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
	s.NotZero(created.ID)
	s.Equal(s.infraID, created.Infra.ID)
	s.Equal("prod", created.Name)

	got := s.fetchTenant(created.ID)
	s.Equal("prod", got.Name)
	s.Equal("prd", got.Deduplicator)
	s.Equal(s.infraID, got.Infra.ID)
	s.Equal("core", got.Infra.Name)
	s.Equal(s.granteeTeamID, got.GrantedTo.ID)
	s.Equal("APP", got.GrantedTo.Name)
}

func (s *InfraTenantAPISuite) TestCreateTenantWithoutGrant() {
	body := map[string]any{
		"infra":        s.infraID,
		"name":         "prod",
		"deduplicator": "prd",
	}
	resp := s.http.postJSON("/api/v1/tenants", body)
	defer resp.Body.Close()
	s.Equal(http.StatusCreated, resp.StatusCode)

	var created tenantCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))

	got := s.fetchTenant(created.ID)
	s.Zero(got.GrantedTo.ID)
	s.Empty(got.GrantedTo.Name)
}

func (s *InfraTenantAPISuite) TestCreateTenantWithDefaultProvider() {
	providerID := s.createProvider(s.infraID, "aws-main")
	body := tenantCreateRequest{
		InfraID:           s.infraID,
		Name:              "prod",
		Deduplicator:      "prd",
		DefaultProviderID: &providerID,
	}
	resp := s.http.postJSON("/api/v1/tenants", body)
	defer resp.Body.Close()
	s.Equal(http.StatusCreated, resp.StatusCode)

	var created tenantCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))

	got := s.fetchTenant(created.ID)
	s.Equal(providerID, got.DefaultProvider.ID)
	s.Equal("aws-main", got.DefaultProvider.Name)
}

func (s *InfraTenantAPISuite) TestCreateTenantValidationFailed() {
	body := tenantCreateRequest{
		InfraID:      s.infraID,
		Name:         "prod",
		Deduplicator: "toolong",
	}
	resp := s.http.postJSON("/api/v1/tenants", body)
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertTenantError(resp, "validation")
}

func (s *InfraTenantAPISuite) TestCreateTenantRejectsInvalidGrant() {
	body := map[string]any{
		"infra":        s.infraID,
		"name":         "prod",
		"deduplicator": "prd",
		"granted_to":   0,
	}
	resp := s.http.postJSON("/api/v1/tenants", body)
	defer resp.Body.Close()

	s.Equal(http.StatusBadRequest, resp.StatusCode)
}

func (s *InfraTenantAPISuite) TestPatchTenantClearsGrant() {
	ctx := context.Background()
	id := s.createTenantViaRepo(ctx, s.infraID, "prod", "prd", &s.granteeTeamID)

	resp := s.http.patchJSON(fmt.Sprintf("/api/v1/tenants/%d", id), map[string]any{
		"granted_to": nil,
	})
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	got := s.fetchTenant(id)
	s.Zero(got.GrantedTo.ID)
	s.Empty(got.GrantedTo.Name)
}

func (s *InfraTenantAPISuite) TestPatchTenantDefaultProvider() {
	ctx := context.Background()
	id := s.createTenantViaRepo(ctx, s.infraID, "prod", "prd", nil)
	providerID := s.createProvider(s.infraID, "aws-main")

	resp := s.http.patchJSON(fmt.Sprintf("/api/v1/tenants/%d", id), map[string]any{
		"default_provider": providerID,
	})
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	got := s.fetchTenant(id)
	s.Equal(providerID, got.DefaultProvider.ID)
	s.Equal("aws-main", got.DefaultProvider.Name)
}

func (s *InfraTenantAPISuite) TestPatchTenantRejectsInvalidGrant() {
	ctx := context.Background()
	id := s.createTenantViaRepo(ctx, s.infraID, "prod", "prd", nil)

	resp := s.http.patchJSON(fmt.Sprintf("/api/v1/tenants/%d", id), map[string]any{
		"granted_to": 0,
	})
	defer resp.Body.Close()
	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
}

func (s *InfraTenantAPISuite) TestPatchTenantHappyPath() {
	ctx := context.Background()
	id := s.createTenantViaRepo(ctx, s.infraID, "prod", "prd", nil)

	name := "dev"
	deduplicator := "dev"
	resp := s.http.patchJSON(fmt.Sprintf("/api/v1/tenants/%d", id), tenantUpdateRequest{
		Name:         &name,
		Deduplicator: &deduplicator,
		GrantedToID:  &s.granteeTeamID,
	})
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	got := s.fetchTenant(id)
	s.Equal("dev", got.Name)
	s.Equal("dev", got.Deduplicator)
	s.Equal(s.granteeTeamID, got.GrantedTo.ID)
}

func (s *InfraTenantAPISuite) TestListTenantsFilterByInfraID() {
	ctx := context.Background()
	_ = s.createTenantViaRepo(ctx, s.infraID, "prod", "prd", &s.granteeTeamID)
	_ = s.createTenantViaRepo(ctx, s.infraID, "dev", "dev", nil)
	_ = s.createTenantViaRepo(ctx, s.otherInfraID, "other", "oth", nil)

	got := s.fetchTenantsQuery(url.Values{
		"infra_id": {fmt.Sprintf("%d", s.infraID)},
		"page":     {"1"},
		"size":     {"10"},
	})
	s.Equal(2, got.Total)
	s.Len(got.Items, 2)
	for _, item := range got.Items {
		s.Equal(s.infraID, item.Infra.ID)
	}
}

func (s *InfraTenantAPISuite) TestTenantDiffFieldsReadBack() {
	ctx := context.Background()
	id := s.createTenantViaRepo(ctx, s.infraID, "prod", "prd", nil)
	diffAt := time.Now().UTC()
	_, err := s.Pool.Exec(
		ctx,
		"UPDATE infra_tenants SET last_diff = $1, last_diff_at = $2 WHERE id = $3",
		"plan: 1 to add",
		diffAt,
		id,
	)
	s.Require().NoError(err)

	got := s.fetchTenant(id)
	s.Equal("plan: 1 to add", got.LastDiff)
	s.Require().NotNil(got.LastDiffAt)
	s.WithinDuration(diffAt, *got.LastDiffAt, time.Second)

	list := s.fetchTenantsQuery(url.Values{
		"infra_id": {fmt.Sprintf("%d", s.infraID)},
		"page":     {"1"},
		"size":     {"10"},
	})
	s.Require().Len(list.Items, 1)
	s.Equal("plan: 1 to add", list.Items[0].LastDiff)
	s.Require().NotNil(list.Items[0].LastDiffAt)
	s.WithinDuration(diffAt, *list.Items[0].LastDiffAt, time.Second)
}

func (s *InfraTenantAPISuite) TestDeleteTenantHappyPath() {
	ctx := context.Background()
	id := s.createTenantViaRepo(ctx, s.infraID, "prod", "prd", nil)

	resp := s.http.delete(fmt.Sprintf("/api/v1/tenants/%d", id))
	defer resp.Body.Close()
	s.Equal(http.StatusNoContent, resp.StatusCode)

	check := s.http.get(fmt.Sprintf("/api/v1/tenants/%d", id))
	defer check.Body.Close()
	s.Equal(http.StatusNotFound, check.StatusCode)
}

func (s *InfraTenantAPISuite) TestCalcDiffRejectsInvalidBlockIDs() {
	ctx := context.Background()
	id := s.createTenantViaRepo(ctx, s.infraID, "prod", "prd", nil)

	resp := s.http.postJSON(fmt.Sprintf("/api/v1/tenants/%d/calcdiff", id), map[string]any{
		"block_ids": []int64{0},
	})
	defer resp.Body.Close()

	s.Equal(http.StatusBadRequest, resp.StatusCode)
	s.assertTenantError(resp, "malformed")
}

func (s *InfraTenantAPISuite) TestApplySchedulesJobWithEmptyBlockIDs() {
	ctx := context.Background()
	id := s.createTenantViaRepo(ctx, s.infraID, "prod", "prd", nil)

	resp := s.http.postJSON(fmt.Sprintf("/api/v1/tenants/%d/apply", id), map[string]any{
		"block_ids": []int64{},
	})
	defer resp.Body.Close()

	s.Equal(http.StatusOK, resp.StatusCode)
	var got jobResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	s.NotZero(got.ID)
	s.Equal("apply", got.Workflow)
	s.Equal("pending", got.Status)
	s.Equal(int64(1), got.StartedBy.ID)
	s.Equal(float64(id), got.Arguments["tenant_id"])
	blockIDs, ok := got.Arguments["block_ids"].([]any)
	s.Require().True(ok)
	s.Empty(blockIDs)
}

type tenantCreateRequest struct {
	InfraID           int64  `json:"infra"`
	Name              string `json:"name"`
	Deduplicator      string `json:"deduplicator"`
	GrantedToID       *int64 `json:"granted_to,omitempty"`
	DefaultProviderID *int64 `json:"default_provider,omitempty"`
}

type tenantUpdateRequest struct {
	Name              *string `json:"name,omitempty"`
	Deduplicator      *string `json:"deduplicator,omitempty"`
	GrantedToID       *int64  `json:"granted_to,omitempty"`
	DefaultProviderID *int64  `json:"default_provider,omitempty"`
}

type tenantCreateResponse struct {
	ID    int64    `json:"id"`
	Infra jsonLink `json:"infra"`
	Name  string   `json:"name"`
}

type tenantResponse struct {
	ID              int64      `json:"id"`
	Infra           jsonLink   `json:"infra"`
	GrantedTo       jsonLink   `json:"granted_to"`
	DefaultProvider jsonLink   `json:"default_provider"`
	Name            string     `json:"name"`
	Deduplicator    string     `json:"deduplicator"`
	LastDiff        string     `json:"last_diff"`
	LastDiffAt      *time.Time `json:"last_diff_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (s *InfraTenantAPISuite) fetchTenant(id int64) tenantResponse {
	resp := s.http.get(fmt.Sprintf("/api/v1/tenants/%d", id))
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var got tenantResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *InfraTenantAPISuite) fetchTenantsQuery(q url.Values) listResponse[tenantResponse] {
	resp := s.http.get("/api/v1/tenants?" + q.Encode())
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var got listResponse[tenantResponse]
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *InfraTenantAPISuite) assertTenantError(resp *http.Response, expected string) {
	var errResp errorResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&errResp))
	s.Equal(expected, errResp.Category)
}

func (s *InfraTenantAPISuite) createTenantViaRepo(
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
	created, err := uow.InfraTenantRepo().Create(ctx, grantedToID, domaininfra.InfraTenant{
		Infra:        domaininfra.Infra{ID: infraID},
		Name:         name,
		Deduplicator: deduplicator,
	})
	s.Require().NoError(err)
	return created.Obj.ID
}

func (s *InfraTenantAPISuite) createTeam(shortName, fullName string) int64 {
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

func (s *InfraTenantAPISuite) createInfra(teamID int64, name string, dedupLength int) int64 {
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

func (s *InfraTenantAPISuite) createProvider(infraID int64, name string) int64 {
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

func (s *InfraTenantAPISuite) createProviderType(infraID int64, name string) int64 {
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

func (s *InfraTenantAPISuite) ensureMockAuthUser() {
	_, err := s.Pool.Exec(
		s.Ctx,
		`INSERT INTO users (id, username, email, password_hash, is_superuser)
		 VALUES (1, 'mock', 'mock@example.com', 'hash', true)
		 ON CONFLICT (id) DO NOTHING`,
	)
	s.Require().NoError(err)
}

func TestInfraTenantAPISuite(t *testing.T) {
	suite.Run(t, new(InfraTenantAPISuite))
}
