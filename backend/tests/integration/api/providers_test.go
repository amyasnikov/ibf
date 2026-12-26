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
	"github.com/amyasnikov/ibf/internal/domain/provider"
	"github.com/amyasnikov/ibf/internal/infra/db"
	"github.com/amyasnikov/ibf/tests/integration/helpers"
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

func (s *ProviderAPISuite) TestCreateProviderReportsEachMissingRequiredValue() {
	typeID := s.createProviderType(provider.ProviderType{
		Name: "routeros", Link: "hashicorp/aws", Version: "2.0.0",
		Schema: provider.ProviderSchema{Provider: json.RawMessage(`{
			"type":"object",
			"properties":{"hosturl":{"type":"string"},"username":{"type":"string"}},
			"required":["hosturl","username"]
		}`)},
	})
	resp := s.http.postJSON(
		fmt.Sprintf("/api/infras/%d/providers", s.infraID),
		providerCreateRequest{
			Name:           "routeros",
			ProviderTypeID: typeID,
			Values:         json.RawMessage(`{}`),
		},
	)
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	var got struct {
		Category string `json:"category"`
		Extra    struct {
			FieldErrors []struct {
				FieldName    string `json:"field_name"`
				SchemaErrors []struct {
					Path    string `json:"path"`
					Message string `json:"message"`
				} `json:"schema_errors"`
			} `json:"field_errors"`
		} `json:"extra"`
	}
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	s.Equal("validation", got.Category)
	s.Require().Len(got.Extra.FieldErrors, 1)
	s.Equal("values", got.Extra.FieldErrors[0].FieldName)
	schemaErrors := got.Extra.FieldErrors[0].SchemaErrors
	s.Require().Len(schemaErrors, 2)
	s.Equal("$.hosturl", schemaErrors[0].Path)
	s.Equal("field is required", schemaErrors[0].Message)
	s.Equal("$.username", schemaErrors[1].Path)
	s.Equal("field is required", schemaErrors[1].Message)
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
	s.JSONEq(`{"region":"us-east-1"}`, string(got.EffectiveValues))
	s.Empty(got.ValueMeta)
	s.NotNil(got.ValueMeta)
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
	s.JSONEq(`{"region":"us-east-1"}`, string(got.EffectiveValues))
	s.Equal(s.providerTypeID, got.ProviderType.ID)
	s.Equal("aws", got.ProviderType.Name)
	s.Equal(s.infraID, got.Infra.ID)
	s.Equal(map[string]provider.ValueMeta{"/token": {Secret: true}}, got.ValueMeta)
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
	s.JSONEq(`{"region":"new"}`, string(got.EffectiveValues))
	stored := s.fetchStoredProvider(ctx, id)
	storedValues, err := json.Marshal(stored.Values)
	s.Require().NoError(err)
	s.JSONEq(`{"region":"new","token":"secret"}`, string(storedValues))
}

func (s *ProviderAPISuite) TestUpdateProviderSecretOnlyChangeIsSaved() {
	ctx := context.Background()
	id := s.createProviderViaRepo(
		ctx,
		"my-provider",
		json.RawMessage(`{"region":"old","token":"secret"}`),
	)

	patch := func(raw string) {
		values := json.RawMessage(raw)
		resp := s.http.patchJSON(
			fmt.Sprintf("/api/providers/%d", id),
			providerUpdateRequest{Values: &values},
		)
		defer resp.Body.Close()
		s.Equal(http.StatusOK, resp.StatusCode)
	}
	// only the secret differs from the stored values
	patch(`{"region":"old","token":"rotated"}`)
	// a secret counts as a change even when its value is the same
	patch(`{"region":"old","token":"rotated"}`)

	stored := s.fetchStoredProvider(ctx, id)
	storedValues, err := json.Marshal(stored.Values)
	s.Require().NoError(err)
	s.JSONEq(`{"region":"old","token":"rotated"}`, string(storedValues))
}

