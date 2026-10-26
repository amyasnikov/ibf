//go:build integration

package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/infrabuf/tests/integration/helpers"
)

type BlockAuthAPISuite struct {
	helpers.AuthAPISuite
	infraID    int64
	scopeID    int64
	templateID int64
}

func (s *BlockAuthAPISuite) SetupTest() {
	s.TruncateTables("blocks", "block_templates", "data_sources", "infra_scopes", "infras", "teams", "users")
	var ownerTeam, consumerTeam, neighborTeam, sourceID int64
	s.Require().NoError(s.Pool.QueryRow(s.Ctx,
		`INSERT INTO teams (short_name, full_name) VALUES ('OWN', 'Owner') RETURNING id`,
	).Scan(&ownerTeam))
	s.Require().NoError(s.Pool.QueryRow(s.Ctx,
		`INSERT INTO teams (short_name, full_name) VALUES ('CON', 'Consumer') RETURNING id`,
	).Scan(&consumerTeam))
	s.Require().NoError(s.Pool.QueryRow(s.Ctx,
		`INSERT INTO teams (short_name, full_name) VALUES ('NBR', 'Neighbor') RETURNING id`,
	).Scan(&neighborTeam))
	// neighbor consumes another scope of the same infra
	for _, role := range []string{"owner", "consumer", "neighbor", "unrelated", "superuser"} {
		id := s.CreateUser(s.Ctx, role, role+"@example.com", "password123", role == "superuser")
		team := map[string]int64{"owner": ownerTeam, "consumer": consumerTeam, "neighbor": neighborTeam}[role]
		if team != 0 {
			_, err := s.Pool.Exec(s.Ctx, `INSERT INTO team_users (user_id, team_id) VALUES ($1, $2)`, id, team)
			s.Require().NoError(err)
		}
	}
	s.Require().NoError(s.Pool.QueryRow(s.Ctx,
		`INSERT INTO infras (team_id, name) VALUES ($1, 'core') RETURNING id`, ownerTeam,
	).Scan(&s.infraID))
	s.Require().NoError(s.Pool.QueryRow(s.Ctx,
		`INSERT INTO infra_scopes (infra_id, name, deduplicator, granted_to)
		 VALUES ($1, 'prod', 'prd', $2) RETURNING id`, s.infraID, consumerTeam,
	).Scan(&s.scopeID))
	_, err := s.Pool.Exec(s.Ctx,
		`INSERT INTO infra_scopes (infra_id, name, deduplicator, granted_to)
		 VALUES ($1, 'stage', 'stg', $2)`, s.infraID, neighborTeam,
	)
	s.Require().NoError(err)
	s.Require().NoError(s.Pool.QueryRow(s.Ctx,
		`INSERT INTO data_sources (team_id, name, type) VALUES ($1, 'modules', 'local') RETURNING id`, ownerTeam,
	).Scan(&sourceID))
	s.Require().NoError(s.Pool.QueryRow(s.Ctx,
		`INSERT INTO block_templates (infra_id, name, form_fields, validator_type, iac_data_source_id, iac_path)
		 VALUES ($1, 'network', '[]', '', $2, 'main.tf') RETURNING id`, s.infraID, sourceID,
	).Scan(&s.templateID))
}

