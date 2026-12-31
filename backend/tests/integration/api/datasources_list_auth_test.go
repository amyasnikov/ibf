//go:build integration

package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/ibf/internal/domain/datasource"
	domaininfra "github.com/amyasnikov/ibf/internal/domain/infra"
	"github.com/amyasnikov/ibf/tests/integration/helpers"
)

type DataSourceListAuthAPISuite struct {
	helpers.AuthAPISuite
	teamAID   int64
	teamBID   int64
	teamCID   int64
	aDS       int64
	aLocalDS  int64
	bDS       int64
	cSharedDS int64
	cHiddenDS int64
}

func (s *DataSourceListAuthAPISuite) SetupTest() {
	s.TruncateTables(
		"dynamic_relations",
		"blocks",
		"block_templates",
		"infra_data_sources",
		"data_files",
		"data_sources",
		"infra_scopes",
		"infras",
		"team_users",
		"teams",
		"sessions",
		"users",
	)

	s.teamAID = s.createTeam("TEAMA", "Team A")
	s.teamBID = s.createTeam("TEAMB", "Team B")
	s.teamCID = s.createTeam("TEAMC", "Team C")

	ownerAID := s.CreateUser(s.Ctx, "ownera", "ownera@example.com", "password123", false)
	consumerID := s.CreateUser(s.Ctx, "consumer", "consumer@example.com", "password123", false)
	multiID := s.CreateUser(s.Ctx, "multi", "multi@example.com", "password123", false)
	s.CreateUser(s.Ctx, "root", "root@example.com", "password123", true)
	rootAID := s.CreateUser(s.Ctx, "roota", "roota@example.com", "password123", true)

	s.addUserToTeam(ownerAID, s.teamAID)
	s.addUserToTeam(consumerID, s.teamBID)
	s.addUserToTeam(multiID, s.teamAID)
	s.addUserToTeam(multiID, s.teamBID)
	s.addUserToTeam(rootAID, s.teamAID)

	infraAID := s.createInfra(s.teamAID, "infra-a")
	s.aDS = s.createDataSource(s.teamAID, "a-modules")
	s.aLocalDS = s.createDataSource(s.teamAID, "a-local")
	s.bDS = s.createDataSource(s.teamBID, "b-local")
	infraCID := s.createInfra(s.teamCID, "infra-c")
	s.cSharedDS = s.createDataSource(s.teamCID, "c-shared")
	s.cHiddenDS = s.createDataSource(s.teamCID, "c-hidden")

	s.linkDataSourceToInfra(infraAID, s.aDS)
	s.linkDataSourceToInfra(infraCID, s.cSharedDS)
	s.createScopeForTeam(infraCID, "prod", "prd", s.teamBID)
	s.createScopeForTeam(infraCID, "stage", "stg", s.teamBID)
}

func (s *DataSourceListAuthAPISuite) TestDefaultListReturnsReadableSources() {
	cases := []struct {
		user  string
		names []string
	}{
		{"ownera", []string{"a-modules", "a-local"}},
		{"consumer", []string{"b-local", "c-shared"}},
		{"multi", []string{"a-modules", "a-local", "b-local", "c-shared"}},
		{"root", []string{"a-modules", "a-local", "b-local", "c-shared", "c-hidden"}},
	}
	for _, tc := range cases {
		s.Run(tc.user, func() {
			got := s.listAs(tc.user, nil)
			s.Equal(len(tc.names), got.Total)
			s.ElementsMatch(tc.names, sourceNames(got))
		})
	}
}

