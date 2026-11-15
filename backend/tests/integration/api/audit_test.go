//go:build integration

package api

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	domainaudit "github.com/amyasnikov/infrabuf/internal/domain/audit"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/infra/db"
	"github.com/amyasnikov/infrabuf/tests/integration/helpers"
)

type AuditAPISuite struct {
	helpers.AuthAPISuite
	ownerTeamID, consumerTeamID                int64
	ownerID, consumerID                        int64
	infraID, scopeID, otherScopeID, templateID int64
	owner, consumer, outsider, admin           *http.Client
}

func (s *AuditAPISuite) SetupTest() {
	s.TruncateTables("audit_entries", "teams", "users", "jobs")
	s.ownerTeamID = s.insertID(`INSERT INTO teams (short_name, full_name) VALUES ('OWN', 'Owner') RETURNING id`)
	s.consumerTeamID = s.insertID(`INSERT INTO teams (short_name, full_name) VALUES ('CON', 'Consumer') RETURNING id`)
	s.ownerID = s.CreateUser(s.Ctx, "owner", "owner@example.com", "password123", false)
	s.consumerID = s.CreateUser(s.Ctx, "consumer", "consumer@example.com", "password123", false)
	s.CreateUser(s.Ctx, "outsider", "outsider@example.com", "password123", false)
	s.CreateUser(s.Ctx, "admin", "admin@example.com", "password123", true)
	s.exec(`INSERT INTO team_users (user_id, team_id) VALUES ($1, $2), ($3, $4)`,
		s.ownerID, s.ownerTeamID, s.consumerID, s.consumerTeamID)
	s.infraID = s.insertID(`INSERT INTO infras (team_id, name) VALUES ($1, 'core') RETURNING id`, s.ownerTeamID)
	s.scopeID = s.insertID(`INSERT INTO infra_scopes (infra_id, name, deduplicator, granted_to)
		VALUES ($1, 'prod', 'prd_', $2) RETURNING id`, s.infraID, s.consumerTeamID)
	s.otherScopeID = s.insertID(`INSERT INTO infra_scopes (infra_id, name, deduplicator)
		VALUES ($1, 'other', 'oth_') RETURNING id`, s.infraID)
	dsID := s.insertID(
		`INSERT INTO data_sources (team_id, name, type, type_values) VALUES ($1, 'modules', 'local', '{}') RETURNING id`,
		s.ownerTeamID,
	)
	s.templateID = s.insertID(
		`INSERT INTO block_templates (infra_id, name, form_fields, iac_data_source_id, iac_path, validator_type)
		VALUES ($1, 'network', '[{"type":"string","name":"region","mode":"optional"},
		{"type":"string","name":"token","mode":"optional","secret":true}]', $2, 'modules/network', 'none') RETURNING id`,
		s.infraID,
		dsID,
	)
	s.owner = s.LoginAs("owner", "password123")
	s.consumer = s.LoginAs("consumer", "password123")
	s.outsider = s.LoginAs("outsider", "password123")
	s.admin = s.LoginAs("admin", "password123")
}

func (s *AuditAPISuite) TestBlockCUDPatchesAndSecrets() {
	blockID := s.createBlock(s.scopeID, "network")
	objectPath := fmt.Sprintf("/block/%d", blockID)
	entries := s.list(s.consumer, s.scopePath(), 1)
	created := s.detail(s.consumer, entries.Items[0].ID)
	s.Equal(s.ownerID, created.Actor.ID)
	s.Equal("owner", created.Actor.Name)
	s.Equal(domainaudit.ActionCreate, created.Action)
	s.Equal(meta.EntityLink{EntityType: meta.EntityTypeBlock, ID: blockID, Name: "network"}, created.Object)
	s.Equal(meta.EntityLink{EntityType: meta.EntityTypeInfraScope, ID: s.scopeID, Name: "prod"}, created.Context)
	s.Nil(created.Job)
	s.Require().Len(created.Diff.Changes, 1)
	createdChange := s.change(created, objectPath)
	s.Equal("add", createdChange.Op)
	s.Nil(createdChange.Old)
	s.Equal([]string{objectPath + "/values/token"}, created.Diff.SecretChanges)
	s.JSONEq(fmt.Sprintf(`{"name":"network","scope":{"id":%d,"name":"prod"},
		"block_template":{"id":%d,"name":"network"},"owner_managed":false,"values":{"region":"eu"}}`,
		s.scopeID, s.templateID), mustJSON(createdChange.Value))
	s.exec(`UPDATE blocks SET status = 'applied' WHERE id = $1`, blockID)
	path := fmt.Sprintf("/api/blocks/%d", blockID)
	s.check(s.PatchJSONWithClient(s.owner, path, map[string]any{
		"name": "renamed", "values": map[string]any{"region": "us"},
	}), http.StatusOK)
	updated := s.detail(s.consumer, s.list(s.consumer, s.scopePath(), 2).Items[0].ID)
	s.Len(updated.Diff.Changes, 2)
	s.Equal(
		domainaudit.Change{
			Op:    "replace",
			Path:  objectPath + "/name",
			Old:   "network",
			Value: "renamed",
		},
		s.change(updated, objectPath+"/name"),
	)
	s.Equal(
		domainaudit.Change{
			Op:    "replace",
			Path:  objectPath + "/values/region",
			Old:   "eu",
			Value: "us",
		},
		s.change(updated, objectPath+"/values/region"),
	)
	s.Empty(updated.Diff.SecretChanges)

	s.check(s.PatchJSONWithClient(s.owner, path, map[string]any{
		"values": map[string]any{"region": "us", "token": "replacement-private"},
	}), http.StatusOK)
	replaced := s.detail(s.consumer, s.list(s.consumer, s.scopePath(), 3).Items[0].ID)
	s.Equal([]string{objectPath + "/values/token"}, replaced.Diff.SecretChanges)
	s.Empty(replaced.Diff.Changes)
	s.check(s.PatchJSONWithClient(s.owner, path, map[string]any{
		"values": map[string]any{"region": "us", "token": nil},
	}), http.StatusOK)
	cleared := s.detail(s.consumer, s.list(s.consumer, s.scopePath(), 4).Items[0].ID)
	s.Equal([]string{objectPath + "/values/token"}, cleared.Diff.SecretChanges)
	s.Empty(cleared.Diff.Changes)
	s.check(s.DeleteWithClient(s.owner, path), http.StatusNoContent)
	deleted := s.detail(s.consumer, s.list(s.consumer, s.scopePath(), 5).Items[0].ID)
	s.Equal(domainaudit.ActionDelete, deleted.Action)
	s.Require().Len(deleted.Diff.Changes, 1)
	deletedChange := s.change(deleted, objectPath)
	s.Equal("remove", deletedChange.Op)
	s.Nil(deletedChange.Value)
	s.JSONEq(fmt.Sprintf(`{"name":"renamed","scope":{"id":%d,"name":"prod"},
		"block_template":{"id":%d,"name":"network"},"owner_managed":false,"values":{"region":"us"}}`,
		s.scopeID, s.templateID), mustJSON(deletedChange.Old))
	s.Equal("network", s.detail(s.consumer, created.ID).Object.Name)

	var stored string
	s.Require().NoError(s.Pool.QueryRow(s.Ctx, `SELECT string_agg(details::text, '') FROM audit_entries`).Scan(&stored))
	s.NotContains(stored, "initial-private")
	s.NotContains(stored, "replacement-private")
	for _, entry := range s.list(s.admin, "/api/auditentries", 5).Items {
		payload, err := json.Marshal(s.detail(s.admin, entry.ID))
		s.Require().NoError(err)
		s.NotContains(string(payload), "initial-private")
		s.NotContains(string(payload), "replacement-private")
	}
	s.exec(`UPDATE audit_entries SET created_at = created_at + INTERVAL '1 hour' WHERE id = $1`, created.ID)
	page := s.list(s.admin, "/api/auditentries?size=2", 5)
	s.Len(page.Items, 2)
	s.False(page.LastPage)
	s.Equal(created.ID, page.Items[0].ID)
	s.list(
		s.admin,
		fmt.Sprintf(
			"/api/auditentries?action=delete&object=block:%d&actor=%d&context_scope=%d",
			blockID,
			s.ownerID,
			s.scopeID,
		),
		1,
	)
	s.list(s.admin, "/api/auditentries?q=renamed", 4)
}

