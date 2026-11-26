//go:build integration

package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	domaininfra "github.com/amyasnikov/ibf/internal/domain/infra"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/infra/db"
	"github.com/amyasnikov/ibf/tests/integration/helpers"
)

type InfraAPISuite struct {
	helpers.APISuite
	http   httpHelpers
	teamID int64
}

func (s *InfraAPISuite) SetupTest() {
	s.TruncateTables("infra_scopes", "infras", "teams")
	s.teamID = s.createTeam()
	s.http = newHTTPHelpers(&s.Suite, s.BaseURL)
}

func (s *InfraAPISuite) TestCreateInfraValidationFailed() {
	body := infraCreateRequest{
		TeamID:      s.teamID,
		Name:        strings.Repeat("n", 256),
		Description: "desc",
		Executable:  "/usr/bin/terraform",
		Type:        "terraform",
		DedupLength: 3,
	}
	resp := s.http.postJSON("/api/infras", body)
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertError(resp, "validation")
}

func (s *InfraAPISuite) TestCreateInfraDuplicateError() {
	ctx := context.Background()
	_ = s.createInfraViaRepo(ctx, "core", "Core infra")

	body := infraCreateRequest{
		TeamID:      s.teamID,
		Name:        "core",
		Description: "Different",
		Executable:  "/usr/bin/terraform",
		Type:        "terraform",
		DedupLength: 3,
	}
	resp := s.http.postJSON("/api/infras", body)
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertError(resp, "validation")
}

func (s *InfraAPISuite) TestCreateInfraHappyPath() {
	body := infraCreateRequest{
		TeamID:      s.teamID,
		Name:        "core",
		Description: "Core infra",
		Executable:  "/usr/bin/terraform",
		Type:        "terraform",
		DedupLength: 3,
	}
	resp := s.http.postJSON("/api/infras", body)
	defer resp.Body.Close()

	s.Equal(http.StatusCreated, resp.StatusCode)

	var got infraCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	s.NotZero(got.ID)
	s.Equal("core", got.Name)
}

func (s *InfraAPISuite) TestCreateInfraWithoutDescriptionDefaultsToEmpty() {
	body := map[string]any{
		"team":         s.teamID,
		"name":         "core-no-desc",
		"executable":   "/usr/bin/terraform",
		"type":         "terraform",
		"dedup_length": 3,
	}
	resp := s.http.postJSON("/api/infras", body)
	defer resp.Body.Close()

	s.Equal(http.StatusCreated, resp.StatusCode)

	var created infraCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
	s.NotZero(created.ID)

	got := s.fetchInfra(created.ID)
	s.Equal("core-no-desc", got.Name)
	s.Equal("", got.Description)
	s.Equal("/usr/bin/terraform", got.Executable)
}

func (s *InfraAPISuite) TestGetInfraByIDIncludesEmptyDescriptionKey() {
	ctx := context.Background()
	id := s.createInfraViaRepo(ctx, "core-empty-desc", "")

	resp := s.http.get(fmt.Sprintf("/api/infras/%d", id))
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var payload map[string]any
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&payload))
	description, exists := payload["description"]
	s.True(exists)
	s.Equal("", description)
}

func (s *InfraAPISuite) TestGetInfraByID() {
	ctx := context.Background()
	id := s.createInfraViaRepo(ctx, "core", "Core infra")

	got := s.fetchInfra(id)
	s.Equal("core", got.Name)
	s.Equal("Core infra", got.Description)
	s.Equal("/usr/bin/terraform", got.Executable)
	s.Equal(s.teamID, got.Team.ID)
	s.Equal("TST", got.Team.Name)
	s.Equal("terraform", got.Type)
	s.Equal(3, got.DedupLength)
}

func (s *InfraAPISuite) TestUpdateInfraValidationFailed() {
	ctx := context.Background()
	id := s.createInfraViaRepo(ctx, "core", "Core infra")

	body := infraUpdateRequest{}
	resp := s.http.patchJSON(fmt.Sprintf("/api/infras/%d", id), body)
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertError(resp, "validation")
}