func (s *ProviderAPISuite) TestUpdateProviderUnchangedValuesRejected() {
	ctx := context.Background()
	id := s.createProviderViaRepo(
		ctx,
		"my-provider",
		json.RawMessage(`{"region":"old","token":"secret"}`),
	)

	// the stored secret is omitted, the other values are the same
	values := json.RawMessage(`{"region":"old"}`)
	resp := s.http.patchJSON(
		fmt.Sprintf("/api/providers/%d", id),
		providerUpdateRequest{Values: &values},
	)
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertProviderError(resp, "validation")
	stored := s.fetchStoredProvider(ctx, id)
	storedValues, err := json.Marshal(stored.Values)
	s.Require().NoError(err)
	s.JSONEq(`{"region":"old","token":"secret"}`, string(storedValues))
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
	s.JSONEq(`{"region":"eu-west-1"}`, string(got.EffectiveValues))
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
	alphaID := s.createProviderViaRepo(ctx, "alpha-prod", json.RawMessage(`{}`))
	_ = s.createProviderViaRepo(ctx, "beta-prod", json.RawMessage(`{}`))

	got := s.fetchProvidersQuery(url.Values{"q": {"alpha"}, "page": {"1"}, "size": {"10"}})
	s.Equal(1, got.Total)
	s.Require().Len(got.Items, 1)
	s.Equal("alpha-prod", got.Items[0].Name)

	got = s.fetchProvidersQuery(url.Values{"id": {fmt.Sprint(alphaID)}})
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
	Values *json.RawMessage `json:"values,omitempty"`
}

type providerCreateResponse struct {
	ID    int64    `json:"id"`
	Infra jsonLink `json:"infra"`
	Name  string   `json:"name"`
}

type providerResponse struct {
	ID              int64                         `json:"id"`
	Infra           jsonLink                      `json:"infra"`
	ProviderType    jsonLink                      `json:"provider_type"`
	Name            string                        `json:"name"`
	EffectiveValues json.RawMessage               `json:"effective_values"`
	ValueMeta       map[string]provider.ValueMeta `json:"value_meta"`
	CreatedAt       time.Time                     `json:"created_at"`
	UpdatedAt       time.Time                     `json:"updated_at"`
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
	var decodedValues map[string]any
	s.Require().NoError(json.Unmarshal(values, &decodedValues))
	p := provider.Provider{
		Name:   name,
		Values: decodedValues,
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

func (s *ProviderAPISuite) TestProviderUsesDefaultsAndLocalOverrides() {
	typeID := s.createProviderType(provider.ProviderType{
		Name: "defaulted", Link: "hashicorp/aws", Version: "5.0.0",
		Schema: provider.ProviderSchema{Provider: json.RawMessage(`{
			"type":"object",
			"properties":{
				"region":{"type":"string"},
				"account":{"type":"string"},
				"token":{"type":"string","x-secret":true}
			},
			"required":["region","account"]
		}`)},
		DefaultValues: map[string]any{"region": "eu-central-1", "token": "default"},
	})
	create := func(name, values string) int64 {
		resp := s.http.postJSON(fmt.Sprintf("/api/infras/%d/providers", s.infraID), providerCreateRequest{
			Name: name, ProviderTypeID: typeID, Values: json.RawMessage(values),
		})
		defer resp.Body.Close()
		s.Require().Equal(http.StatusCreated, resp.StatusCode)
		var created providerCreateResponse
		s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
		return created.ID
	}
	inheriting := create("inheriting", `{"account":"first"}`)
	overriding := create("overriding", `{"account":"second","region":"us-east-1"}`)

	resp := s.http.patchJSON(
		fmt.Sprintf("/api/providertypes/%d", typeID),
		json.RawMessage(`{"default_values":{"region":"eu-west-1"}}`),
	)
	defer resp.Body.Close()
	s.Require().Equal(http.StatusOK, resp.StatusCode)
	got := s.fetchProvider(inheriting)
	s.JSONEq(`{"account":"first","region":"eu-west-1"}`, string(got.EffectiveValues))
	s.Equal(map[string]provider.ValueMeta{
		"/region": {Source: provider.ProviderTypeValueSource},
		"/token":  {Secret: true, Source: provider.ProviderTypeValueSource},
	}, got.ValueMeta)
	got = s.fetchProvider(overriding)
	s.JSONEq(`{"account":"second","region":"us-east-1"}`, string(got.EffectiveValues))
	s.Equal(map[string]provider.ValueMeta{
		"/token": {Secret: true, Source: provider.ProviderTypeValueSource},
	}, got.ValueMeta)
}

func (s *ProviderAPISuite) TestCreateProviderRejectsNonObjectValues() {
	resp := s.http.postJSON(
		fmt.Sprintf("/api/infras/%d/providers", s.infraID),
		json.RawMessage(fmt.Sprintf(`{"name":"aws","provider_type":%d,"values":[]}`, s.providerTypeID)),
	)
	defer resp.Body.Close()
	s.Equal(http.StatusBadRequest, resp.StatusCode)
}