func (s *DataSourceListAuthAPISuite) TestMineFilter() {
	cases := []struct {
		user  string
		names []string
	}{
		{"ownera", []string{"a-modules", "a-local"}},
		{"consumer", []string{"b-local"}},
		{"multi", []string{"a-modules", "a-local", "b-local"}},
		{"root", []string{}},
		{"roota", []string{"a-modules", "a-local"}},
	}
	for _, tc := range cases {
		s.Run(tc.user, func() {
			got := s.listAs(tc.user, url.Values{"mine": {"true"}})
			s.Equal(len(tc.names), got.Total)
			s.ElementsMatch(tc.names, sourceNames(got))
		})
	}

	unfiltered := s.listAs("consumer", url.Values{"mine": {"false"}})
	s.Equal(2, unfiltered.Total)

	resp := s.GetWithClient(s.LoginAs("consumer", "password123"), "/api/datasources?mine=invalid")
	defer resp.Body.Close()
	s.Equal(http.StatusBadRequest, resp.StatusCode)
}

func (s *DataSourceListAuthAPISuite) TestTeamFilter() {
	cases := []struct {
		name  string
		user  string
		query url.Values
		names []string
	}{
		{
			"consumer shared from non-member team",
			"consumer",
			url.Values{"team": {fmt.Sprint(s.teamCID)}},
			[]string{"c-shared"},
		},
		{
			"consumer non-member team without shares",
			"consumer",
			url.Values{"team": {fmt.Sprint(s.teamAID)}},
			[]string{},
		},
		{"consumer own team", "consumer", url.Values{"team": {fmt.Sprint(s.teamBID)}}, []string{"b-local"}},
		{
			"consumer team with mine",
			"consumer",
			url.Values{"team": {fmt.Sprint(s.teamCID)}, "mine": {"true"}},
			[]string{},
		},
		{
			"superuser team without mine",
			"root",
			url.Values{"team": {fmt.Sprint(s.teamAID)}},
			[]string{"a-modules", "a-local"},
		},
		{"superuser team with mine", "root", url.Values{"team": {fmt.Sprint(s.teamAID)}, "mine": {"true"}}, []string{}},
	}
	for _, tc := range cases {
		s.Run(tc.name, func() {
			got := s.listAs(tc.user, tc.query)
			s.Equal(len(tc.names), got.Total)
			s.ElementsMatch(tc.names, sourceNames(got))
		})
	}
}

func (s *DataSourceListAuthAPISuite) TestVisibilityComposesWithSearchAndPagination() {
	searched := s.listAs("consumer", url.Values{"q": {"c-"}})
	s.Equal(1, searched.Total)
	s.Require().Len(searched.Items, 1)
	s.Equal("c-shared", searched.Items[0].Name)

	first := s.listAs("consumer", url.Values{"size": {"1"}, "page": {"1"}, "sort": {"name"}})
	second := s.listAs("consumer", url.Values{"size": {"1"}, "page": {"2"}, "sort": {"name"}})
	s.Equal(2, first.Total)
	s.False(first.LastPage)
	s.Require().Len(first.Items, 1)
	s.Equal(2, second.Total)
	s.True(second.LastPage)
	s.Require().Len(second.Items, 1)
	s.NotEqual(first.Items[0].ID, second.Items[0].ID)
	s.ElementsMatch([]int64{s.bDS, s.cSharedDS}, []int64{first.Items[0].ID, second.Items[0].ID})
}

func (s *DataSourceListAuthAPISuite) TestTeamScopedDataSourceRoutesRemovedAndAuthRequired() {
	client := s.LoginAs("ownera", "password123")
	resp := s.GetWithClient(client, fmt.Sprintf("/api/teams/%d/datasources", s.teamAID))
	defer resp.Body.Close()
	s.Equal(http.StatusNotFound, resp.StatusCode)

	postOld := s.PostJSONWithClient(client, fmt.Sprintf("/api/teams/%d/datasources", s.teamAID), map[string]any{
		"name": "old-route", "type": "local", "team": s.teamAID,
	})
	defer postOld.Body.Close()
	s.Equal(http.StatusNotFound, postOld.StatusCode)

	noAuth := s.GetNoAuth("/api/datasources")
	defer noAuth.Body.Close()
	s.Equal(http.StatusUnauthorized, noAuth.StatusCode)
}