func (s *AuditAPISuite) TestScopeCUDPatchesUseScopeContext() {
	resp := s.PostJSONWithClient(s.owner, "/api/scopes", map[string]any{
		"infra":        s.infraID,
		"name":         "audit",
		"deduplicator": "aud",
		"granted_to":   s.consumerTeamID,
	})
	s.Require().Equal(http.StatusCreated, resp.StatusCode)
	var created struct {
		ID int64 `json:"id"`
	}
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
	resp.Body.Close()
	objectPath := fmt.Sprintf("/infra_scope/%d", created.ID)
	infraContext := meta.EntityLink{EntityType: meta.EntityTypeInfra, ID: s.infraID, Name: "core"}
	scopeObject := meta.EntityLink{
		EntityType: meta.EntityTypeInfraScope, ID: created.ID, Name: "audit",
	}

	entries := s.list(s.admin, fmt.Sprintf("/api/auditentries?object=infra_scope:%d", created.ID), 1)
	s.list(s.admin, fmt.Sprintf(
		"/api/auditentries?object=infra:999999&object=infra_scope:%d&action=create&action=delete",
		created.ID,
	), 1)
	createdEntry := s.detail(s.admin, entries.Items[0].ID)
	s.Equal(s.ownerID, createdEntry.Actor.ID)
	s.Equal(domainaudit.ActionCreate, createdEntry.Action)
	s.Equal(scopeObject, createdEntry.Object)
	s.Equal(scopeObject, createdEntry.Context)
	s.Require().Len(createdEntry.Diff.Changes, 1)
	createdChange := s.change(createdEntry, objectPath)
	s.Equal("add", createdChange.Op)
	s.Nil(createdChange.Old)
	s.JSONEq(fmt.Sprintf(`{"name":"audit","infra":{"id":%d,"name":"core"},"deduplicator":"aud",
		"granted_to":{"id":%d,"name":"CON"},"default_provider":null}`, s.infraID, s.consumerTeamID),
		mustJSON(createdChange.Value))

	path := fmt.Sprintf("/api/scopes/%d", created.ID)
	s.check(s.PatchJSONWithClient(s.owner, path, map[string]any{
		"name": "renamed", "granted_to": nil,
	}), http.StatusOK)
	updatedEntry := s.detail(s.admin, s.list(s.admin, fmt.Sprintf(
		"/api/auditentries?object=infra_scope:%d", created.ID), 2).Items[0].ID)
	s.Equal(domainaudit.ActionUpdate, updatedEntry.Action)
	scopeObject.Name = "renamed"
	s.Equal(scopeObject, updatedEntry.Context)
	s.Require().Len(updatedEntry.Diff.Changes, 2)
	s.Equal(
		domainaudit.Change{
			Op: "replace", Path: objectPath + "/name", Old: "audit", Value: "renamed",
		},
		s.change(updatedEntry, objectPath+"/name"),
	)
	s.change(updatedEntry, objectPath+"/granted_to")

	blockID := s.createBlock(created.ID, "child")
	s.list(s.owner, fmt.Sprintf("/api/scopes/%d/auditentries", created.ID), 3)
	s.list(s.admin, fmt.Sprintf("/api/auditentries?context_scope=%d", created.ID), 3)

	s.check(s.DeleteWithClient(s.owner, path), http.StatusNoContent)
	deletedEntry := s.detail(s.admin, s.list(s.admin, fmt.Sprintf(
		"/api/auditentries?object=infra_scope:%d", created.ID), 3).Items[0].ID)
	s.Equal(domainaudit.ActionDelete, deletedEntry.Action)
	// Deleting the scope clears its link, so the entry falls back to the infra ancestor.
	s.Equal(infraContext, deletedEntry.Context)
	s.Require().Len(deletedEntry.Diff.Changes, 2)
	deletedChange := s.change(deletedEntry, objectPath)
	s.Equal("remove", deletedChange.Op)
	s.Nil(deletedChange.Value)
	s.JSONEq(fmt.Sprintf(`{"name":"renamed","infra":{"id":%d,"name":"core"},"deduplicator":"aud",
		"granted_to":null,"default_provider":null}`, s.infraID), mustJSON(deletedChange.Old))
	cascadeChange := s.change(deletedEntry, fmt.Sprintf("/block/%d", blockID))
	s.Equal("remove", cascadeChange.Op)
	s.Nil(cascadeChange.Value)
	s.JSONEq(mustJSON(meta.EntityLink{
		EntityType: meta.EntityTypeBlock, ID: blockID, Name: "child",
	}), mustJSON(cascadeChange.Old))

	// Scope and child block entries link the infra as an ancestor of their scope context.
	s.list(s.admin, fmt.Sprintf("/api/auditentries?context_infra=%d", s.infraID), 4)
	s.list(s.admin, fmt.Sprintf("/api/auditentries?context_scope=%d", created.ID), 0)
}

func (s *AuditAPISuite) TestInfraCUDRecordsTeamsAndCascade() {
	s.exec(`UPDATE teams SET allow_create_infra = true WHERE id = $1`, s.ownerTeamID)
	infraID := s.createdID(s.PostJSONWithClient(s.owner, "/api/infras", map[string]any{
		"team": s.ownerTeamID, "name": "edge", "description": "Edge", "executable": "/usr/bin/terraform",
		"type": "terraform", "dedup_length": 3,
	}))
	objectPath := fmt.Sprintf("/infra/%d", infraID)
	infraLink := meta.EntityLink{EntityType: meta.EntityTypeInfra, ID: infraID, Name: "edge"}
	entriesPath := fmt.Sprintf("/api/auditentries?object=infra:%d", infraID)

	created := s.detail(s.owner, s.list(s.admin, entriesPath, 1).Items[0].ID)
	s.Equal(domainaudit.ActionCreate, created.Action)
	s.Equal(infraLink, created.Object)
	s.Equal(infraLink, created.Context)
	s.JSONEq(fmt.Sprintf(`{"name":"edge","description":"Edge","executable":"/usr/bin/terraform","type":"terraform",
		"dedup_length":3,"team":{"id":%d,"name":"OWN"}}`, s.ownerTeamID),
		mustJSON(s.change(created, objectPath).Value))
	s.check(s.GetWithClient(s.consumer, fmt.Sprintf("/api/auditentries/%d", created.ID)), http.StatusForbidden)

	s.check(s.PatchJSONWithClient(s.owner, fmt.Sprintf("/api/infras/%d", infraID), map[string]any{
		"team": s.consumerTeamID,
	}), http.StatusOK)
	updated := s.detail(s.consumer, s.list(s.admin, entriesPath, 2).Items[0].ID)
	s.detail(s.owner, updated.ID)
	s.Equal(domainaudit.ActionUpdate, updated.Action)
	s.Equal(json.Number(fmt.Sprint(s.consumerTeamID)), s.change(updated, objectPath+"/team/id").Value)
	s.Equal("CON", s.change(updated, objectPath+"/team/name").Value)

	scopeID := s.insertID(`INSERT INTO infra_scopes (infra_id, name, deduplicator)
		VALUES ($1, 'edge-prod', 'edp') RETURNING id`, infraID)
	providerTypeID := s.insertID(`INSERT INTO provider_types (infra_id, name, link, version)
		VALUES ($1, 'aws', 'hashicorp/aws', '1.0.0') RETURNING id`, infraID)
	s.check(s.DeleteWithClient(s.admin, fmt.Sprintf("/api/infras/%d", infraID)), http.StatusNoContent)
	deleted := s.detail(s.consumer, s.list(s.admin, entriesPath, 3).Items[0].ID)
	s.Equal(domainaudit.ActionDelete, deleted.Action)
	s.Len(deleted.Diff.Changes, 3)
	s.Equal("remove", s.change(deleted, objectPath).Op)
	s.change(deleted, fmt.Sprintf("/infra_scope/%d", scopeID))
	s.change(deleted, fmt.Sprintf("/provider_type/%d", providerTypeID))
	s.check(s.GetWithClient(s.owner, fmt.Sprintf("/api/auditentries/%d", deleted.ID)), http.StatusForbidden)
}

func (s *AuditAPISuite) TestBlockTemplateCUDUsesInfraContext() {
	var dataSourceID int64
	s.Require().NoError(s.Pool.QueryRow(s.Ctx,
		`SELECT iac_data_source_id FROM block_templates WHERE id = $1`, s.templateID).Scan(&dataSourceID))
	templateID := s.createdID(s.PostJSONWithClient(s.owner, fmt.Sprintf("/api/infras/%d/blocktemplates", s.infraID),
		map[string]any{
			"name":        "database",
			"form_fields": []map[string]any{{"name": "region", "type": "string", "mode": "required"}},
			"iac":         map[string]any{"data_source": dataSourceID, "path": "modules/database"},
		}))
	objectPath := fmt.Sprintf("/block_template/%d", templateID)
	infraContext := meta.EntityLink{EntityType: meta.EntityTypeInfra, ID: s.infraID, Name: "core"}
	entriesPath := fmt.Sprintf("/api/auditentries?object=block_template:%d", templateID)

	created := s.detail(s.owner, s.list(s.admin, entriesPath, 1).Items[0].ID)
	s.Equal(domainaudit.ActionCreate, created.Action)
	s.Equal(infraContext, created.Context)
	s.JSONEq(fmt.Sprintf(`{"name":"database","form_fields":[{"name":"region","type":"string","mode":"required"}],
		"iac":{"data_source":{"id":%d,"name":"modules"},"path":"modules/database"},"validator":null}`, dataSourceID),
		mustJSON(s.change(created, objectPath).Value))
	s.check(s.GetWithClient(s.consumer, fmt.Sprintf("/api/auditentries/%d", created.ID)), http.StatusForbidden)

	s.check(s.PatchJSONWithClient(s.owner, fmt.Sprintf("/api/blocktemplates/%d", templateID), map[string]any{
		"iac": map[string]any{"path": "modules/db"},
	}), http.StatusOK)
	updated := s.detail(s.owner, s.list(s.admin, entriesPath, 2).Items[0].ID)
	s.Equal(domainaudit.ActionUpdate, updated.Action)
	s.Equal([]domainaudit.Change{{
		Op: "replace", Path: objectPath + "/iac/path", Old: "modules/database", Value: "modules/db",
	}}, updated.Diff.Changes)

	s.check(s.DeleteWithClient(s.owner, fmt.Sprintf("/api/blocktemplates/%d", templateID)), http.StatusNoContent)
	deleted := s.detail(s.owner, s.list(s.admin, entriesPath, 3).Items[0].ID)
	s.Equal(domainaudit.ActionDelete, deleted.Action)
	s.Equal(infraContext, deleted.Context)
	s.Equal("remove", s.change(deleted, objectPath).Op)
	s.list(s.admin, fmt.Sprintf("/api/auditentries?context_infra=%d", s.infraID), 3)
}

