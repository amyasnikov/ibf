//go:build integration

package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	"github.com/amyasnikov/iacinator/tests/integration/helpers"
)

type DataFileAuthAPISuite struct {
	helpers.AuthAPISuite
	ownerTeamID    int64
	consumerTeamID int64
	infraID        int64
	dataSourceID   int64
	otherDataSrcID int64
	fileID         int64
}

func (s *DataFileAuthAPISuite) SetupTest() {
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
	ctx := context.Background()

	s.ownerTeamID = s.createTeam("OWNR", "Owner Team")
	s.consumerTeamID = s.createTeam("CUST", "Customer Team")
	ownerUserID := s.CreateUser(ctx, "owner", "owner@example.com", "password123", false)
	consumerUserID := s.CreateUser(ctx, "consumer", "consumer@example.com", "password123", false)
	s.addUserToTeam(ownerUserID, s.ownerTeamID)
	s.addUserToTeam(consumerUserID, s.consumerTeamID)

	s.infraID = s.createInfra(s.ownerTeamID, "core")
	s.dataSourceID = s.createDataSource(s.ownerTeamID, "modules")
	s.otherDataSrcID = s.createDataSource(s.ownerTeamID, "other")
	s.fileID = s.createDataFile(s.dataSourceID, "main.tf", []byte("resource {}"))

	s.createInfraScope(s.infraID, s.consumerTeamID)
	s.createBlockTemplateViaAPI(s.infraID, s.dataSourceID)
}

func (s *DataFileAuthAPISuite) TestConsumerCanReadLinkedDataFiles() {
	client := s.LoginAs("consumer", "password123")

	getDSResp := s.GetWithClient(client, fmt.Sprintf("/api/v1/datasources/%d", s.dataSourceID))
	defer getDSResp.Body.Close()
	s.Equal(http.StatusOK, getDSResp.StatusCode)

	listResp := s.GetWithClient(client, fmt.Sprintf("/api/v1/datasources/%d/files", s.dataSourceID))
	defer listResp.Body.Close()
	s.Equal(http.StatusOK, listResp.StatusCode)

	getResp := s.GetWithClient(client, fmt.Sprintf("/api/v1/files/%d", s.fileID))
	defer getResp.Body.Close()
	s.Equal(http.StatusOK, getResp.StatusCode)
}

func (s *DataFileAuthAPISuite) TestConsumerCannotReadUnlinkedDataSourceFiles() {
	client := s.LoginAs("consumer", "password123")

	getDSResp := s.GetWithClient(client, fmt.Sprintf("/api/v1/datasources/%d", s.otherDataSrcID))
	defer getDSResp.Body.Close()
	s.Equal(http.StatusForbidden, getDSResp.StatusCode)

	listResp := s.GetWithClient(client, fmt.Sprintf("/api/v1/datasources/%d/files", s.otherDataSrcID))
	defer listResp.Body.Close()
	s.Equal(http.StatusForbidden, listResp.StatusCode)
}

func (s *DataFileAuthAPISuite) TestConsumerCannotCreateDataFile() {
	client := s.LoginAs("consumer", "password123")

	resp := s.PostJSONWithClient(client, fmt.Sprintf("/api/v1/datasources/%d/files", s.dataSourceID), map[string]string{
		"path": "new.tf",
		"data": "data",
	})
	defer resp.Body.Close()
	s.Equal(http.StatusForbidden, resp.StatusCode)
}

func (s *DataFileAuthAPISuite) createTeam(shortName, fullName string) int64 {
	row := s.Pool.QueryRow(s.Ctx,
		`INSERT INTO teams (short_name, full_name) VALUES ($1, $2) RETURNING id`,
		shortName, fullName,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *DataFileAuthAPISuite) addUserToTeam(userID, teamID int64) {
	_, err := s.Pool.Exec(s.Ctx,
		`INSERT INTO team_users (user_id, team_id) VALUES ($1, $2)`,
		userID, teamID,
	)
	s.Require().NoError(err)
}

func (s *DataFileAuthAPISuite) createInfra(teamID int64, name string) int64 {
	row := s.Pool.QueryRow(s.Ctx,
		`INSERT INTO infras (team_id, name, description, type, dedup_is_suffix)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		teamID, name, "desc", domaininfra.InfraTypeTerraform, false,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *DataFileAuthAPISuite) createDataSource(teamID int64, name string) int64 {
	row := s.Pool.QueryRow(s.Ctx,
		`INSERT INTO data_sources (team_id, name, type, type_values)
		 VALUES ($1, $2, $3, '{}') RETURNING id`,
		teamID, name, datasource.DataSourceTypeLocal,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *DataFileAuthAPISuite) createDataFile(dataSourceID int64, path string, data []byte) int64 {
	df := datasource.DataFile{Path: path, Data: data}
	s.Require().NoError(df.CalculateChecksum())
	row := s.Pool.QueryRow(s.Ctx,
		`INSERT INTO data_files (data_source_id, path, data, checksum)
		 VALUES ($1, $2, $3, $4) RETURNING id`,
		dataSourceID, df.Path, df.Data, df.Checksum,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *DataFileAuthAPISuite) createInfraScope(infraID, consumerTeamID int64) {
	_, err := s.Pool.Exec(s.Ctx,
		`INSERT INTO infra_scopes (infra_id, name, deduplicator, granted_to)
		 VALUES ($1, $2, $3, $4)`,
		infraID, "prod", "prd", consumerTeamID,
	)
	s.Require().NoError(err)
}

func (s *DataFileAuthAPISuite) createBlockTemplateViaAPI(infraID, dataSourceID int64) {
	client := s.LoginAs("owner", "password123")
	resp := s.PostJSONWithClient(
		client,
		fmt.Sprintf("/api/v1/infras/%d/blocktemplates", infraID),
		blockTemplateCreateRequest{
			Name:       "network",
			FormFields: []map[string]any{},
			IaC: blockTemplateIaCRequest{
				DataSourceID: dataSourceID,
				Path:         "modules/network",
			},
		},
	)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		bodyBytes, _ := io.ReadAll(resp.Body)
		s.Require().Fail("create block template failed: %d %s", resp.StatusCode, string(bodyBytes))
	}

	var created blockTemplateCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
	s.NotZero(created.ID)
}

func TestDataFileAuthAPISuite(t *testing.T) {
	suite.Run(t, new(DataFileAuthAPISuite))
}