func (s *DataSourceListAuthAPISuite) TestCreateViaGlobalEndpointUsesBodyTeam() {
	consumer := s.LoginAs("consumer", "password123")

	forbidden := s.PostJSONWithClient(consumer, "/api/datasources", map[string]any{
		"name": "forbidden-ds", "type": "local", "team": s.teamAID,
	})
	defer forbidden.Body.Close()
	s.Equal(http.StatusForbidden, forbidden.StatusCode)

	missingTeam := s.PostJSONWithClient(consumer, "/api/datasources", map[string]any{
		"name": "no-team-ds", "type": "local",
	})
	defer missingTeam.Body.Close()
	s.Equal(http.StatusUnprocessableEntity, missingTeam.StatusCode)

	created := s.PostJSONWithClient(consumer, "/api/datasources", map[string]any{
		"name": "consumer-ds", "type": "local", "team": s.teamBID,
	})
	defer created.Body.Close()
	s.Require().Equal(http.StatusCreated, created.StatusCode)
	var body dataSourceCreateResponse
	s.Require().NoError(json.NewDecoder(created.Body).Decode(&body))
	s.Equal(s.teamBID, body.Team.ID)
	s.Contains(sourceNames(s.listAs("consumer", url.Values{"mine": {"true"}})), "consumer-ds")
}

func (s *DataSourceListAuthAPISuite) listAs(username string, q url.Values) listResponse[dataSourceResponse] {
	path := "/api/datasources"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	resp := s.GetWithClient(s.LoginAs(username, "password123"), path)
	defer resp.Body.Close()
	s.Require().Equal(http.StatusOK, resp.StatusCode)

	var got listResponse[dataSourceResponse]
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func sourceNames(list listResponse[dataSourceResponse]) []string {
	names := make([]string, len(list.Items))
	for i := range list.Items {
		names[i] = list.Items[i].Name
	}
	return names
}

func (s *DataSourceListAuthAPISuite) createTeam(shortName, fullName string) int64 {
	row := s.Pool.QueryRow(s.Ctx,
		`INSERT INTO teams (short_name, full_name) VALUES ($1, $2) RETURNING id`,
		shortName, fullName,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *DataSourceListAuthAPISuite) addUserToTeam(userID, teamID int64) {
	_, err := s.Pool.Exec(s.Ctx,
		`INSERT INTO team_users (user_id, team_id) VALUES ($1, $2)`,
		userID, teamID,
	)
	s.Require().NoError(err)
}

func (s *DataSourceListAuthAPISuite) createInfra(teamID int64, name string) int64 {
	row := s.Pool.QueryRow(s.Ctx,
		`INSERT INTO infras (team_id, name, description, type)
		 VALUES ($1, $2, $3, $4) RETURNING id`,
		teamID, name, "desc", domaininfra.InfraTypeTerraform,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *DataSourceListAuthAPISuite) createDataSource(teamID int64, name string) int64 {
	row := s.Pool.QueryRow(s.Ctx,
		`INSERT INTO data_sources (team_id, name, type, type_values)
		 VALUES ($1, $2, $3, '{}') RETURNING id`,
		teamID, name, datasource.DataSourceTypeLocal,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *DataSourceListAuthAPISuite) createScopeForTeam(infraID int64, name, dedup string, teamID int64) {
	_, err := s.Pool.Exec(s.Ctx,
		`INSERT INTO infra_scopes (infra_id, name, deduplicator, granted_to) VALUES ($1, $2, $3, $4)`,
		infraID, name, dedup, teamID,
	)
	s.Require().NoError(err)
}

func (s *DataSourceListAuthAPISuite) linkDataSourceToInfra(infraID, dataSourceID int64) {
	_, err := s.Pool.Exec(s.Ctx,
		`INSERT INTO infra_data_sources (infra_id, data_source_id, ref_count) VALUES ($1, $2, 1)`,
		infraID, dataSourceID,
	)
	s.Require().NoError(err)
}

func TestDataSourceListAuthAPISuite(t *testing.T) {
	suite.Run(t, new(DataSourceListAuthAPISuite))
}