func (s *BlockAuthAPISuite) TestOwnerManagedPermissions() {
	owner := s.LoginAs("owner", "password123")
	for _, role := range []string{"owner", "consumer", "unrelated", "superuser"} {
		client := s.LoginAs(role, "password123")
		for _, managed := range []bool{false, true} {
			s.Run(fmt.Sprintf("%s/managed=%t", role, managed), func() {
				allowed := role == "owner" || role == "superuser" || (role == "consumer" && !managed)
				name := fmt.Sprintf("%s_%t", role, managed)
				payload := map[string]any{
					"scope": s.scopeID, "name": name, "block_template": s.templateID, "values": map[string]any{},
					"owner_managed": managed,
				}
				resp := s.PostJSONWithClient(client, "/api/v1/blocks", payload)
				if !allowed {
					s.Equal(http.StatusForbidden, resp.StatusCode)
					resp.Body.Close()
					var count int
					s.Require().NoError(s.Pool.QueryRow(s.Ctx,
						`SELECT count(*) FROM blocks WHERE scope_id = $1 AND name = $2`, s.scopeID, name,
					).Scan(&count))
					s.Zero(count)
					resp = s.PostJSONWithClient(owner, "/api/v1/blocks", payload)
				}
				s.Require().Equal(http.StatusCreated, resp.StatusCode)
				var created blockCreateResponse
				s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
				resp.Body.Close()
				path := fmt.Sprintf("/api/v1/blocks/%d", created.ID)
				readStatus := http.StatusOK
				if role == "unrelated" {
					readStatus = http.StatusForbidden
				}
				for _, suffix := range []string{"", "/delete-preview"} {
					resp = s.GetWithClient(client, path+suffix)
					s.Equal(readStatus, resp.StatusCode)
					resp.Body.Close()
				}
				resp = s.PatchJSONWithClient(
					client,
					path,
					map[string]any{"name": "renamed_" + name, "owner_managed": !managed},
				)
				patchStatus, deleteStatus := http.StatusForbidden, http.StatusForbidden
				if allowed {
					patchStatus, deleteStatus = http.StatusOK, http.StatusNoContent
				}
				s.Equal(patchStatus, resp.StatusCode)
				resp.Body.Close()
				resp = s.GetWithClient(owner, path)
				var got blockResponse
				s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
				resp.Body.Close()
				s.Equal(managed, got.OwnerManaged)
				expectedName := created.Name
				if allowed {
					expectedName = "renamed_" + name
				}
				s.Equal(expectedName, got.Name)
				resp = s.DeleteWithClient(client, path)
				s.Equal(deleteStatus, resp.StatusCode)
				resp.Body.Close()
				resp = s.GetWithClient(owner, path)
				status := http.StatusOK
				if allowed {
					status = http.StatusNotFound
				}
				s.Equal(status, resp.StatusCode)
				resp.Body.Close()
			})
		}
	}
}

func (s *BlockAuthAPISuite) TestInfraConsumerReadPermissions() {
	owner := s.LoginAs("owner", "password123")
	resp := s.PostJSONWithClient(owner, "/api/v1/blocks", map[string]any{
		"scope": s.scopeID, "name": "network", "block_template": s.templateID, "values": map[string]any{},
	})
	s.Require().Equal(http.StatusCreated, resp.StatusCode)
	var created blockCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
	resp.Body.Close()
	blockPath := fmt.Sprintf("/api/v1/blocks/%d", created.ID)
	listPath := fmt.Sprintf("/api/v1/infras/%d/blocks?block_template=%d&name=network", s.infraID, s.templateID)

	for role, want := range map[string]struct{ read, scopeRead, create int }{
		"owner":     {http.StatusOK, http.StatusOK, http.StatusCreated},
		"consumer":  {http.StatusOK, http.StatusOK, http.StatusCreated},
		"neighbor":  {http.StatusOK, http.StatusForbidden, http.StatusForbidden},
		"unrelated": {http.StatusForbidden, http.StatusForbidden, http.StatusForbidden},
		"superuser": {http.StatusOK, http.StatusOK, http.StatusCreated},
	} {
		s.Run(role, func() {
			client := s.LoginAs(role, "password123")
			resp := s.GetWithClient(client, listPath)
			s.Equal(want.read, resp.StatusCode)
			if want.read == http.StatusOK {
				var page listResponse[blockResponse]
				s.Require().NoError(json.NewDecoder(resp.Body).Decode(&page))
				s.Equal(1, page.Total)
			}
			resp.Body.Close()
			resp = s.GetWithClient(client, blockPath)
			s.Equal(want.read, resp.StatusCode)
			resp.Body.Close()
			resp = s.GetWithClient(client, blockPath+"/delete-preview")
			s.Equal(want.scopeRead, resp.StatusCode)
			resp.Body.Close()
			resp = s.PostJSONWithClient(client, "/api/v1/blocks", map[string]any{
				"scope": s.scopeID, "name": role, "block_template": s.templateID, "values": map[string]any{},
			})
			s.Equal(want.create, resp.StatusCode)
			resp.Body.Close()
		})
	}
}

func TestBlockAuthAPISuite(t *testing.T) { suite.Run(t, new(BlockAuthAPISuite)) }