func (s *AuditAPISuite) TestProviderCUDHidesSecrets() {
	providerTypeID := s.insertID(`INSERT INTO provider_types (infra_id, name, link, version, schema)
		VALUES ($1, 'aws', 'hashicorp/aws', '1.0.0', $2) RETURNING id`, s.infraID,
		`{"provider":{"type":"object","properties":{"region":{"type":"string"},
		"token":{"type":"string","x-secret":true}}}}`)
	providerID := s.createdID(s.PostJSONWithClient(s.owner, fmt.Sprintf("/api/infras/%d/providers", s.infraID),
		map[string]any{
			"name": "aws-main", "provider_type": providerTypeID,
			"values": map[string]any{"region": "eu", "token": "first-private"},
		}))
	objectPath := fmt.Sprintf("/provider/%d", providerID)
	entriesPath := fmt.Sprintf("/api/auditentries?object=provider:%d", providerID)

	created := s.detail(s.owner, s.list(s.admin, entriesPath, 1).Items[0].ID)
	s.Equal(domainaudit.ActionCreate, created.Action)
	s.Equal(meta.EntityLink{EntityType: meta.EntityTypeInfra, ID: s.infraID, Name: "core"}, created.Context)
	s.JSONEq(fmt.Sprintf(`{"name":"aws-main","provider_type":{"id":%d,"name":"aws"},"values":{"region":"eu"}}`,
		providerTypeID), mustJSON(s.change(created, objectPath).Value))
	s.Equal([]string{objectPath + "/values/token"}, created.Diff.SecretChanges)

	s.check(s.PatchJSONWithClient(s.owner, fmt.Sprintf("/api/providers/%d", providerID), map[string]any{
		"values": map[string]any{"region": "us", "token": "second-private"},
	}), http.StatusOK)
	updated := s.detail(s.owner, s.list(s.admin, entriesPath, 2).Items[0].ID)
	s.Equal([]domainaudit.Change{{Op: "replace", Path: objectPath + "/values/region", Old: "eu", Value: "us"}},
		updated.Diff.Changes)
	s.Equal([]string{objectPath + "/values/token"}, updated.Diff.SecretChanges)

	s.check(s.DeleteWithClient(s.owner, fmt.Sprintf("/api/providers/%d", providerID)), http.StatusNoContent)
	deleted := s.detail(s.owner, s.list(s.admin, entriesPath, 3).Items[0].ID)
	s.Equal(domainaudit.ActionDelete, deleted.Action)
	s.Equal([]string{objectPath + "/values/token"}, deleted.Diff.SecretChanges)
	for _, entry := range []domainaudit.Entry{created, updated, deleted} {
		s.NotContains(mustJSON(entry), "private")
	}
}

func (s *AuditAPISuite) TestProviderTypeCUDOmitsSchema() {
	providerTypeID := s.createdID(s.PostJSONWithClient(s.owner,
		fmt.Sprintf("/api/infras/%d/providertypes", s.infraID),
		map[string]any{"name": "aws", "link": "hashicorp/aws", "version": "1.0.0"}))
	objectPath := fmt.Sprintf("/provider_type/%d", providerTypeID)
	entriesPath := fmt.Sprintf("/api/auditentries?object=provider_type:%d", providerTypeID)

	created := s.detail(s.owner, s.list(s.admin, entriesPath, 1).Items[0].ID)
	s.Equal(domainaudit.ActionCreate, created.Action)
	s.Equal(meta.EntityLink{EntityType: meta.EntityTypeInfra, ID: s.infraID, Name: "core"}, created.Context)
	s.JSONEq(`{"name":"aws","link":"hashicorp/aws","version":"1.0.0","secret_overrides":[]}`,
		mustJSON(s.change(created, objectPath).Value))

	s.exec(`UPDATE provider_types SET schema = $1, locked_by_job_id = NULL WHERE id = $2`,
		`{"provider":{"type":"object","properties":{"region":{"type":"string","description":"synced-only"}}}}`,
		providerTypeID)
	s.check(s.PatchJSONWithClient(s.owner, fmt.Sprintf("/api/providertypes/%d", providerTypeID), map[string]any{
		"secret_overrides": []string{"/region"},
	}), http.StatusOK)
	updated := s.detail(s.owner, s.list(s.admin, entriesPath, 2).Items[0].ID)
	s.Equal(domainaudit.ActionUpdate, updated.Action)
	s.Equal([]domainaudit.Change{{Op: "add", Path: objectPath + "/secret_overrides/-", Value: "/region"}},
		updated.Diff.Changes)

	s.check(s.DeleteWithClient(s.owner, fmt.Sprintf("/api/providertypes/%d", providerTypeID)), http.StatusNoContent)
	deleted := s.detail(s.owner, s.list(s.admin, entriesPath, 3).Items[0].ID)
	s.Equal(domainaudit.ActionDelete, deleted.Action)
	for _, entry := range []domainaudit.Entry{created, updated, deleted} {
		s.NotContains(mustJSON(entry.Diff), "schema")
		s.NotContains(mustJSON(entry.Diff), "synced-only")
	}
}

func (s *AuditAPISuite) TestDataSourceCUDHidesPassword() {
	dsID := s.createdID(s.PostJSONWithClient(s.owner, fmt.Sprintf("/api/teams/%d/datasources", s.ownerTeamID),
		map[string]any{"name": "repo", "type": "git", "type_values": map[string]any{
			"url": "https://example.com/repo.git", "branch": "main", "username": "bot", "password": "first-private",
		}}))
	objectPath := fmt.Sprintf("/data_source/%d", dsID)
	secretPath := objectPath + "/type_values/password"
	entriesPath := fmt.Sprintf("/api/auditentries?object=data_source:%d", dsID)
	dsLink := meta.EntityLink{EntityType: meta.EntityTypeDataSource, ID: dsID, Name: "repo"}

	created := s.detail(s.owner, s.list(s.admin, entriesPath, 1).Items[0].ID)
	s.Equal(domainaudit.ActionCreate, created.Action)
	s.Equal(dsLink, created.Object)
	s.Equal(dsLink, created.Context)
	s.JSONEq(`{"name":"repo","type":"git","type_values":{"url":"https://example.com/repo.git",
		"branch":"main","username":"bot","include_patterns":null}}`, mustJSON(s.change(created, objectPath).Value))
	s.Equal([]string{secretPath}, created.Diff.SecretChanges)

	s.check(s.PatchJSONWithClient(s.owner, fmt.Sprintf("/api/datasources/%d", dsID), map[string]any{
		"type_values": map[string]any{"branch": "develop", "password": "second-private"},
	}), http.StatusOK)
	updated := s.detail(s.owner, s.list(s.admin, entriesPath, 2).Items[0].ID)
	s.Equal(
		[]domainaudit.Change{{Op: "replace", Path: objectPath + "/type_values/branch", Old: "main", Value: "develop"}},
		updated.Diff.Changes,
	)
	s.Equal([]string{secretPath}, updated.Diff.SecretChanges)
	s.Equal(dsLink, updated.Context)

	fileID := s.insertID(`INSERT INTO data_files (data_source_id, path, data, checksum)
		VALUES ($1, 'README.md', 'hello', 'x') RETURNING id`, dsID)
	s.check(s.DeleteWithClient(s.owner, fmt.Sprintf("/api/datasources/%d", dsID)), http.StatusNoContent)
	deleted := s.detail(s.owner, s.list(s.admin, entriesPath, 3).Items[0].ID)
	s.Equal(domainaudit.ActionDelete, deleted.Action)
	s.Equal("repo", deleted.Object.Name)
	s.Equal([]string{secretPath}, deleted.Diff.SecretChanges)
	s.JSONEq(mustJSON(meta.EntityLink{EntityType: meta.EntityTypeDataFile, ID: fileID, Name: "README.md"}),
		mustJSON(s.change(deleted, fmt.Sprintf("/data_file/%d", fileID)).Old))
	teamContext := meta.EntityLink{EntityType: meta.EntityTypeTeam, ID: s.ownerTeamID, Name: "OWN"}
	for _, entry := range []domainaudit.Entry{created, updated, deleted} {
		s.NotContains(mustJSON(entry), "private")
		s.Equal(teamContext, s.detail(s.owner, entry.ID).Context)
	}
	s.check(s.GetWithClient(s.consumer, fmt.Sprintf("/api/auditentries/%d", created.ID)), http.StatusForbidden)
}