func (s *InfraAPISuite) TestUpdateInfraHappyPath() {
	ctx := context.Background()
	id := s.createInfraViaRepo(ctx, "core", "Core infra")

	newName := "core-updated"
	newDescription := "Updated description"
	newExecutable := "/opt/bin/terraform"
	newDedupLength := 4
	newType := "terraform"
	body := infraUpdateRequest{
		Name:        &newName,
		Description: &newDescription,
		Executable:  &newExecutable,
		Type:        &newType,
		DedupLength: &newDedupLength,
	}
	resp := s.http.patchJSON(fmt.Sprintf("/api/infras/%d", id), body)
	defer resp.Body.Close()

	s.Equal(http.StatusOK, resp.StatusCode)

	got := s.fetchInfra(id)
	s.Equal("core-updated", got.Name)
	s.Equal("Updated description", got.Description)
	s.Equal("/opt/bin/terraform", got.Executable)
	s.Equal("terraform", got.Type)
	s.Equal(4, got.DedupLength)
	s.Equal(s.teamID, got.Team.ID)
}

func (s *InfraAPISuite) TestUpdateInfraSameValuesRejected() {
	ctx := context.Background()
	id := s.createInfraViaRepo(ctx, "core", "Core infra")
	before := s.fetchInfra(id)

	body := infraUpdateRequest{
		TeamID:      &s.teamID,
		Name:        &before.Name,
		Description: &before.Description,
		Executable:  &before.Executable,
		Type:        &before.Type,
		DedupLength: &before.DedupLength,
	}
	resp := s.http.patchJSON(fmt.Sprintf("/api/infras/%d", id), body)
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertError(resp, "validation")

	after := s.fetchInfra(id)
	s.Equal(before.UpdatedAt, after.UpdatedAt)
}

func (s *InfraAPISuite) TestCreateInfraUnsupportedType() {
	body := infraCreateRequest{
		TeamID:      s.teamID,
		Name:        "core",
		Description: "Core infra",
		Executable:  "/usr/bin/terraform",
		Type:        "pulumi",
		DedupLength: 3,
	}
	resp := s.http.postJSON("/api/infras", body)
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertError(resp, "validation")
}

func (s *InfraAPISuite) TestOpenTofuInfraLifecycleAndFilter() {
	body := infraCreateRequest{
		TeamID:      s.teamID,
		Name:        "core-tofu",
		Description: "OpenTofu infra",
		Executable:  "/usr/bin/tofu",
		Type:        "opentofu",
		DedupLength: 3,
	}
	resp := s.http.postJSON("/api/infras", body)
	defer resp.Body.Close()
	s.Equal(http.StatusCreated, resp.StatusCode)

	var created infraCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
	got := s.fetchInfra(created.ID)
	s.Equal("opentofu", got.Type)
	s.Equal("/usr/bin/tofu", got.Executable)

	filtered := s.fetchInfrasQuery(url.Values{"type": {"opentofu"}, "page": {"1"}, "size": {"10"}})
	s.Equal(1, filtered.Total)
	s.Require().Len(filtered.Items, 1)
	s.Equal("core-tofu", filtered.Items[0].Name)
	s.Equal("opentofu", filtered.Items[0].Type)

	newName := "core-tofu-updated"
	newExecutable := "/opt/bin/tofu"
	updateResp := s.http.patchJSON(fmt.Sprintf("/api/infras/%d", created.ID), infraUpdateRequest{
		Name: &newName, Executable: &newExecutable,
	})
	defer updateResp.Body.Close()
	s.Equal(http.StatusOK, updateResp.StatusCode)

	updated := s.fetchInfra(created.ID)
	s.Equal(newName, updated.Name)
	s.Equal(newExecutable, updated.Executable)
	s.Equal("opentofu", updated.Type)
}

