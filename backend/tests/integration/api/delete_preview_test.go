//go:build integration

package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/tests/integration/helpers"
)

type DeletePreviewAPISuite struct {
	helpers.APISuite
	http httpHelpers
	ids  deletePreviewIDs
}

type deletePreviewIDs struct {
	userID          int64
	teamID          int64
	infraID         int64
	scopeID         int64
	dataSourceID    int64
	dataFileID      int64
	providerTypeID  int64
	providerID      int64
	blockTemplateID int64
	blockID         int64
	jobID           int64
}

func (s *DeletePreviewAPISuite) SetupTest() {
	s.TruncateTables(
		"dynamic_relations",
		"blocks",
		"block_templates",
		"data_files",
		"data_sources",
		"providers",
		"provider_types",
		"jobs",
		"infra_scopes",
		"infras",
		"team_users",
		"teams",
		"sessions",
		"users",
	)
	s.EnsureMockAuthUser()
	s.http = newHTTPHelpers(&s.Suite, s.BaseURL)
	s.ids = s.createDeletePreviewFixture()
}

func (s *DeletePreviewAPISuite) TestDeletePreviewRoutes() {
	tests := []struct {
		name       string
		path       string
		entityType meta.EntityType
		id         int64
		label      string
	}{
		{
			name:       "team",
			path:       fmt.Sprintf("/api/teams/%d/delete-preview", s.ids.teamID),
			entityType: meta.EntityTypeTeam,
			id:         s.ids.teamID,
			label:      "TST",
		},
		{
			name:       "infra",
			path:       fmt.Sprintf("/api/infras/%d/delete-preview", s.ids.infraID),
			entityType: meta.EntityTypeInfra,
			id:         s.ids.infraID,
			label:      "core",
		},
		{
			name:       "scope",
			path:       fmt.Sprintf("/api/scopes/%d/delete-preview", s.ids.scopeID),
			entityType: meta.EntityTypeInfraScope,
			id:         s.ids.scopeID,
			label:      "prod",
		},
		{
			name:       "data source",
			path:       fmt.Sprintf("/api/datasources/%d/delete-preview", s.ids.dataSourceID),
			entityType: meta.EntityTypeDataSource,
			id:         s.ids.dataSourceID,
			label:      "modules",
		},
		{
			name:       "provider type",
			path:       fmt.Sprintf("/api/providertypes/%d/delete-preview", s.ids.providerTypeID),
			entityType: meta.EntityTypeProviderType,
			id:         s.ids.providerTypeID,
			label:      "aws",
		},
		{
			name:       "provider",
			path:       fmt.Sprintf("/api/providers/%d/delete-preview", s.ids.providerID),
			entityType: meta.EntityTypeProvider,
			id:         s.ids.providerID,
			label:      "aws-main",
		},
		{
			name:       "block template",
			path:       fmt.Sprintf("/api/blocktemplates/%d/delete-preview", s.ids.blockTemplateID),
			entityType: meta.EntityTypeBlockTemplate,
			id:         s.ids.blockTemplateID,
			label:      "network",
		},
		{
			name:       "block",
			path:       fmt.Sprintf("/api/blocks/%d/delete-preview", s.ids.blockID),
			entityType: meta.EntityTypeBlock,
			id:         s.ids.blockID,
			label:      "prod_network",
		},
		{
			name:       "job",
			path:       fmt.Sprintf("/api/jobs/%d/delete-preview", s.ids.jobID),
			entityType: meta.EntityTypeJob,
			id:         s.ids.jobID,
			label:      "datasource_sync",
		},
	}

	for _, test := range tests {
		s.Run(test.name, func() {
			got, _ := s.fetchDeletePreview(test.path)

			s.Equal(test.entityType, got.Target.Entity)
			s.Equal(test.id, got.Target.ID)
			s.Equal(test.label, got.Target.Name)
		})
	}
}