func (s *AuditAPISuite) TestDataFileCUDRecordsContentsChangesWithoutContents() {
	dsID := s.createdID(s.PostJSONWithClient(s.owner, fmt.Sprintf("/api/teams/%d/datasources", s.ownerTeamID),
		map[string]any{"name": "files", "type": "local"}))
	fileID := s.createdID(s.PostJSONWithClient(s.owner, fmt.Sprintf("/api/datasources/%d/files", dsID),
		map[string]any{"path": "a.txt", "data": "first-private"}))
	objectPath := fmt.Sprintf("/data_file/%d", fileID)
	dataPath := objectPath + "/data"
	entriesPath := fmt.Sprintf("/api/auditentries?object=data_file:%d", fileID)
	filePath := fmt.Sprintf("/api/files/%d", fileID)

	created := s.detail(s.owner, s.list(s.admin, entriesPath, 1).Items[0].ID)
	s.Equal(domainaudit.ActionCreate, created.Action)
	s.Equal(meta.EntityLink{EntityType: meta.EntityTypeDataSource, ID: dsID, Name: "files"}, created.Context)
	s.Equal([]string{dataPath}, created.Diff.SecretChanges)
	s.JSONEq(`{"path":"a.txt","checksum":"`+md5Hex("first-private")+`"}`,
		mustJSON(s.change(created, objectPath).Value))

	s.check(s.PatchJSONWithClient(s.owner, filePath, map[string]any{"data": "second-private"}), http.StatusOK)
	contents := s.detail(s.owner, s.list(s.admin, entriesPath, 2).Items[0].ID)
	s.Equal([]string{dataPath}, contents.Diff.SecretChanges)
	s.Equal([]domainaudit.Change{{
		Op: "replace", Path: objectPath + "/checksum", Old: md5Hex("first-private"), Value: md5Hex("second-private"),
	}}, contents.Diff.Changes)

	s.check(s.PatchJSONWithClient(s.owner, filePath, map[string]any{"path": "b.txt"}), http.StatusOK)
	renamed := s.detail(s.owner, s.list(s.admin, entriesPath, 3).Items[0].ID)
	s.Empty(renamed.Diff.SecretChanges)
	s.Equal([]domainaudit.Change{{Op: "replace", Path: objectPath + "/path", Old: "a.txt", Value: "b.txt"}},
		renamed.Diff.Changes)

	s.check(s.PatchJSONWithClient(s.owner, filePath, map[string]any{"data": "second-private"}),
		http.StatusUnprocessableEntity)
	s.Equal("b.txt", s.list(s.admin, entriesPath, 3).Items[2].Object.Name)

	s.check(s.DeleteWithClient(s.owner, filePath), http.StatusNoContent)
	deleted := s.detail(s.owner, s.list(s.admin, entriesPath, 4).Items[0].ID)
	s.Equal(domainaudit.ActionDelete, deleted.Action)
	s.Equal([]string{dataPath}, deleted.Diff.SecretChanges)
	for _, entry := range []domainaudit.Entry{created, contents, renamed, deleted} {
		s.NotContains(mustJSON(entry), "private")
	}
	s.list(s.admin, fmt.Sprintf("/api/auditentries?context_team=%d&object_type=data_file", s.ownerTeamID), 4)
}

func (s *AuditAPISuite) TestDataSourceContextFilter() {
	gitID := s.createdID(s.PostJSONWithClient(s.owner, fmt.Sprintf("/api/teams/%d/datasources", s.ownerTeamID),
		map[string]any{"name": "repo", "type": "git", "type_values": map[string]any{
			"url": "https://example.com/repo.git", "branch": "main",
		}}))
	s.createdJob(s.PostJSONWithClient(s.owner, fmt.Sprintf("/api/datasources/%d/sync", gitID), nil))
	localID := s.createdID(s.PostJSONWithClient(s.owner, fmt.Sprintf("/api/teams/%d/datasources", s.ownerTeamID),
		map[string]any{"name": "files", "type": "local"}))
	fileID := s.createdID(s.PostJSONWithClient(s.owner, fmt.Sprintf("/api/datasources/%d/files", localID),
		map[string]any{"path": "a.txt", "data": "x"}))
	s.check(s.PatchJSONWithClient(s.owner, fmt.Sprintf("/api/files/%d", fileID), map[string]any{"data": "y"}),
		http.StatusOK)
	s.check(s.DeleteWithClient(s.owner, fmt.Sprintf("/api/files/%d", fileID)), http.StatusNoContent)

	teamPath := fmt.Sprintf("/api/teams/%d/auditentries", s.ownerTeamID)
	localEntries := s.list(s.admin, fmt.Sprintf("/api/auditentries?context_datasource=%d", localID), 4)
	s.Equal(localEntries.Items, s.list(s.owner, teamPath+fmt.Sprintf("?context_datasource=%d", localID), 4).Items)
	s.list(s.owner, teamPath+fmt.Sprintf("?context_datasource=%d&object_type=data_file", localID), 3)
	gitEntries := s.list(s.owner, teamPath+fmt.Sprintf("?context_datasource=%d", gitID), 2)
	s.Equal(domainaudit.ActionExecute, gitEntries.Items[0].Action)
	s.list(s.owner, teamPath+"?context_datasource=999999", 0)
	s.list(s.admin, fmt.Sprintf("/api/auditentries?context_team=%d", s.ownerTeamID), 6)
	s.check(s.GetWithClient(s.consumer, teamPath+fmt.Sprintf("?context_datasource=%d", localID)), http.StatusForbidden)

	s.check(s.DeleteWithClient(s.owner, fmt.Sprintf("/api/datasources/%d", localID)), http.StatusNoContent)
	s.list(s.admin, fmt.Sprintf("/api/auditentries?context_datasource=%d", localID), 0)
	s.list(s.admin, fmt.Sprintf("/api/auditentries?context_team=%d", s.ownerTeamID), 7)
}

func (s *AuditAPISuite) TestSyncRequestsRecordExecution() {
	dsID := s.createdID(s.PostJSONWithClient(s.owner, fmt.Sprintf("/api/teams/%d/datasources", s.ownerTeamID),
		map[string]any{"name": "repo", "type": "git", "type_values": map[string]any{
			"url": "https://example.com/repo.git", "branch": "main",
		}}))
	dsSync := s.createdJob(s.PostJSONWithClient(s.owner, fmt.Sprintf("/api/datasources/%d/sync", dsID), nil))
	dsEntries := s.list(s.admin, fmt.Sprintf("/api/auditentries?object=data_source:%d", dsID), 2)
	dsEntry := s.detail(s.owner, dsEntries.Items[0].ID)
	s.Equal(domainaudit.ActionExecute, dsEntry.Action)
	s.Nil(dsEntry.Diff)
	s.Equal(meta.EntityLink{EntityType: meta.EntityTypeDataSource, ID: dsID, Name: "repo"}, dsEntry.Context)
	s.Equal(dsSync, dsEntry.Job.ID)
	s.Equal("datasource_sync", dsEntry.Job.Workflow)
	s.JSONEq(fmt.Sprintf(`{"data_source_id":%d}`, dsID), string(dsEntry.Job.Arguments))

	providerTypeID := s.createdID(s.PostJSONWithClient(s.owner,
		fmt.Sprintf("/api/infras/%d/providertypes", s.infraID),
		map[string]any{"name": "aws", "link": "hashicorp/aws", "version": "1.0.0"}))
	ptEntriesPath := fmt.Sprintf("/api/auditentries?object=provider_type:%d", providerTypeID)
	s.Equal(domainaudit.ActionCreate, s.list(s.admin, ptEntriesPath, 1).Items[0].Action)
	s.exec(`UPDATE provider_types SET locked_by_job_id = NULL WHERE id = $1`, providerTypeID)
	ptSync := s.createdJob(s.PostJSONWithClient(s.owner,
		fmt.Sprintf("/api/providertypes/%d/schemasync", providerTypeID), nil))
	ptEntry := s.detail(s.owner, s.list(s.admin, ptEntriesPath, 2).Items[0].ID)
	s.Equal(domainaudit.ActionExecute, ptEntry.Action)
	s.Nil(ptEntry.Diff)
	s.Equal(meta.EntityLink{EntityType: meta.EntityTypeInfra, ID: s.infraID, Name: "core"}, ptEntry.Context)
	s.Equal(ptSync, ptEntry.Job.ID)
	s.Equal("provider_type_schema_sync", ptEntry.Job.Workflow)
	s.JSONEq(fmt.Sprintf(`{"provider_type_id":%d}`, providerTypeID), string(ptEntry.Job.Arguments))
	s.list(s.admin, "/api/auditentries?action=execute", 2)
}

