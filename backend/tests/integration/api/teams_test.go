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

	"github.com/amyasnikov/infrabuf/internal/domain/team"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/infra/db"
	"github.com/amyasnikov/infrabuf/tests/integration/helpers"
)

type TeamAPISuite struct {
	helpers.APISuite
	http httpHelpers
}

func (s *TeamAPISuite) SetupTest() {
	s.TruncateTables("team_users", "teams", "users")
	s.EnsureMockAuthUser()
	s.http = newHTTPHelpers(&s.Suite, s.BaseURL)
}

func (s *TeamAPISuite) TestCreateTeamValidationFailed() {
	body := teamCreateRequest{
		ShortName: "1invalid",
		FullName:  "Some Team",
	}
	resp := s.http.postJSON("/api/v1/teams", body)
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertError(resp, "validation")
}

func (s *TeamAPISuite) TestCreateTeamDuplicateError() {
	ctx := context.Background()
	_ = s.createTeamViaRepo(ctx, "ALPHA", "Alpha Team")

	body := teamCreateRequest{
		ShortName: "ALPHA",
		FullName:  "Different Name",
	}
	resp := s.http.postJSON("/api/v1/teams", body)
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertError(resp, "validation")
}

func (s *TeamAPISuite) TestCreateTeamHappyPath() {
	body := teamCreateRequest{
		ShortName: "PLAT",
		FullName:  "Platform Engineering",
	}
	resp := s.http.postJSON("/api/v1/teams", body)
	defer resp.Body.Close()

	s.Equal(http.StatusCreated, resp.StatusCode)

	var got teamCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	s.NotZero(got.ID)
	s.Equal("PLAT", got.ShortName)
	s.False(s.fetchTeam(got.ID).AllowCreateInfra)
}

func (s *TeamAPISuite) TestGetTeamByID() {
	ctx := context.Background()
	id := s.createTeamViaRepo(ctx, "PLAT", "Platform Engineering")

	got := s.fetchTeam(id)
	s.Equal("PLAT", got.ShortName)
	s.Equal("Platform Engineering", got.FullName)
}

func (s *TeamAPISuite) TestUpdateTeamValidationFailed() {
	ctx := context.Background()
	id := s.createTeamViaRepo(ctx, "ALPHA", "Alpha Team")

	body := teamUpdateRequest{}
	resp := s.http.patchJSON(fmt.Sprintf("/api/v1/teams/%d", id), body)
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertError(resp, "validation")
}

func (s *TeamAPISuite) TestUpdateTeamDuplicateError() {
	ctx := context.Background()
	firstID := s.createTeamViaRepo(ctx, "ALPHA", "Alpha Team")
	_ = s.createTeamViaRepo(ctx, "BETA", "Beta Team")

	body := teamUpdateRequest{
		ShortName: strPtr("BETA"),
	}
	resp := s.http.patchJSON(fmt.Sprintf("/api/v1/teams/%d", firstID), body)
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertError(resp, "validation")
}

func (s *TeamAPISuite) TestUpdateTeamHappyPath() {
	ctx := context.Background()
	id := s.createTeamViaRepo(ctx, "ALPHA", "Alpha Team")

	newFullName := "Updated Alpha Team"
	body := teamUpdateRequest{
		FullName: &newFullName,
	}
	resp := s.http.patchJSON(fmt.Sprintf("/api/v1/teams/%d", id), body)
	defer resp.Body.Close()

	s.Equal(http.StatusOK, resp.StatusCode)

	got := s.fetchTeam(id)
	s.Equal("Updated Alpha Team", got.FullName)
}

func (s *TeamAPISuite) TestDeleteTeamValidationFailed() {
	resp := s.http.delete("/api/v1/teams/0")
	defer resp.Body.Close()

	s.Equal(http.StatusBadRequest, resp.StatusCode)
	s.assertError(resp, "malformed")
}

func (s *TeamAPISuite) TestDeleteTeamHappyPath() {
	ctx := context.Background()
	id := s.createTeamViaRepo(ctx, "ALPHA", "Alpha Team")

	resp := s.http.delete(fmt.Sprintf("/api/v1/teams/%d", id))
	defer resp.Body.Close()
	s.Equal(http.StatusNoContent, resp.StatusCode)

	check := s.http.get(fmt.Sprintf("/api/v1/teams/%d", id))
	defer check.Body.Close()
	s.Equal(http.StatusNotFound, check.StatusCode)
}

