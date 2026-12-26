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

	domaininfra "github.com/amyasnikov/ibf/internal/domain/infra"
	"github.com/amyasnikov/ibf/internal/domain/job"
	"github.com/amyasnikov/ibf/internal/domain/provider"
	"github.com/amyasnikov/ibf/internal/infra/db"
	"github.com/amyasnikov/ibf/tests/integration/helpers"
)

type ProviderTypeAPISuite struct {
	helpers.APISuite
	http    httpHelpers
	teamID  int64
	infraID int64
}

func (s *ProviderTypeAPISuite) SetupTest() {
	s.TruncateTables("jobs", "providers", "provider_types", "infras", "teams", "users")
	s.EnsureMockAuthUser()
	s.teamID = s.createTeam()
	s.infraID = s.createInfra("core")
	s.http = newHTTPHelpers(&s.Suite, s.BaseURL)
}

func (s *ProviderTypeAPISuite) TestCreateProviderTypeValidationFailed() {
	body := providerTypeCreateRequest{
		Name:    "Aws",
		Link:    "hashicorp/aws",
		Version: "1.2.3",
	}
	resp := s.http.postJSON(fmt.Sprintf("/api/infras/%d/providertypes", s.infraID), body)
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertError(resp, "validation")
}

func (s *ProviderTypeAPISuite) TestCreateProviderTypeRejectsInvalidSecretOverride() {
	body := providerTypeCreateRequest{
		Name:            "aws",
		Link:            "hashicorp/aws",
		Version:         "1.2.3",
		SecretOverrides: []string{"secret_key"},
	}
	resp := s.http.postJSON(fmt.Sprintf("/api/infras/%d/providertypes", s.infraID), body)
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertError(resp, "validation")
}

func (s *ProviderTypeAPISuite) TestCreateProviderTypeHappyPath() {
	body := providerTypeCreateRequest{
		Name:            "aws",
		Link:            "hashicorp/aws",
		Version:         "1.2.3",
		SecretOverrides: []string{"/secret_key"},
	}
	resp := s.http.postJSON(fmt.Sprintf("/api/infras/%d/providertypes", s.infraID), body)
	defer resp.Body.Close()

	s.Equal(http.StatusCreated, resp.StatusCode)

	var created providerTypeCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
	s.NotZero(created.ID)
	s.Equal(s.infraID, created.Infra.ID)
	s.Equal("aws", created.Name)

	got := s.fetchProviderType(created.ID)
	s.Equal("hashicorp/aws", got.Link)
	s.Equal("1.2.3", got.Version)
	s.Equal([]string{"/secret_key"}, got.SecretOverrides)
	gotSchema, err := json.Marshal(got.Schema)
	s.Require().NoError(err)
	s.JSONEq("{}", string(gotSchema))
}

func (s *ProviderTypeAPISuite) TestGetProviderTypeByID() {
	ctx := context.Background()
	id := s.createProviderTypeViaRepo(ctx, provider.ProviderType{
		Name:            "aws",
		Link:            "hashicorp/aws",
		Version:         "1.2.3",
		SecretOverrides: []string{"/secret_key"},
		Schema: provider.ProviderSchema{
			Provider: json.RawMessage(`{
				"type":"object",
				"properties":{"secret_key":{"type":"string"}}
			}`),
		},
	})

	got := s.fetchProviderType(id)
	s.Equal("aws", got.Name)
	s.Equal("hashicorp/aws", got.Link)
	s.Equal("1.2.3", got.Version)
	s.Equal([]string{"/secret_key"}, got.SecretOverrides)
	wantSchema, err := json.Marshal(provider.ProviderSchema{
		Provider: json.RawMessage(`{
			"type":"object",
			"properties":{"secret_key":{"type":"string","x-secret":true}}
		}`),
	})
	s.Require().NoError(err)
	gotSchema, err := json.Marshal(got.Schema)
	s.Require().NoError(err)
	s.JSONEq(string(wantSchema), string(gotSchema))
	s.Nil(got.LockedByJob)
}