func (s *AuditAPISuite) TestDeleteIncludesRelatedDeletions() {
	root := s.createBlock(s.scopeID, "root")
	child := s.createBlock(s.scopeID, "child")
	grandchild := s.createBlock(s.scopeID, "grandchild")
	unrelated := s.createBlock(s.scopeID, "unrelated")
	s.exec(`INSERT INTO dynamic_relations (type, src_block_id, dst_block_id)
		VALUES ('block-block', $1, $2), ('block-block', $3, $1)`, child, root, grandchild)

	s.check(s.DeleteWithClient(s.owner, fmt.Sprintf("/api/blocks/%d", root)), http.StatusNoContent)
	entry := s.detail(s.consumer, s.list(s.consumer, s.scopePath(), 5).Items[0].ID)
	s.Equal(root, entry.Object.ID)
	s.Equal(domainaudit.ActionDelete, entry.Action)
	s.Len(entry.Diff.Changes, 3)
	for id, name := range map[int64]string{child: "child", grandchild: "grandchild"} {
		change := s.change(entry, fmt.Sprintf("/block/%d", id))
		s.Equal("remove", change.Op)
		s.Nil(change.Value)
		s.JSONEq(mustJSON(meta.EntityLink{EntityType: meta.EntityTypeBlock, ID: id, Name: name}), mustJSON(change.Old))
		s.check(s.GetWithClient(s.owner, fmt.Sprintf("/api/blocks/%d", id)), http.StatusNotFound)
	}
	s.check(s.GetWithClient(s.owner, fmt.Sprintf("/api/blocks/%d", unrelated)), http.StatusOK)
	s.list(s.consumer, s.scopePath()+"?action=delete", 1)
	s.NotContains(mustJSON(entry), "initial-private")
}

func (s *AuditAPISuite) TestDetailedList() {
	authorizedBlockID := s.createBlock(s.scopeID, "authorized")
	authorizedID := s.list(
		s.admin, fmt.Sprintf("/api/auditentries?object=block:%d", authorizedBlockID), 1,
	).Items[0].ID
	emptyBlockID := s.createBlock(s.scopeID, "empty")
	emptyID := s.list(
		s.admin, fmt.Sprintf("/api/auditentries?object=block:%d", emptyBlockID), 1,
	).Items[0].ID
	s.exec(`UPDATE audit_entries SET details = '{"changes":[],"secret_changes":[]}' WHERE id = $1`, emptyID)
	executeID := s.createExecution(`{"block_ids":[]}`, []int64{s.ownerTeamID, s.consumerTeamID}, -100)
	forbiddenID := s.createExecution(`{"token":"not-visible"}`, []int64{s.ownerTeamID}, -101)

	metadata := s.list(s.consumer, s.scopePath(), 4)
	s.Equal(metadata.Items, s.list(s.consumer, s.scopePath()+"?detail=false", 4).Items)
	detailed := s.detailedList(s.consumer, s.scopePath()+"?detail=true", 4)
	byID := make(map[int64]domainaudit.Entry, len(detailed.Items))
	for _, entry := range detailed.Items {
		byID[entry.ID] = entry
	}
	for _, brief := range metadata.Items {
		entry := byID[brief.ID]
		if entry.Job != nil {
			job := *entry.Job
			job.Arguments = nil
			entry.Job = &job
		}
		s.Equal(brief, entry.BriefEntry)
	}

	for _, id := range []int64{authorizedID, emptyID, executeID} {
		entry := byID[id]
		s.Equal(domainaudit.DetailsStatusAvailable, entry.DetailsStatus)
		expected := s.detail(s.consumer, id)
		s.Equal(expected.Diff, entry.Diff)
		s.Equal(expected.Job, entry.Job)
	}
	s.Require().NotNil(byID[emptyID].Diff)
	s.Empty(byID[emptyID].Diff.Changes)
	s.Empty(byID[emptyID].Diff.SecretChanges)
	s.JSONEq(`{"block_ids":[]}`, string(byID[executeID].Job.Arguments))

	forbidden := byID[forbiddenID]
	s.Equal(domainaudit.DetailsStatusForbidden, forbidden.DetailsStatus)
	s.Nil(forbidden.Diff)
	s.Require().NotNil(forbidden.Job)
	s.Empty(forbidden.Job.Arguments)
	s.Equal("apply_planned", forbidden.Job.Workflow)
	s.check(s.GetWithClient(s.consumer, fmt.Sprintf("/api/auditentries/%d", forbiddenID)), http.StatusForbidden)
	s.check(s.GetWithClient(s.outsider, fmt.Sprintf("/api/auditentries/%d", authorizedID)), http.StatusForbidden)

	firstPage := s.detailedList(s.consumer, s.scopePath()+"?detail=true&size=2&page=1&sort=id", 4)
	s.Len(firstPage.Items, 2)
	s.False(firstPage.LastPage)
	secondPage := s.detailedList(s.consumer, s.scopePath()+"?detail=true&size=2&page=2&sort=id", 4)
	s.Len(secondPage.Items, 2)
	s.True(secondPage.LastPage)

	global := s.detailedList(s.admin, "/api/auditentries?detail=true", 4)
	for _, entry := range global.Items {
		s.Equal(domainaudit.DetailsStatusAvailable, entry.DetailsStatus)
		if entry.ID == forbiddenID {
			s.JSONEq(`{"token":"not-visible"}`, string(entry.Job.Arguments))
		}
	}
	teamPath := fmt.Sprintf("/api/teams/%d/auditentries?detail=true", s.ownerTeamID)
	for _, entry := range s.detailedList(s.owner, teamPath, 4).Items {
		s.Equal(domainaudit.DetailsStatusAvailable, entry.DetailsStatus)
	}
}

func (s *AuditAPISuite) createExecution(arguments string, ownerTeams []int64, riverJobID int64) int64 {
	jobID := s.insertID(
		`INSERT INTO jobs (workflow, status, river_job_id, arguments, output, started_by, owner_teams)
		VALUES ('apply_planned', 'pending', $1, $2, '{}', 'consumer', $3) RETURNING id`,
		riverJobID, arguments, ownerTeams,
	)
	return s.insertID(
		`INSERT INTO audit_entries
		(actor_id, actor_name, object_type, object_id, object_name, context_name,
		 action, job_name, job_id, details, owner_teams, context_scope, context_infra, context_team)
		VALUES ($1, 'consumer', 'infra_scope', $2, 'prod', 'prod',
			'execute', 'apply_planned', $3, $4, $5, $2, $6, $7) RETURNING id`,
		s.consumerID, s.scopeID, jobID, arguments, ownerTeams, s.infraID, s.ownerTeamID,
	)
}

func (s *AuditAPISuite) detailedList(client *http.Client, path string, total int) listResponse[domainaudit.Entry] {
	resp := s.GetWithClient(client, path)
	defer resp.Body.Close()
	s.Require().Equal(http.StatusOK, resp.StatusCode)
	payload, err := io.ReadAll(resp.Body)
	s.Require().NoError(err)
	s.NotContains(string(payload), `"owner_teams"`)
	var raw struct {
		Items []map[string]json.RawMessage `json:"items"`
	}
	s.Require().NoError(json.Unmarshal(payload, &raw))
	for _, item := range raw.Items {
		var action domainaudit.AuditAction
		var status domainaudit.DetailsStatus
		s.Require().NoError(json.Unmarshal(item["action"], &action))
		s.Require().NoError(json.Unmarshal(item["details_status"], &status))
		job, hasJob := item["job"]
		switch status {
		case domainaudit.DetailsStatusAvailable:
			if action == domainaudit.ActionExecute {
				s.Require().True(hasJob)
				var rawJob map[string]json.RawMessage
				s.Require().NoError(json.Unmarshal(job, &rawJob))
				s.Contains(rawJob, "arguments")
			} else {
				s.Contains(item, "diff")
			}
		case domainaudit.DetailsStatusForbidden:
			s.NotContains(item, "diff")
			if hasJob {
				var rawJob map[string]json.RawMessage
				s.Require().NoError(json.Unmarshal(job, &rawJob))
				s.NotContains(rawJob, "arguments")
			}
		default:
			s.Require().FailNow("missing or invalid details_status", string(item["details_status"]))
		}
	}
	var result listResponse[domainaudit.Entry]
	s.Require().NoError(json.Unmarshal(payload, &result))
	s.Equal(total, result.Total)
	return result
}