func (s *InfraAPISuite) TestUpdateInfraRejectsTypeChange() {
	for _, tc := range []struct {
		name     string
		from     domaininfra.InfraType
		fromPath string
		to       domaininfra.InfraType
	}{
		{
			name: "terraform to opentofu", from: domaininfra.InfraTypeTerraform,
			fromPath: "/usr/bin/terraform", to: domaininfra.InfraTypeOpenTofu,
		},
		{
			name: "opentofu to terraform", from: domaininfra.InfraTypeOpenTofu,
			fromPath: "/usr/bin/tofu", to: domaininfra.InfraTypeTerraform,
		},
	} {
		s.Run(tc.name, func() {
			id := s.createInfraForTeamWithType(
				context.Background(), s.teamID, "immutable-"+string(tc.from), "Immutable infra", tc.from, tc.fromPath,
			)
			before := s.fetchInfra(id)
			newName := "must-not-persist"
			newType := string(tc.to)
			resp := s.http.patchJSON(fmt.Sprintf("/api/infras/%d", id), infraUpdateRequest{
				Name: &newName, Type: &newType,
			})
			defer resp.Body.Close()
			s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)

			var errResp errorResponse
			s.Require().NoError(json.NewDecoder(resp.Body).Decode(&errResp))
			s.Equal("validation", errResp.Category)
			s.Require().Len(errResp.Extra.FieldErrors, 1)
			s.Equal("type", errResp.Extra.FieldErrors[0].FieldName)

			after := s.fetchInfra(id)
			s.Equal(before, after)
		})
	}
}

func (s *InfraAPISuite) TestDeleteInfraValidationFailed() {
	resp := s.http.delete("/api/infras/0")
	defer resp.Body.Close()

	s.Equal(http.StatusBadRequest, resp.StatusCode)
	s.assertError(resp, "malformed")
}

func (s *InfraAPISuite) TestDeleteInfraHappyPath() {
	ctx := context.Background()
	id := s.createInfraViaRepo(ctx, "core", "Core infra")

	resp := s.http.delete(fmt.Sprintf("/api/infras/%d", id))
	defer resp.Body.Close()
	s.Equal(http.StatusNoContent, resp.StatusCode)

	check := s.http.get(fmt.Sprintf("/api/infras/%d", id))
	defer check.Body.Close()
	s.Equal(http.StatusNotFound, check.StatusCode)
}

func (s *InfraAPISuite) TestListInfrasPagination() {
	ctx := context.Background()
	_ = s.createInfraViaRepo(ctx, "core", "Core infra")
	_ = s.createInfraViaRepo(ctx, "edge", "Edge infra")
	_ = s.createInfraViaRepo(ctx, "dc1", "Datacenter 1")
	_ = s.createInfraViaRepo(ctx, "dc2", "Datacenter 2")

	firstPage := s.fetchInfrasPage(1, 2)
	secondPage := s.fetchInfrasPage(2, 2)

	s.False(firstPage.LastPage)
	s.Equal(4, firstPage.Total)
	s.Len(firstPage.Items, 2)

	s.True(secondPage.LastPage)
	s.Equal(4, secondPage.Total)
	s.Len(secondPage.Items, 2)
	for _, item := range append(firstPage.Items, secondPage.Items...) {
		s.Equal("terraform", item.Type)
		s.Equal(3, item.DedupLength)
	}

	s.assertDistinctInfraPages(firstPage.Items, secondPage.Items)
}

func (s *InfraAPISuite) TestListInfrasSearchByName() {
	ctx := context.Background()
	_ = s.createInfraViaRepo(ctx, "core-stack", "Core")
	_ = s.createInfraViaRepo(ctx, "edge-net", "Edge")

	got := s.fetchInfrasQuery(url.Values{"q": {"core"}, "page": {"1"}, "size": {"10"}})
	s.Equal(1, got.Total)
	s.Require().Len(got.Items, 1)
	s.Equal("core-stack", got.Items[0].Name)
}