func (s *TeamAPISuite) TestListTeamsPagination() {
	ctx := context.Background()
	_ = s.createTeamViaRepo(ctx, "ALPHA", "Alpha Team")
	_ = s.createTeamViaRepo(ctx, "BETA", "Beta Team")
	_ = s.createTeamViaRepo(ctx, "GAMMA", "Gamma Team")
	_ = s.createTeamViaRepo(ctx, "DELTA", "Delta Team")

	firstPage := s.fetchTeamsPage(1, 2)
	secondPage := s.fetchTeamsPage(2, 2)

	s.False(firstPage.LastPage)
	s.Equal(4, firstPage.Total)
	s.Len(firstPage.Items, 2)

	s.True(secondPage.LastPage)
	s.Equal(4, secondPage.Total)
	s.Len(secondPage.Items, 2)

	s.assertDistinctTeamPages(firstPage.Items, secondPage.Items)
}

func (s *TeamAPISuite) TestListTeamsSortByShortName() {
	ctx := context.Background()
	_ = s.createTeamViaRepo(ctx, "ZETA", "Zeta Team")
	_ = s.createTeamViaRepo(ctx, "ALPHA", "Alpha Team")
	_ = s.createTeamViaRepo(ctx, "MIKE", "Mike Team")

	got := s.fetchTeamsQuery(url.Values{"sort": {"short_name"}, "page": {"1"}, "size": {"10"}})
	s.Equal(3, got.Total)
	s.Require().Len(got.Items, 3)
	s.Equal("ALPHA", got.Items[0].ShortName)
	s.Equal("MIKE", got.Items[1].ShortName)
	s.Equal("ZETA", got.Items[2].ShortName)
}

func (s *TeamAPISuite) TestListTeamsSearchByShortName() {
	ctx := context.Background()
	_ = s.createTeamViaRepo(ctx, "ALPHA", "Alpha Team")
	_ = s.createTeamViaRepo(ctx, "BETA", "Beta Team")

	got := s.fetchTeamsQuery(url.Values{"q": {"ET"}, "page": {"1"}, "size": {"10"}})
	s.Equal(1, got.Total)
	s.Require().Len(got.Items, 1)
	s.Equal("BETA", got.Items[0].ShortName)
}

func (s *TeamAPISuite) TestAddMembersUsesUsersField() {
	ctx := context.Background()
	teamID := s.createTeamViaRepo(ctx, "ALPHA", "Alpha Team")
	userID := s.createUserViaSQL("alice")

	resp := s.http.postJSON(fmt.Sprintf("/api/v1/teams/%d/members", teamID), map[string]any{
		"users": []int64{userID},
	})
	defer resp.Body.Close()

	s.Equal(http.StatusOK, resp.StatusCode)
	s.Equal(1, s.countTeamUsers(teamID))
}

func (s *TeamAPISuite) TestRemoveMembersUsesUsersField() {
	ctx := context.Background()
	teamID := s.createTeamViaRepo(ctx, "ALPHA", "Alpha Team")
	userID := s.createUserViaSQL("alice")
	s.addTeamUserViaSQL(teamID, userID)

	resp := s.http.deleteJSON(fmt.Sprintf("/api/v1/teams/%d/members", teamID), map[string]any{
		"users": []int64{userID},
	})
	defer resp.Body.Close()

	s.Equal(http.StatusNoContent, resp.StatusCode)
	s.Equal(0, s.countTeamUsers(teamID))
}

type teamCreateRequest struct {
	AllowCreateInfra bool   `json:"allow_create_infra"`
	ShortName        string `json:"short_name"`
	FullName         string `json:"full_name"`
}

type teamUpdateRequest struct {
	AllowCreateInfra *bool   `json:"allow_create_infra,omitempty"`
	ShortName        *string `json:"short_name,omitempty"`
	FullName         *string `json:"full_name,omitempty"`
}