func (s *AuditAPISuite) TestReadPermissionsAndHistoricalAccess() {
	blockID := s.createBlock(s.scopeID, "network")
	s.createBlock(s.otherScopeID, "other")
	entry := s.list(s.consumer, s.scopePath(), 1).Items[0]
	var ownerTeams []int64
	s.Require().
		NoError(s.Pool.QueryRow(s.Ctx, `SELECT owner_teams FROM audit_entries WHERE id = $1`, entry.ID).Scan(&ownerTeams))
	s.ElementsMatch([]int64{s.ownerTeamID, s.consumerTeamID}, ownerTeams)
	s.list(s.owner, s.scopePath(), 1)
	s.list(s.admin, "/api/scopes/999999/auditentries", 0)
	s.check(s.GetWithClient(s.consumer, "/api/scopes/999999/auditentries"), http.StatusNotFound)
	s.list(s.admin, "/api/auditentries", 2)
	s.check(s.GetNoAuth("/api/auditentries"), http.StatusUnauthorized)
	s.check(s.GetNoAuth(s.scopePath()), http.StatusUnauthorized)
	s.check(s.GetNoAuth(fmt.Sprintf("/api/auditentries/%d", entry.ID)), http.StatusUnauthorized)
	s.check(s.GetWithClient(s.consumer, "/api/auditentries"), http.StatusForbidden)
	s.check(s.GetWithClient(s.outsider, s.scopePath()), http.StatusForbidden)
	s.check(
		s.GetWithClient(s.consumer, fmt.Sprintf("/api/scopes/%d/auditentries", s.otherScopeID)),
		http.StatusForbidden,
	)
	s.check(s.GetWithClient(s.outsider, fmt.Sprintf("/api/auditentries/%d", entry.ID)), http.StatusForbidden)
	// Context is not a scope route filter, so the path scope still bounds the results.
	s.list(s.consumer, s.scopePath()+fmt.Sprintf("?context_scope=%d&scope_id=%d", s.otherScopeID, s.otherScopeID), 1)

	s.exec(`UPDATE infra_scopes SET granted_to = NULL WHERE id = $1`, s.scopeID)
	s.detail(s.consumer, entry.ID)
	s.check(s.DeleteWithClient(s.owner, fmt.Sprintf("/api/blocks/%d", blockID)), http.StatusNoContent)
	s.detail(s.consumer, entry.ID)
	s.exec(`DELETE FROM team_users WHERE user_id = $1`, s.consumerID)
	s.check(s.GetWithClient(s.consumer, fmt.Sprintf("/api/auditentries/%d", entry.ID)), http.StatusForbidden)
	s.exec(`INSERT INTO team_users (user_id, team_id) VALUES ($1, $2)`, s.consumerID, s.consumerTeamID)
	s.exec(`DELETE FROM infra_scopes WHERE id = $1`, s.scopeID)
	s.check(s.GetWithClient(s.consumer, s.scopePath()), http.StatusNotFound)
	// Deleting the scope clears its link, so its history is listed by object instead of by scope.
	s.list(s.admin, s.scopePath(), 0)
	s.list(s.admin, fmt.Sprintf("/api/auditentries?object=block:%d", blockID), 2)
	s.exec(`DELETE FROM users WHERE id = $1`, s.ownerID)
	got := s.detail(s.consumer, entry.ID)
	s.Equal("owner", got.Actor.Name)
	s.Equal(meta.EntityLink{EntityType: meta.EntityTypeInfra, ID: s.infraID, Name: "core"}, got.Context)
	s.detail(s.admin, entry.ID)
	s.check(s.GetWithClient(s.admin, "/api/auditentries/999999"), http.StatusNotFound)
}

func (s *AuditAPISuite) TestImportAndApplyEachRecordOneExecution() {
	for i, blockIDs := range [][]int64{{11, 12}, {}} {
		args, err := json.Marshal(map[string]any{"scope_id": s.scopeID, "block_ids": blockIDs})
		s.Require().NoError(err)
		planID := s.insertID(
			`INSERT INTO jobs (workflow, status, river_job_id, arguments, output, started_by, owner_teams)
			VALUES ('calc_diff', 'completed', $1, $2, '{"digest":"AQID"}', 'owner', $3) RETURNING id`,
			-int64(i+1),
			args,
			[]int64{s.ownerTeamID, s.consumerTeamID},
		)
		resp := s.PostJSONWithClient(s.consumer, fmt.Sprintf("/api/scopes/%d/applyplanned", s.scopeID),
			map[string]any{"plan_job_id": planID})
		var jb struct {
			ID int64 `json:"id"`
		}
		s.Require().Equal(http.StatusOK, resp.StatusCode)
		s.Require().NoError(json.NewDecoder(resp.Body).Decode(&jb))
		resp.Body.Close()
		entries := s.list(
			s.admin,
			fmt.Sprintf("/api/auditentries?object=infra_scope:%d", s.scopeID),
			i+1,
		)
		entry := s.detail(s.consumer, entries.Items[0].ID)
		s.Equal(domainaudit.ActionExecute, entry.Action)
		s.Nil(entry.Diff)
		s.Equal(jb.ID, entry.Job.ID)
		s.Equal("apply_planned", entry.Job.Workflow)
		s.Equal(s.consumerID, entry.Actor.ID)
		s.Equal(meta.EntityTypeInfraScope, entry.Object.EntityType)
		s.Equal(s.scopeID, entry.Object.ID)
		s.Equal(meta.EntityTypeInfraScope, entry.Context.EntityType)
		s.Equal(s.scopeID, entry.Context.ID)
		s.JSONEq(
			fmt.Sprintf(`{"plan_job_id":%d,"block_ids":%s}`, planID, mustJSON(blockIDs)),
			string(entry.Job.Arguments),
		)
		s.NotContains(string(entry.Job.Arguments), "digest")
		s.exec(`UPDATE infra_scopes SET locked_by_job_id = NULL WHERE id = $1`, s.scopeID)
	}
	resp := s.PostJSONWithClient(s.owner, fmt.Sprintf("/api/scopes/%d/doimport", s.scopeID), map[string]any{
		"import_resources": []map[string]string{{"name": "aws_vpc.network", "id": "vpc-123"}},
	})
	var jb struct {
		ID int64 `json:"id"`
	}
	s.Require().Equal(http.StatusOK, resp.StatusCode)
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&jb))
	resp.Body.Close()
	entries := s.list(s.admin, fmt.Sprintf("/api/auditentries?object=infra_scope:%d", s.scopeID), 3)
	entry := s.detail(s.consumer, entries.Items[0].ID)
	s.Equal("do_import", entry.Job.Workflow)
	s.Nil(entry.Diff)
	s.Equal(jb.ID, entry.Job.ID)
	s.Equal(meta.EntityTypeInfraScope, entry.Context.EntityType)
	s.Equal(s.scopeID, entry.Context.ID)
	s.JSONEq(`{"import_resources":[{"name":"aws_vpc.network","id":"vpc-123"}]}`, string(entry.Job.Arguments))
	filtered := s.list(
		s.admin,
		fmt.Sprintf("/api/auditentries?action=execute&workflow=do_import&job=%d&q=do_import", jb.ID),
		1,
	)
	s.Equal(&domainaudit.Job{ID: jb.ID, Workflow: "do_import"}, filtered.Items[0].Job)
	s.exec(`UPDATE infra_scopes SET locked_by_job_id = NULL WHERE id = $1`, s.scopeID)
	s.createBlock(s.scopeID, "network")
	s.createBlock(s.otherScopeID, "other")
	s.check(s.PostJSONWithClient(s.owner, fmt.Sprintf("/api/scopes/%d/doimport", s.otherScopeID), map[string]any{
		"import_resources": []map[string]string{{"name": "aws_vpc.other", "id": "vpc-other"}},
	}), http.StatusOK)
	history := s.list(s.consumer, s.scopePath(), 4)
	s.Len(history.Items, 4)
	for _, item := range history.Items {
		s.Equal(meta.EntityTypeInfraScope, item.Context.EntityType)
		s.Equal(s.scopeID, item.Context.ID)
	}
	executions := s.list(s.consumer, s.scopePath()+"?action=execute&workflow=do_import", 1)
	s.Equal(&domainaudit.Job{ID: jb.ID, Workflow: "do_import"}, executions.Items[0].Job)
	otherHistory := s.list(s.owner, fmt.Sprintf("/api/scopes/%d/auditentries", s.otherScopeID), 2)
	s.Len(otherHistory.Items, 2)
	page := s.list(s.consumer, s.scopePath()+"?object_type=block&size=1", 1)
	s.Len(page.Items, 1)
	s.True(page.LastPage)
	s.list(s.consumer, s.scopePath()+"?context_infra=999999", 4)
	s.list(s.consumer, s.scopePath()+fmt.Sprintf("?object=infra_scope:%d", s.otherScopeID), 0)
	s.exec(`DELETE FROM jobs WHERE id = $1`, jb.ID)
	s.Equal(
		&domainaudit.Job{ID: jb.ID, Workflow: "do_import", Arguments: entry.Job.Arguments},
		s.detail(s.consumer, entry.ID).Job,
	)
	s.exec(`UPDATE infra_scopes SET granted_to = NULL WHERE id = $1`, s.scopeID)
	s.detail(s.consumer, entry.ID)
	s.exec(`DELETE FROM infra_scopes WHERE id = $1`, s.scopeID)
	s.Equal("prod", s.detail(s.consumer, entry.ID).Object.Name)
	s.Equal(
		meta.EntityLink{EntityType: meta.EntityTypeInfra, ID: s.infraID, Name: "core"},
		s.detail(s.consumer, entry.ID).Context,
	)
	s.check(s.GetWithClient(s.outsider, fmt.Sprintf("/api/auditentries/%d", entry.ID)), http.StatusForbidden)
}