func (s *InfraAPISuite) TestListInfrasMine() {
	ctx := context.Background()
	secondTeamID := s.createTeamNamed("TWO", "Second Team")
	unrelatedTeamID := s.createTeamNamed("OUT", "Unrelated Team")
	s.addUserToTeam(1, s.teamID)
	s.addUserToTeam(1, secondTeamID)

	s.createInfraForTeam(ctx, s.teamID, "alpha", "Alpha infra")
	s.createInfraForTeam(ctx, secondTeamID, "beta", "Beta infra")
	s.createInfraForTeam(ctx, unrelatedTeamID, "gamma", "Gamma infra")

	got := s.fetchInfrasQuery(url.Values{"mine": {"true"}, "page": {"1"}, "size": {"10"}})
	s.Equal(2, got.Total)
	s.Require().Len(got.Items, 2)
	s.ElementsMatch([]string{"alpha", "beta"}, []string{got.Items[0].Name, got.Items[1].Name})

	filtered := s.fetchInfrasQuery(url.Values{"mine": {"true"}, "name": {"alpha"}})
	s.Equal(1, filtered.Total)
	s.Require().Len(filtered.Items, 1)
	s.Equal("alpha", filtered.Items[0].Name)

	unfiltered := s.fetchInfrasQuery(url.Values{"mine": {"false"}})
	s.Equal(3, unfiltered.Total)
}

func (s *InfraAPISuite) TestListInfrasMineRejectsInvalidBoolean() {
	resp := s.http.get("/api/infras?mine=invalid")
	defer resp.Body.Close()
	s.Equal(http.StatusBadRequest, resp.StatusCode)
	s.assertError(resp, "malformed")
}

func (s *InfraAPISuite) TestListAndDetailIncludeScopeCount() {
	ctx := context.Background()
	infraID := s.createInfraViaRepo(ctx, "core", "Core infra")
	s.insertInfraScope(ctx, infraID, "prod", "prd")
	s.insertInfraScope(ctx, infraID, "dev", "dev")

	list := s.fetchInfrasPage(1, 10)
	s.Require().Len(list.Items, 1)
	s.Equal(2, list.Items[0].ScopeCount)

	detail := s.fetchInfra(infraID)
	s.Equal(2, detail.ScopeCount)
}

func (s *InfraAPISuite) TestListInfrasOmitsDescriptionAndKeepsExecutable() {
	ctx := context.Background()
	description := strings.Repeat("x", 5000)
	_ = s.createInfraViaRepo(ctx, "core", description)

	resp := s.http.get("/api/infras?page=1&size=10")
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var payload map[string]any
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&payload))
	items, ok := payload["items"].([]any)
	s.Require().True(ok)
	s.Require().NotEmpty(items)

	first, ok := items[0].(map[string]any)
	s.Require().True(ok)
	_, hasDescription := first["description"]
	s.False(hasDescription)
	s.Equal("/usr/bin/terraform", first["executable"])
}

type infraCreateRequest struct {
	TeamID      int64  `json:"team"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Executable  string `json:"executable"`
	Type        string `json:"type"`
	DedupLength int    `json:"dedup_length"`
}

type infraUpdateRequest struct {
	TeamID      *int64  `json:"team,omitempty"`
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	Executable  *string `json:"executable,omitempty"`
	Type        *string `json:"type,omitempty"`
	DedupLength *int    `json:"dedup_length,omitempty"`
}

type infraCreateResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type infraResponse struct {
	ID          int64     `json:"id"`
	Team        jsonLink  `json:"team"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Executable  string    `json:"executable"`
	Type        string    `json:"type"`
	DedupLength int       `json:"dedup_length"`
	ScopeCount  int       `json:"scope_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type infraListResponse struct {
	ID          int64     `json:"id"`
	Team        jsonLink  `json:"team"`
	Name        string    `json:"name"`
	Type        string    `json:"type"`
	DedupLength int       `json:"dedup_length"`
	ScopeCount  int       `json:"scope_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (s *InfraAPISuite) fetchInfra(id int64) infraResponse {
	resp := s.http.get(fmt.Sprintf("/api/infras/%d", id))
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var got infraResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *InfraAPISuite) fetchInfrasPage(page, size int) listResponse[infraListResponse] {
	resp := s.http.get(fmt.Sprintf("/api/infras?page=%d&size=%d", page, size))
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var got listResponse[infraListResponse]
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *InfraAPISuite) fetchInfrasQuery(q url.Values) listResponse[infraListResponse] {
	resp := s.http.get("/api/infras?" + q.Encode())
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var got listResponse[infraListResponse]
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *InfraAPISuite) assertDistinctInfraPages(first []infraListResponse, second []infraListResponse) {
	seen := make(map[int64]struct{}, len(first))
	for _, item := range first {
		seen[item.ID] = struct{}{}
	}
	for _, item := range second {
		_, ok := seen[item.ID]
		s.Require().False(ok)
	}
}