type teamCreateResponse struct {
	ID        int64  `json:"id"`
	ShortName string `json:"short_name"`
}

type teamResponse struct {
	AllowCreateInfra bool      `json:"allow_create_infra"`
	ID               int64     `json:"id"`
	ShortName        string    `json:"short_name"`
	FullName         string    `json:"full_name"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func (s *TeamAPISuite) fetchTeam(id int64) teamResponse {
	resp := s.http.get(fmt.Sprintf("/api/v1/teams/%d", id))
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var got teamResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *TeamAPISuite) fetchTeamsPage(page, size int) listResponse[teamResponse] {
	resp := s.http.get(fmt.Sprintf("/api/v1/teams?page=%d&size=%d", page, size))
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var got listResponse[teamResponse]
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *TeamAPISuite) fetchTeamsQuery(q url.Values) listResponse[teamResponse] {
	path := "/api/v1/teams?" + q.Encode()
	resp := s.http.get(path)
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var got listResponse[teamResponse]
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *TeamAPISuite) assertDistinctTeamPages(
	first []teamResponse,
	second []teamResponse,
) {
	seen := make(map[int64]struct{}, len(first))
	for _, item := range first {
		seen[item.ID] = struct{}{}
	}
	for _, item := range second {
		_, ok := seen[item.ID]
		s.Require().False(ok)
	}
}

func (s *TeamAPISuite) assertError(resp *http.Response, expected string) {
	var errResp errorResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&errResp))
	s.Equal(expected, errResp.Category)
}

func (s *TeamAPISuite) createTeamViaRepo(ctx context.Context, shortName, fullName string) int64 {
	t := team.Team{
		ShortName:      shortName,
		FullName:       fullName,
		IdentitySource: user.IdentitySourceLocal,
	}
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	created, err := uow.TeamRepo().Create(ctx, t)
	s.Require().NoError(err)
	return created.Obj.ID
}

func (s *TeamAPISuite) createUserViaSQL(username string) int64 {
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

func (s *TeamAPISuite) addTeamUserViaSQL(teamID, userID int64) {
	_, err := s.Pool.Exec(
		s.Ctx,
		"INSERT INTO team_users (team_id, user_id) VALUES ($1, $2)",
		teamID,
		userID,
	)
	s.Require().NoError(err)
}

func (s *TeamAPISuite) countTeamUsers(teamID int64) int {
	row := s.Pool.QueryRow(s.Ctx, "SELECT count(*) FROM team_users WHERE team_id = $1", teamID)
	var count int
	s.Require().NoError(row.Scan(&count))
	return count
}

func strPtr(value string) *string {
	return &value
}

func TestTeamAPISuite(t *testing.T) {
	suite.Run(t, new(TeamAPISuite))
}

func (s *TeamAPISuite) TestAllowCreateInfraCRUD() {
	resp := s.http.postJSON("/api/v1/teams", teamCreateRequest{
		ShortName: "PLAT", FullName: "Platform", AllowCreateInfra: true,
	})
	defer resp.Body.Close()
	s.Require().Equal(http.StatusCreated, resp.StatusCode)
	var created teamCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
	s.True(s.fetchTeam(created.ID).AllowCreateInfra)
	listed := s.fetchTeamsPage(1, 10)
	s.Require().Len(listed.Items, 1)
	s.True(listed.Items[0].AllowCreateInfra)

	unchanged := s.http.patchJSON(fmt.Sprintf("/api/v1/teams/%d", created.ID), teamUpdateRequest{
		FullName: strPtr("Updated Platform"),
	})
	unchanged.Body.Close()
	s.Require().Equal(http.StatusOK, unchanged.StatusCode)
	s.True(s.fetchTeam(created.ID).AllowCreateInfra)

	for _, allowed := range []bool{false, true} {
		updated := s.http.patchJSON(fmt.Sprintf("/api/v1/teams/%d", created.ID), teamUpdateRequest{
			AllowCreateInfra: &allowed,
		})
		updated.Body.Close()
		s.Require().Equal(http.StatusOK, updated.StatusCode)
		got := s.fetchTeam(created.ID)
		s.Equal(allowed, got.AllowCreateInfra)
		s.Equal("Updated Platform", got.FullName)
	}
}