func (s *AuditAPISuite) TestUserRoute() {
	netID := s.createBlock(s.scopeID, "net")
	otherID := s.createBlock(s.otherScopeID, "other")
	s.createExecution(`{"block_ids":[]}`, []int64{s.ownerTeamID, s.consumerTeamID}, -100)
	ownerPath := fmt.Sprintf("/api/users/%d/auditentries", s.ownerID)
	consumerPath := fmt.Sprintf("/api/users/%d/auditentries", s.consumerID)

	ownerEntries := s.list(s.owner, ownerPath, 2)
	s.Equal(ownerEntries.Items, s.list(s.admin, ownerPath, 2).Items)
	s.list(s.consumer, consumerPath, 1)
	s.list(s.admin, "/api/users/999999/auditentries", 0)
	s.list(s.owner, ownerPath+"?actor=invalid", 2)
	s.list(s.owner, ownerPath+"?action=create", 2)
	s.list(s.owner, ownerPath+fmt.Sprintf("?object=block:%d", netID), 1)
	s.list(s.owner, ownerPath+fmt.Sprintf("?context_scope=%d", s.scopeID), 1)
	s.list(s.owner, ownerPath+"?context_scope=999999", 0)
	s.list(s.owner, ownerPath+"?q=net", 1)
	page := s.list(s.owner, ownerPath+"?size=1&page=2&sort=id", 2)
	s.Require().Len(page.Items, 1)
	s.Equal(otherID, page.Items[0].Object.ID)
	for _, entry := range s.detailedList(s.owner, ownerPath+"?detail=true", 2).Items {
		s.Equal(domainaudit.DetailsStatusAvailable, entry.DetailsStatus)
	}

	s.check(s.GetNoAuth(ownerPath), http.StatusUnauthorized)
	s.check(s.GetWithClient(s.outsider, ownerPath), http.StatusForbidden)
	s.check(s.GetWithClient(s.consumer, ownerPath), http.StatusForbidden)
	s.check(s.GetWithClient(s.outsider, "/api/users/999999/auditentries"), http.StatusForbidden)

	forbiddenID := s.createExecution(`{"token":"not-visible"}`, []int64{s.ownerTeamID}, -101)
	detailed := s.detailedList(s.consumer, consumerPath+"?detail=true", 2)
	s.Equal(domainaudit.DetailsStatusForbidden, detailed.Items[0].DetailsStatus)
	s.Equal(forbiddenID, detailed.Items[0].ID)
	s.Equal(domainaudit.DetailsStatusAvailable, detailed.Items[1].DetailsStatus)
	s.exec(`DELETE FROM users WHERE id = $1`, s.ownerID)
	s.list(s.admin, ownerPath, 2)
}

func (s *AuditAPISuite) TestTeamRoute() {
	netID := s.createBlock(s.scopeID, "net")
	otherID := s.createBlock(s.otherScopeID, "other")
	ownerPath := fmt.Sprintf("/api/teams/%d/auditentries", s.ownerTeamID)
	consumerPath := fmt.Sprintf("/api/teams/%d/auditentries", s.consumerTeamID)

	global := s.list(s.admin, fmt.Sprintf("/api/auditentries?context_team=%d", s.ownerTeamID), 2)
	team := s.list(s.owner, ownerPath, 2)
	s.Equal(global.Items, team.Items)
	s.list(s.admin, ownerPath, 2)
	s.list(s.consumer, consumerPath, 0)

	s.list(s.owner, ownerPath+fmt.Sprintf("?action=create&object=block:%d&object=block:%d", netID, otherID), 2)
	s.list(s.owner, ownerPath+fmt.Sprintf("?object=block:%d&object=infra_scope:%d", netID, netID), 1)
	s.list(s.owner, ownerPath+"?action=create&object_type=block&object_type=infra_scope", 2)
	s.check(s.GetWithClient(s.owner, ownerPath+"?object=block"), http.StatusUnprocessableEntity)
	s.list(s.owner, ownerPath+"?action=delete", 0)
	s.Len(s.list(s.owner, ownerPath+"?size=1", 2).Items, 1)
	s.list(s.owner, ownerPath+"?context_team=999999", 2)
	s.list(s.owner, ownerPath+fmt.Sprintf("?context_infra=%d", s.infraID), 2)
	s.list(s.owner, ownerPath+"?context_infra=999999", 0)

	s.check(s.GetNoAuth(ownerPath), http.StatusUnauthorized)
	s.check(s.GetWithClient(s.outsider, ownerPath), http.StatusForbidden)
	s.check(s.GetWithClient(s.consumer, ownerPath), http.StatusForbidden)
	s.check(s.GetWithClient(s.owner, "/api/teams/999999/auditentries"), http.StatusForbidden)
}

func (s *AuditAPISuite) TestContextLinksAndCurrentNames() {
	s.createBlock(s.scopeID, "net")
	blockEntry := s.list(s.admin, s.scopePath(), 1).Items[0]
	s.list(s.admin, fmt.Sprintf("/api/auditentries?context_scope=%d", s.scopeID), 1)
	s.list(s.admin, fmt.Sprintf("/api/auditentries?context_infra=%d", s.infraID), 1)
	s.list(s.admin, fmt.Sprintf("/api/auditentries?context_team=%d", s.ownerTeamID), 1)
	s.list(s.admin, fmt.Sprintf("/api/auditentries?context_team=%d", s.consumerTeamID), 0)

	s.check(s.PatchJSONWithClient(s.owner, fmt.Sprintf("/api/infras/%d", s.infraID), map[string]any{
		"name": "renamed", "executable": "/usr/bin/terraform",
	}), http.StatusOK)
	infraEntry := s.list(s.admin, fmt.Sprintf("/api/auditentries?object=infra:%d", s.infraID), 1).Items[0]
	s.list(s.admin, fmt.Sprintf("/api/auditentries?context_scope=%d", s.scopeID), 1)
	s.list(s.admin, fmt.Sprintf("/api/auditentries?context_infra=%d", s.infraID), 2)
	s.list(s.admin, fmt.Sprintf("/api/auditentries?context_team=%d", s.ownerTeamID), 2)

	s.exec(`UPDATE infras SET name = 'current' WHERE id = $1`, s.infraID)
	s.exec(`UPDATE infra_scopes SET name = 'staging' WHERE id = $1`, s.scopeID)
	infraLink := meta.EntityLink{EntityType: meta.EntityTypeInfra, ID: s.infraID, Name: "current"}
	got := s.detail(s.admin, infraEntry.ID)
	s.Equal(infraLink, got.Object)
	s.Equal(infraLink, got.Context)
	s.Equal(
		meta.EntityLink{EntityType: meta.EntityTypeInfraScope, ID: s.scopeID, Name: "staging"},
		s.detail(s.admin, blockEntry.ID).Context,
	)
	s.Equal(blockEntry.ID, s.list(s.admin, "/api/auditentries?q=staging", 1).Items[0].ID)
	s.list(s.admin, "/api/auditentries?q=current", 1)

	s.exec(`DELETE FROM infras WHERE id = $1`, s.infraID)
	teamLink := meta.EntityLink{EntityType: meta.EntityTypeTeam, ID: s.ownerTeamID, Name: "OWN"}
	got = s.detail(s.admin, infraEntry.ID)
	s.Equal("renamed", got.Object.Name)
	s.Equal(teamLink, got.Context)
	s.Equal(teamLink, s.detail(s.admin, blockEntry.ID).Context)
	s.list(s.admin, fmt.Sprintf("/api/auditentries?context_infra=%d", s.infraID), 0)
	s.list(s.admin, fmt.Sprintf("/api/auditentries?context_team=%d", s.ownerTeamID), 2)

	s.exec(`DELETE FROM teams WHERE id = $1`, s.ownerTeamID)
	s.Equal(meta.EntityLink{Name: "renamed"}, s.detail(s.admin, infraEntry.ID).Context)
	s.Equal(meta.EntityLink{Name: "prod"}, s.detail(s.admin, blockEntry.ID).Context)
	s.list(s.admin, "/api/auditentries", 2)
}