func (s *ProviderTypeAPISuite) TestUpdateProviderTypeValidationFailed() {
	ctx := context.Background()
	id := s.createProviderTypeViaRepo(ctx, provider.ProviderType{
		Name:    "aws",
		Link:    "hashicorp/aws",
		Version: "1.2.3",
	})

	resp := s.http.patchJSON(fmt.Sprintf("/api/providertypes/%d", id), providerTypeUpdateRequest{})
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertError(resp, "validation")
}

func (s *ProviderTypeAPISuite) TestUpdateProviderTypeHappyPath() {
	ctx := context.Background()
	id := s.createProviderTypeViaRepo(ctx, provider.ProviderType{
		Name:    "aws",
		Link:    "hashicorp/aws",
		Version: "1.2.3",
		Schema: provider.ProviderSchema{
			Provider: json.RawMessage(`{"title":"Old"}`),
		},
	})

	version := "1.2.4"
	resp := s.http.patchJSON(
		fmt.Sprintf("/api/providertypes/%d", id),
		providerTypeUpdateRequest{Version: &version},
	)
	defer resp.Body.Close()

	s.Equal(http.StatusOK, resp.StatusCode)

	got := s.fetchProviderType(id)
	s.Equal("1.2.4", got.Version)
	wantOld, err := json.Marshal(provider.ProviderSchema{
		Provider: json.RawMessage(`{"title":"Old"}`),
	})
	s.Require().NoError(err)
	gotOld, err := json.Marshal(got.Schema)
	s.Require().NoError(err)
	s.JSONEq(string(wantOld), string(gotOld))
}

func (s *ProviderTypeAPISuite) TestUpdateProviderTypeSecretOverrides() {
	ctx := context.Background()
	id := s.createProviderTypeViaRepo(ctx, provider.ProviderType{
		Name:            "aws",
		Link:            "hashicorp/aws",
		Version:         "1.2.3",
		SecretOverrides: []string{"/old"},
		Schema: provider.ProviderSchema{Provider: json.RawMessage(`{
			"type":"object",
			"properties":{"secret_key":{"type":"string"}}
		}`)},
	})

	overrides := []string{"/secret_key"}
	resp := s.http.patchJSON(
		fmt.Sprintf("/api/providertypes/%d", id),
		providerTypeUpdateRequest{SecretOverrides: &overrides},
	)
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	got := s.fetchProviderType(id)
	s.Equal(overrides, got.SecretOverrides)
	effectiveSchema, err := json.Marshal(got.Schema)
	s.Require().NoError(err)
	s.JSONEq(`{
		"provider":{
			"type":"object",
			"properties":{"secret_key":{"type":"string","x-secret":true}}
		}
	}`, string(effectiveSchema))
}

func (s *ProviderTypeAPISuite) TestUpdateProviderTypeRejectedWhileLocked() {
	ctx := context.Background()
	id := s.createProviderTypeViaRepo(ctx, provider.ProviderType{
		Name:    "aws",
		Link:    "hashicorp/aws",
		Version: "1.2.3",
	})
	s.setProviderTypeLocked(ctx, id)

	version := "1.2.4"
	resp := s.http.patchJSON(
		fmt.Sprintf("/api/providertypes/%d", id),
		providerTypeUpdateRequest{Version: &version},
	)
	defer resp.Body.Close()

	s.Equal(http.StatusConflict, resp.StatusCode)
	s.assertError(resp, "entity_locked")
}

func (s *ProviderTypeAPISuite) TestDeleteProviderTypeHappyPath() {
	ctx := context.Background()
	id := s.createProviderTypeViaRepo(ctx, provider.ProviderType{
		Name:    "aws",
		Link:    "hashicorp/aws",
		Version: "1.2.3",
	})

	resp := s.http.delete(fmt.Sprintf("/api/providertypes/%d", id))
	defer resp.Body.Close()
	s.Equal(http.StatusNoContent, resp.StatusCode)

	check := s.http.get(fmt.Sprintf("/api/providertypes/%d", id))
	defer check.Body.Close()
	s.Equal(http.StatusNotFound, check.StatusCode)
}