func (s *InfraAPISuite) assertError(resp *http.Response, expected string) {
	var errResp errorResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&errResp))
	s.Equal(expected, errResp.Category)
}

func (s *InfraAPISuite) insertInfraScope(
	ctx context.Context,
	infraID int64,
	name string,
	deduplicator string,
) {
	_, err := s.Pool.Exec(
		ctx,
		`INSERT INTO infra_scopes (infra_id, name, deduplicator) VALUES ($1, $2, $3)`,
		infraID,
		name,
		deduplicator,
	)
	s.Require().NoError(err)
}

func (s *InfraAPISuite) createInfraViaRepo(
	ctx context.Context,
	name string,
	description string,
) int64 {
	return s.createInfraForTeam(ctx, s.teamID, name, description)
}

func (s *InfraAPISuite) createInfraForTeam(
	ctx context.Context,
	teamID int64,
	name string,
	description string,
) int64 {
	return s.createInfraForTeamWithType(
		ctx, teamID, name, description, domaininfra.InfraTypeTerraform, "/usr/bin/terraform",
	)
}

func (s *InfraAPISuite) createInfraForTeamWithType(
	ctx context.Context,
	teamID int64,
	name string,
	description string,
	infraType domaininfra.InfraType,
	executable string,
) int64 {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	created, err := uow.InfraRepo().Create(ctx, domaininfra.Infra{
		Team:        meta.Link{ID: teamID},
		Name:        name,
		Description: description,
		Executable:  executable,
		Type:        infraType,
		DedupLength: 3,
	})
	s.Require().NoError(err)
	return created.Obj.ID
}

func (s *InfraAPISuite) createTeam() int64 {
	return s.createTeamNamed("TST", "Test Team")
}

func (s *InfraAPISuite) createTeamNamed(shortName, fullName string) int64 {
	row := s.Pool.QueryRow(
		s.Ctx,
		"INSERT INTO teams (short_name, full_name, allow_create_infra) VALUES ($1, $2, true) RETURNING id",
		shortName,
		fullName,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *InfraAPISuite) addUserToTeam(userID, teamID int64) {
	_, err := s.Pool.Exec(s.Ctx, "INSERT INTO team_users (user_id, team_id) VALUES ($1, $2)", userID, teamID)
	s.Require().NoError(err)
}

func TestInfraAPISuite(t *testing.T) {
	suite.Run(t, new(InfraAPISuite))
}

func (s *InfraAPISuite) TestCreateInfraSuperuserWithTeamCreationDisabled() {
	_, err := s.Pool.Exec(s.Ctx, "UPDATE teams SET allow_create_infra = false WHERE id = $1", s.teamID)
	s.Require().NoError(err)
	resp := s.http.postJSON("/api/infras", infraCreateRequest{
		TeamID: s.teamID, Name: "core", Executable: "/usr/bin/terraform", Type: "terraform", DedupLength: 3,
	})
	defer resp.Body.Close()
	s.Equal(http.StatusCreated, resp.StatusCode)
	var count int
	s.Require().NoError(s.Pool.QueryRow(s.Ctx, "SELECT count(*) FROM infras").Scan(&count))
	s.Equal(1, count)
}