func (s *DeletePreviewAPISuite) TestAlwaysEmptyPreviewRoutesAreAbsent() {
	for _, path := range []string{
		fmt.Sprintf("/api/users/%d/delete-preview", s.ids.userID),
		fmt.Sprintf("/api/files/%d/delete-preview", s.ids.dataFileID),
		"/api/savedfilters/1/delete-preview",
	} {
		resp := s.http.get(path)
		resp.Body.Close()
		s.Equal(http.StatusNotFound, resp.StatusCode, path)
	}
}

func (s *DeletePreviewAPISuite) TestDataSourceDeletePreviewShowsBlockersAndCascades() {
	got, raw := s.fetchDeletePreview(fmt.Sprintf("/api/datasources/%d/delete-preview", s.ids.dataSourceID))

	s.False(got.CanDelete)
	s.Equal(1, got.PreventingDeletion.Total)
	blockTemplates := s.requirePreviewEntity(got.PreventingDeletion, meta.EntityTypeBlockTemplate)
	s.Equal(1, blockTemplates.Total)
	s.Require().Len(blockTemplates.Items, 1)
	s.Equal(s.ids.blockTemplateID, blockTemplates.Items[0].ID)
	s.Equal("network", blockTemplates.Items[0].Name)

	s.Equal(1, got.CascadeDeleted.Total)
	dataFiles := s.requirePreviewEntity(got.CascadeDeleted, meta.EntityTypeDataFile)
	s.Equal(1, dataFiles.Total)
	s.Require().Len(dataFiles.Items, 1)
	s.Equal(s.ids.dataFileID, dataFiles.Items[0].ID)
	s.Equal("main.tf", dataFiles.Items[0].Name)

	encoded := string(raw)
	s.NotContains(encoded, `"groups"`)
	s.NotContains(encoded, `"source"`)
	s.NotContains(encoded, `"reasons"`)
	s.NotContains(encoded, `"via"`)
}

func (s *DeletePreviewAPISuite) TestTeamDeletionKeepsOwnedInfra() {
	team := fmt.Sprintf("/api/teams/%d", s.ids.teamID)
	infra := fmt.Sprintf("/api/infras/%d", s.ids.infraID)
	preview, _ := s.fetchDeletePreview(team + "/delete-preview")
	s.False(preview.CanDelete)
	infras := s.requirePreviewEntity(preview.PreventingDeletion, meta.EntityTypeInfra)
	s.Require().Equal([]meta.Link{{ID: s.ids.infraID, Name: "core"}}, infras.Items)

	resp := s.http.delete(team)
	defer resp.Body.Close()
	s.Equal(http.StatusConflict, resp.StatusCode)

	removed := s.http.delete(infra)
	defer removed.Body.Close()
	s.Require().Equal(http.StatusNoContent, removed.StatusCode)

	resp = s.http.delete(team)
	defer resp.Body.Close()
	s.Equal(http.StatusNoContent, resp.StatusCode)
}

func (s *DeletePreviewAPISuite) TestProviderDeleteBlockedByScopeState() {
	_, err := s.Pool.Exec(
		s.Ctx,
		"INSERT INTO infra_scope_providers (scope_id, provider_id) VALUES ($1, $2)",
		s.ids.scopeID,
		s.ids.providerID,
	)
	s.Require().NoError(err)

	got, _ := s.fetchDeletePreview(fmt.Sprintf("/api/providers/%d/delete-preview", s.ids.providerID))
	s.False(got.CanDelete)
	scopes := s.requirePreviewEntity(got.PreventingDeletion, meta.EntityTypeInfraScope)
	s.Require().Len(scopes.Items, 1)
	s.Equal(s.ids.scopeID, scopes.Items[0].ID)
	s.Equal("prod", scopes.Items[0].Name)

	resp := s.http.delete(fmt.Sprintf("/api/providers/%d", s.ids.providerID))
	defer resp.Body.Close()
	s.Equal(http.StatusConflict, resp.StatusCode)

	check := s.http.get(fmt.Sprintf("/api/providers/%d", s.ids.providerID))
	defer check.Body.Close()
	s.Equal(http.StatusOK, check.StatusCode)
}