func (s *AuditAPISuite) TestCreatedAtRangeFilters() {
	createdAt := []time.Time{
		time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC),
	}
	for i, name := range []string{"first", "second", "third"} {
		blockID := s.createBlock(s.scopeID, name)
		s.exec(`UPDATE audit_entries SET created_at = $1 WHERE object_type = 'block' AND object_id = $2`,
			createdAt[i], blockID)
	}
	s.list(s.admin, "/api/auditentries?created_after=2026-01-15T00:00:00Z", 2)
	s.list(s.admin, "/api/auditentries?created_before=2026-02-15T00:00:00Z", 2)
	s.list(s.admin, "/api/auditentries?created_after=2026-01-15T00:00:00Z&created_before=2026-02-15T00:00:00Z", 1)
	// Bounds are inclusive and compared as absolute instants, so +01:00 at 01:00 equals 00:00Z.
	s.list(s.admin, "/api/auditentries?created_after=2026-02-01T00:00:00Z", 2)
	s.list(s.admin, "/api/auditentries?created_before=2026-02-01T00:00:00Z", 2)
	s.list(s.admin, "/api/auditentries?created_after=2026-02-01T01:00:00%2B01:00", 2)
	s.list(s.admin, "/api/auditentries?created_after=2026-02-01T00:00:00Z&created_before=2026-02-01T00:00:00Z", 1)
	s.list(s.consumer, s.scopePath()+"?created_after=2026-01-15T00:00:00Z", 2)
	s.list(s.admin, "/api/auditentries?created_after=", 3)
	s.check(s.GetWithClient(s.admin, "/api/auditentries?created_after=yesterday"), http.StatusBadRequest)
}

func (s *AuditAPISuite) TestIDFilters() {
	for _, name := range []string{"first", "second", "third"} {
		s.createBlock(s.scopeID, name)
	}
	all := s.list(s.admin, "/api/auditentries?sort=id", 3)
	firstID, thirdID := all.Items[0].ID, all.Items[2].ID
	query := fmt.Sprintf("?id=%d&id=%d&sort=id", firstID, thirdID)
	expected := []domainaudit.BriefEntry{all.Items[0], all.Items[2]}

	s.Equal(expected, s.list(s.admin, "/api/auditentries"+query, 2).Items)
	s.Equal(expected, s.list(s.consumer, s.scopePath()+query, 2).Items)
	teamPath := fmt.Sprintf("/api/teams/%d/auditentries", s.ownerTeamID)
	s.Equal(expected, s.list(s.owner, teamPath+query, 2).Items)
	s.list(s.admin, "/api/auditentries?id=999999", 0)
	s.check(s.GetWithClient(s.admin, "/api/auditentries?id=invalid"), http.StatusBadRequest)
}

func (s *AuditAPISuite) createBlock(scopeID int64, name string) int64 {
	resp := s.PostJSONWithClient(s.owner, "/api/blocks", map[string]any{
		"scope": scopeID, "name": name, "block_template": s.templateID,
		"values": map[string]any{"region": "eu", "token": "initial-private"},
	})
	defer resp.Body.Close()
	s.Require().Equal(http.StatusCreated, resp.StatusCode)
	var created struct {
		ID int64 `json:"id"`
	}
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
	return created.ID
}

func (s *AuditAPISuite) createdJob(resp *http.Response) int64 {
	s.Require().Equal(http.StatusOK, resp.StatusCode)
	defer resp.Body.Close()
	var jb struct {
		ID int64 `json:"id"`
	}
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&jb))
	return jb.ID
}

func md5Hex(data string) string {
	sum := md5.Sum([]byte(data))
	return hex.EncodeToString(sum[:])
}

func (s *AuditAPISuite) createdID(resp *http.Response) int64 {
	defer resp.Body.Close()
	s.Require().Equal(http.StatusCreated, resp.StatusCode)
	var created struct {
		ID int64 `json:"id"`
	}
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
	return created.ID
}

func (s *AuditAPISuite) list(client *http.Client, path string, total int) listResponse[domainaudit.BriefEntry] {
	resp := s.GetWithClient(client, path)
	defer resp.Body.Close()
	s.Require().Equal(http.StatusOK, resp.StatusCode)
	payload, err := io.ReadAll(resp.Body)
	s.Require().NoError(err)
	for _, field := range []string{
		`"details_status"`, `"diff"`, `"owner_teams"`, `"scope_id"`, `"changes"`, `"arguments"`, `"secret_changes"`,
	} {
		s.NotContains(string(payload), field)
	}
	var result listResponse[domainaudit.BriefEntry]
	s.Require().NoError(json.Unmarshal(payload, &result))
	s.Equal(total, result.Total)
	return result
}

func (s *AuditAPISuite) detail(client *http.Client, id int64) domainaudit.Entry {
	resp := s.GetWithClient(client, fmt.Sprintf("/api/auditentries/%d", id))
	defer resp.Body.Close()
	s.Require().Equal(http.StatusOK, resp.StatusCode)
	payload, err := io.ReadAll(resp.Body)
	s.Require().NoError(err)
	s.NotContains(string(payload), `"owner_teams"`)
	var raw struct {
		Diff struct {
			Changes []map[string]json.RawMessage `json:"changes"`
		} `json:"diff"`
	}
	s.Require().NoError(json.Unmarshal(payload, &raw))
	for _, change := range raw.Diff.Changes {
		s.Contains(change, "old")
		s.Contains(change, "value")
	}
	var result domainaudit.Entry
	s.Require().NoError(json.Unmarshal(payload, &result))
	return result
}

func (s *AuditAPISuite) TestPatchValuesSurvivePersistenceAndResponses() {
	s.createBlock(s.scopeID, "network")
	entry := s.list(s.consumer, s.scopePath(), 1).Items[0]
	diff := `{"changes":[` +
		`{"op":"replace","path":"/block/1/id","old":9223372036854775806,"value":9223372036854775807},` +
		`{"op":"replace","path":"/block/1/nullable","old":null,"value":false},` +
		`{"op":"remove","path":"/block/1/removed","old":null,"value":null},` +
		`{"op":"add","path":"/block/1/added","old":null,"value":{"array":[null,0,""]}}` +
		`],"secret_changes":[]}`
	s.exec(`UPDATE audit_entries SET details = $1 WHERE id = $2`, diff, entry.ID)
	payload := mustJSON(s.detail(s.consumer, entry.ID).Diff)
	s.JSONEq(diff, payload)
	s.Contains(payload, `"old":9223372036854775806`)
	s.Contains(payload, `"value":9223372036854775807`)
	s.Contains(payload, `"old":null`)
	s.Contains(payload, `"value":false`)
}

func (s *AuditAPISuite) TestCreatedEntryReadsBackWithJSONNumbers() {
	s.createBlock(s.scopeID, "network")
	entry := s.list(s.consumer, s.scopePath(), 1).Items[0]
	value := s.entryFromRepo(entry.ID).Diff.Changes[0].Value.(map[string]any)
	scope := value["scope"].(map[string]any)
	s.Equal(json.Number(fmt.Sprint(s.scopeID)), scope["id"])
}

func (s *AuditAPISuite) TestStoredChangeValuesReadBackAsJSONNumbers() {
	s.createBlock(s.scopeID, "network")
	entry := s.list(s.consumer, s.scopePath(), 1).Items[0]
	s.exec(`UPDATE audit_entries SET details = $1 WHERE id = $2`,
		`{"changes":[{"op":"replace","path":"/block/1/a","old":{"n":1.5},`+
			`"value":{"id":9007199254740993,"arr":[2,"s",null],"flag":true}}],"secret_changes":[]}`,
		entry.ID)
	got := s.entryFromRepo(entry.ID)
	s.Require().Len(got.Diff.Changes, 1)
	s.Equal(map[string]any{"n": json.Number("1.5")}, got.Diff.Changes[0].Old)
	s.Equal(map[string]any{
		"id":   json.Number("9007199254740993"),
		"arr":  []any{json.Number("2"), "s", nil},
		"flag": true,
	}, got.Diff.Changes[0].Value)
}

func (s *AuditAPISuite) entryFromRepo(id int64) domainaudit.Entry {
	conn, err := s.Pool.Acquire(s.Ctx)
	s.Require().NoError(err)
	defer conn.Release()
	entry, err := db.NewPgUoW(conn).AuditRepo().GetByID(s.Ctx, id)
	s.Require().NoError(err)
	return entry
}

func (s *AuditAPISuite) change(entry domainaudit.Entry, path string) domainaudit.Change {
	for _, change := range entry.Diff.Changes {
		if change.Path == path {
			return change
		}
	}
	s.Require().FailNow("missing audit change", path)
	return domainaudit.Change{}
}

func (s *AuditAPISuite) scopePath() string {
	return fmt.Sprintf("/api/scopes/%d/auditentries", s.scopeID)
}

func (s *AuditAPISuite) check(resp *http.Response, status int) {
	defer resp.Body.Close()
	s.Require().Equal(status, resp.StatusCode)
}

func (s *AuditAPISuite) insertID(query string, args ...any) int64 {
	var id int64
	s.Require().NoError(s.Pool.QueryRow(s.Ctx, query, args...).Scan(&id))
	return id
}

func (s *AuditAPISuite) exec(query string, args ...any) {
	_, err := s.Pool.Exec(s.Ctx, query, args...)
	s.Require().NoError(err)
}

func mustJSON(value any) string {
	data, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return string(data)
}

func TestAuditAPISuite(t *testing.T) { suite.Run(t, new(AuditAPISuite)) }