func (s *ProviderTypeAPISuite) TestListProviderTypesPagination() {
	ctx := context.Background()
	awsID := s.createProviderTypeViaRepo(
		ctx,
		provider.ProviderType{Name: "aws", Link: "hashicorp/aws", Version: "1.2.3"},
	)
	s.createProviderViaRepo(ctx, "aws-main", awsID)
	s.createProviderViaRepo(ctx, "aws-backup", awsID)
	_ = s.createProviderTypeViaRepo(
		ctx,
		provider.ProviderType{Name: "azure", Link: "hashicorp/azurerm", Version: "3.4.5"},
	)
	_ = s.createProviderTypeViaRepo(
		ctx,
		provider.ProviderType{Name: "google", Link: "hashicorp/google", Version: "6.0.0"},
	)

	firstPage := s.fetchProviderTypesPage(1, 2)
	secondPage := s.fetchProviderTypesPage(2, 2)

	s.False(firstPage.LastPage)
	s.Equal(3, firstPage.Total)
	s.Len(firstPage.Items, 2)

	s.True(secondPage.LastPage)
	s.Equal(3, secondPage.Total)
	s.Len(secondPage.Items, 1)
	providerCounts := map[string]int{}
	for _, item := range append(firstPage.Items, secondPage.Items...) {
		s.Nil(item.SecretOverrides)
		providerCounts[item.Name] = item.ProviderCount
	}
	s.Equal(map[string]int{"aws": 2, "azure": 0, "google": 0}, providerCounts)
}

func (s *ProviderTypeAPISuite) TestListProviderTypesSearchByName() {
	ctx := context.Background()
	awsID := s.createProviderTypeViaRepo(
		ctx,
		provider.ProviderType{Name: "aws", Link: "hashicorp/aws", Version: "1.0.0"},
	)
	_ = s.createProviderTypeViaRepo(
		ctx,
		provider.ProviderType{Name: "google", Link: "hashicorp/google", Version: "2.0.0"},
	)
	_ = s.createProviderTypeViaRepo(
		ctx,
		provider.ProviderType{Name: "azure", Link: "hashicorp/azurerm", Version: "3.0.0"},
	)

	got := s.fetchProviderTypesQuery(url.Values{"q": {"google"}, "page": {"1"}, "size": {"10"}})
	s.Equal(1, got.Total)
	s.Require().Len(got.Items, 1)
	s.Equal("google", got.Items[0].Name)

	got = s.fetchProviderTypesQuery(url.Values{"id": {fmt.Sprint(awsID)}})
	s.Equal(1, got.Total)
	s.Require().Len(got.Items, 1)
	s.Equal("aws", got.Items[0].Name)
}

type providerTypeCreateRequest struct {
	Name            string   `json:"name"`
	Link            string   `json:"link"`
	Version         string   `json:"version"`
	SecretOverrides []string `json:"secret_overrides,omitempty"`
}

type providerTypeUpdateRequest struct {
	Version         *string          `json:"version,omitempty"`
	DefaultValues   *json.RawMessage `json:"default_values,omitempty"`
	SecretOverrides *[]string        `json:"secret_overrides,omitempty"`
}

type providerTypeCreateResponse struct {
	ID    int64    `json:"id"`
	Infra jsonLink `json:"infra"`
	Name  string   `json:"name"`
}

type providerTypeResponse struct {
	ID               int64                         `json:"id"`
	Infra            jsonLink                      `json:"infra"`
	Name             string                        `json:"name"`
	Link             string                        `json:"link"`
	Version          string                        `json:"version"`
	ProviderCount    int                           `json:"provider_count"`
	Schema           provider.ProviderSchema       `json:"schema"`
	DefaultValues    json.RawMessage               `json:"default_values"`
	DefaultValueMeta map[string]provider.ValueMeta `json:"default_value_meta"`
	SecretOverrides  []string                      `json:"secret_overrides"`
	LockedByJob      *jsonLink                     `json:"locked_by_job"`
	CreatedAt        time.Time                     `json:"created_at"`
	UpdatedAt        time.Time                     `json:"updated_at"`
}