func (s *DeletePreviewAPISuite) TestProviderTypeDeleteBlockedByProviders() {
	got, _ := s.fetchDeletePreview(fmt.Sprintf("/api/providertypes/%d/delete-preview", s.ids.providerTypeID))
	s.False(got.CanDelete)
	providers := s.requirePreviewEntity(got.PreventingDeletion, meta.EntityTypeProvider)
	s.Require().Len(providers.Items, 1)
	s.Equal(s.ids.providerID, providers.Items[0].ID)

	resp := s.http.delete(fmt.Sprintf("/api/providertypes/%d", s.ids.providerTypeID))
	defer resp.Body.Close()
	s.Equal(http.StatusConflict, resp.StatusCode)

	check := s.http.get(fmt.Sprintf("/api/providertypes/%d", s.ids.providerTypeID))
	defer check.Body.Close()
	s.Equal(http.StatusOK, check.StatusCode)
}

func (s *DeletePreviewAPISuite) TestProviderDeleteBlockedByBlock() {
	_, err := s.Pool.Exec(
		s.Ctx,
		"INSERT INTO dynamic_relations (type, src_block_id, dst_provider_id) VALUES ('block-provider', $1, $2)",
		s.ids.blockID,
		s.ids.providerID,
	)
	s.Require().NoError(err)

	got, _ := s.fetchDeletePreview(fmt.Sprintf("/api/providers/%d/delete-preview", s.ids.providerID))
	s.False(got.CanDelete)
	s.Equal(0, got.CascadeDeleted.Total)
	blocks := s.requirePreviewEntity(got.PreventingDeletion, meta.EntityTypeBlock)
	s.Require().Len(blocks.Items, 1)
	s.Equal(s.ids.blockID, blocks.Items[0].ID)
	s.Equal("prod_network", blocks.Items[0].Name)

	resp := s.http.delete(fmt.Sprintf("/api/providers/%d", s.ids.providerID))
	defer resp.Body.Close()
	s.Equal(http.StatusConflict, resp.StatusCode)

	check := s.http.get(fmt.Sprintf("/api/providers/%d", s.ids.providerID))
	defer check.Body.Close()
	s.Equal(http.StatusOK, check.StatusCode)
}

func (s *DeletePreviewAPISuite) TestBlockTemplateDeleteBlockedByBlock() {
	got, _ := s.fetchDeletePreview(fmt.Sprintf("/api/blocktemplates/%d/delete-preview", s.ids.blockTemplateID))
	s.False(got.CanDelete)
	s.Equal(0, got.CascadeDeleted.Total)
	blocks := s.requirePreviewEntity(got.PreventingDeletion, meta.EntityTypeBlock)
	s.Require().Len(blocks.Items, 1)
	s.Equal(s.ids.blockID, blocks.Items[0].ID)
	s.Equal("prod_network", blocks.Items[0].Name)

	resp := s.http.delete(fmt.Sprintf("/api/blocktemplates/%d", s.ids.blockTemplateID))
	defer resp.Body.Close()
	s.Equal(http.StatusConflict, resp.StatusCode)

	check := s.http.get(fmt.Sprintf("/api/blocktemplates/%d", s.ids.blockTemplateID))
	defer check.Body.Close()
	s.Equal(http.StatusOK, check.StatusCode)
}

func (s *DeletePreviewAPISuite) fetchDeletePreview(path string) (meta.DeletePreview, []byte) {
	resp := s.http.get(path)
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	s.Require().NoError(err)

	var got meta.DeletePreview
	s.Require().NoError(json.Unmarshal(body, &got))
	return got, body
}

func (s *DeletePreviewAPISuite) requirePreviewEntity(
	section meta.DeletePreviewSection,
	entity meta.EntityType,
) meta.DeletePreviewEntity {
	for _, item := range section.Entities {
		if item.Entity == entity {
			return item
		}
	}
	s.Require().Failf("preview entity not found", "entity %s not found", entity)
	return meta.DeletePreviewEntity{}
}