func (s *ProviderTypeAPISuite) fetchProviderType(id int64) providerTypeResponse {
	resp := s.http.get(fmt.Sprintf("/api/providertypes/%d", id))
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var got providerTypeResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *ProviderTypeAPISuite) fetchProviderTypesPage(page, size int) listResponse[providerTypeResponse] {
	resp := s.http.get(fmt.Sprintf("/api/infras/%d/providertypes?page=%d&size=%d", s.infraID, page, size))
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var got listResponse[providerTypeResponse]
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *ProviderTypeAPISuite) fetchProviderTypesQuery(q url.Values) listResponse[providerTypeResponse] {
	path := fmt.Sprintf("/api/infras/%d/providertypes?%s", s.infraID, q.Encode())
	resp := s.http.get(path)
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var got listResponse[providerTypeResponse]
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *ProviderTypeAPISuite) assertError(resp *http.Response, expected string) {
	var errResp errorResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&errResp))
	s.Equal(expected, errResp.Category)
}

func (s *ProviderTypeAPISuite) createProviderTypeViaRepo(
	ctx context.Context,
	pt provider.ProviderType,
) int64 {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	created, err := uow.ProviderTypeRepo().Create(ctx, s.infraID, pt)
	s.Require().NoError(err)
	return created.Obj.ID
}

func (s *ProviderTypeAPISuite) createProviderViaRepo(ctx context.Context, name string, providerTypeID int64) {
	s.createProviderWithValuesViaRepo(ctx, name, providerTypeID, map[string]any{})
}

func (s *ProviderTypeAPISuite) createProviderWithValuesViaRepo(
	ctx context.Context,
	name string,
	providerTypeID int64,
	values map[string]any,
) {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	_, err = uow.ProviderRepo().Create(ctx, s.infraID, provider.Provider{
		Name:   name,
		Values: values,
		Type:   provider.ProviderType{ID: providerTypeID},
	})
	s.Require().NoError(err)
}

func (s *ProviderTypeAPISuite) setProviderTypeLocked(ctx context.Context, providerTypeID int64) {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	var riverJobID int64
	s.Require().NoError(conn.QueryRow(
		ctx,
		"INSERT INTO river_job (args, kind, max_attempts) VALUES ('{}'::jsonb, $1, 1) RETURNING id",
		job.WorkflowProviderTypeSchemaSync,
	).Scan(&riverJobID))
	var jobID int64
	s.Require().NoError(conn.QueryRow(
		ctx,
		`INSERT INTO jobs (workflow, status, river_job_id, arguments, started_by, owner_teams)
		 VALUES ($1, $2, $3, '{}'::jsonb, (SELECT username FROM users WHERE id = $4), '{}')
		 RETURNING id`,
		job.WorkflowProviderTypeSchemaSync,
		job.JobStatusPending,
		riverJobID,
		s.insertUser("locker"),
	).Scan(&jobID))
	uow := db.NewPgUoW(conn)
	s.Require().NoError(uow.ProviderTypeRepo().SetLockedByJobID(ctx, providerTypeID, jobID))
}

func (s *ProviderTypeAPISuite) insertUser(username string) int64 {
	row := s.Pool.QueryRow(
		s.Ctx,
		`INSERT INTO users (username, email, password_hash)
		 VALUES ($1, $2, $3)
		 RETURNING id`,
		username,
		username+"@example.com",
		"hash",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *ProviderTypeAPISuite) createTeam() int64 {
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

func (s *ProviderTypeAPISuite) createInfra(name string) int64 {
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

func TestProviderTypeAPISuite(t *testing.T) {
	suite.Run(t, new(ProviderTypeAPISuite))
}

func (s *ProviderTypeAPISuite) TestUpdateDefaultValuesOnly() {
	ctx := context.Background()
	id := s.createProviderTypeViaRepo(ctx, provider.ProviderType{
		Name: "aws", Link: "hashicorp/aws", Version: "1.2.3",
		Schema: provider.ProviderSchema{Provider: json.RawMessage(`{
			"type":"object",
			"properties":{"region":{"type":"string"},"token":{"type":"string","x-secret":true}}
		}`)},
		DefaultValues: map[string]any{"token": "old"},
	})
	defaults := json.RawMessage(`{"region":"eu-central-1"}`)
	resp := s.http.patchJSON(
		fmt.Sprintf("/api/providertypes/%d", id),
		providerTypeUpdateRequest{DefaultValues: &defaults},
	)
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	got := s.fetchProviderType(id)
	s.JSONEq(`{"region":"eu-central-1"}`, string(got.DefaultValues))
	s.Equal(map[string]provider.ValueMeta{"/token": {Secret: true}}, got.DefaultValueMeta)
	var jobCount int
	s.Require().NoError(s.Pool.QueryRow(ctx, "SELECT COUNT(*) FROM jobs").Scan(&jobCount))
	s.Zero(jobCount)
}

func (s *ProviderTypeAPISuite) TestUpdateDefaultValuesValidatesDependents() {
	ctx := context.Background()
	createType := func(name, version string, rule *provider.SyncRule) int64 {
		return s.createProviderTypeViaRepo(ctx, provider.ProviderType{
			Name: name, Link: "hashicorp/aws", Version: version,
			Schema: provider.ProviderSchema{Provider: json.RawMessage(`{
				"type":"object",
				"properties":{"region":{"type":"string"}},
				"required":["region"]
			}`)},
			DefaultValues: map[string]any{"region": "eu-central-1"},
			SyncRule:      rule,
		})
	}
	defaults := json.RawMessage(`{}`)

	inheritedID := createType("aws-inherited", "1.2.3", nil)
	s.createProviderViaRepo(ctx, "aws-inherited", inheritedID)
	resp := s.http.patchJSON(
		fmt.Sprintf("/api/providertypes/%d", inheritedID),
		providerTypeUpdateRequest{DefaultValues: &defaults},
	)
	defer resp.Body.Close()
	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	var errResp struct {
		Extra struct {
			FieldErrors []struct {
				FieldName    string `json:"field_name"`
				ErrorMessage string `json:"error_message"`
			} `json:"field_errors"`
		} `json:"extra"`
	}
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&errResp))
	s.Require().Len(errResp.Extra.FieldErrors, 1)
	s.Equal("default_values", errResp.Extra.FieldErrors[0].FieldName)
	s.Contains(errResp.Extra.FieldErrors[0].ErrorMessage, "aws-inherited")
	s.JSONEq(`{"region":"eu-central-1"}`, string(s.fetchProviderType(inheritedID).DefaultValues))

	overriddenID := createType("aws-overridden", "1.2.4", nil)
	s.createProviderWithValuesViaRepo(ctx, "aws-overridden", overriddenID, map[string]any{"region": "us-east-1"})
	resp = s.http.patchJSON(
		fmt.Sprintf("/api/providertypes/%d", overriddenID),
		providerTypeUpdateRequest{DefaultValues: &defaults},
	)
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	syncID := createType("aws-sync", "1.2.5", &provider.SyncRule{
		Enabled: true, File: "providers.json", NamePath: "/name",
	})
	resp = s.http.patchJSON(
		fmt.Sprintf("/api/providertypes/%d", syncID),
		providerTypeUpdateRequest{DefaultValues: &defaults},
	)
	defer resp.Body.Close()
	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertError(resp, "validation")
}

func (s *ProviderTypeAPISuite) TestUpdateDefaultValuesRejectsNonObject() {
	ctx := context.Background()
	id := s.createProviderTypeViaRepo(ctx, provider.ProviderType{
		Name: "aws", Link: "hashicorp/aws", Version: "1.2.3",
		Schema: provider.ProviderSchema{Provider: json.RawMessage(`{"type":"object"}`)},
	})
	resp := s.http.patchJSON(fmt.Sprintf("/api/providertypes/%d", id), json.RawMessage(`{"default_values":[]}`))
	defer resp.Body.Close()
	s.Equal(http.StatusBadRequest, resp.StatusCode)
}