func (s *DeletePreviewAPISuite) createDeletePreviewFixture() deletePreviewIDs {
	ctx := s.Ctx
	var ids deletePreviewIDs

	s.Require().NoError(s.Pool.QueryRow(
		ctx,
		`INSERT INTO users (username, email, password_hash, is_superuser)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id`,
		"alice",
		"alice@example.com",
		"unused",
		false,
	).Scan(&ids.userID))

	s.Require().NoError(s.Pool.QueryRow(
		ctx,
		`INSERT INTO teams (short_name, full_name)
		 VALUES ($1, $2)
		 RETURNING id`,
		"TST",
		"Test Team",
	).Scan(&ids.teamID))

	s.Require().NoError(s.Pool.QueryRow(
		ctx,
		`INSERT INTO infras (team_id, name, description, executable, type)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id`,
		ids.teamID,
		"core",
		"Core infra",
		"/usr/bin/terraform",
		"terraform",
	).Scan(&ids.infraID))

	s.Require().NoError(s.Pool.QueryRow(
		ctx,
		`INSERT INTO infra_scopes (infra_id, name, deduplicator)
		 VALUES ($1, $2, $3)
		 RETURNING id`,
		ids.infraID,
		"prod",
		"prd",
	).Scan(&ids.scopeID))

	s.Require().NoError(s.Pool.QueryRow(
		ctx,
		`INSERT INTO jobs (workflow, status, river_job_id, started_by, owner_teams)
		 VALUES ($1, $2, 1, (SELECT username FROM users WHERE id = $3), '{}')
		 RETURNING id`,
		"datasource_sync",
		"queued",
		ids.userID,
	).Scan(&ids.jobID))

	s.Require().NoError(s.Pool.QueryRow(
		ctx,
		`INSERT INTO data_sources (team_id, name, type)
		 VALUES ($1, $2, $3)
		 RETURNING id`,
		ids.teamID,
		"modules",
		"local",
	).Scan(&ids.dataSourceID))

	s.Require().NoError(s.Pool.QueryRow(
		ctx,
		`INSERT INTO data_files (data_source_id, path, data, checksum)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id`,
		ids.dataSourceID,
		"main.tf",
		[]byte("data"),
		"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	).Scan(&ids.dataFileID))

	s.Require().NoError(s.Pool.QueryRow(
		ctx,
		`INSERT INTO provider_types (infra_id, name, link, version)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id`,
		ids.infraID,
		"aws",
		"hashicorp/aws",
		"1.0.0",
	).Scan(&ids.providerTypeID))

	s.Require().NoError(s.Pool.QueryRow(
		ctx,
		`INSERT INTO providers (infra_id, provider_type_id, name)
		 VALUES ($1, $2, $3)
		 RETURNING id`,
		ids.infraID,
		ids.providerTypeID,
		"aws-main",
	).Scan(&ids.providerID))

	s.Require().NoError(s.Pool.QueryRow(
		ctx,
		`INSERT INTO block_templates (
			infra_id,
			name,
			validator_type,
			iac_data_source_id,
			iac_path
		)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id`,
		ids.infraID,
		"network",
		"",
		ids.dataSourceID,
		"modules/network",
	).Scan(&ids.blockTemplateID))

	s.Require().NoError(s.Pool.QueryRow(
		ctx,
		`INSERT INTO blocks (name, infra_id, scope_id, block_template_id)
		 SELECT $1, infra_id, id, $3 FROM infra_scopes WHERE id = $2
		 RETURNING id`,
		"prod_network",
		ids.scopeID,
		ids.blockTemplateID,
	).Scan(&ids.blockID))

	return ids
}

func TestDeletePreviewAPISuite(t *testing.T) {
	suite.Run(t, new(DeletePreviewAPISuite))
}
