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

	domblock "github.com/amyasnikov/ibf/internal/domain/block"
	"github.com/amyasnikov/ibf/internal/domain/datasource"

	domaininfra "github.com/amyasnikov/ibf/internal/domain/infra"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/domain/provider"
	"github.com/amyasnikov/ibf/internal/infra/db"
	"github.com/amyasnikov/ibf/tests/integration/helpers"
)

type BlockAPISuite struct {
	helpers.APISuite
	http           httpHelpers
	teamID         int64
	infraID        int64
	scopeID        int64
	dataSourceID   int64
	providerTypeID int64
	providerID     int64
}

func (s *BlockAPISuite) SetupTest() {
	s.TruncateTables(
		"saved_filters",
		"dynamic_relations",
		"blocks",
		"block_templates",
		"providers",
		"data_files",
		"data_sources",
		"provider_types",
		"infra_scopes",
		"infras",
		"teams",
	)
	s.teamID = s.createTeam()
	s.infraID = s.createInfra("core")
	s.scopeID = s.createScope("prod", "prd_")
	s.dataSourceID = s.createDataSource("modules")
	s.providerTypeID = s.createProviderType("aws", "hashicorp/aws", "1.2.3")
	s.providerID = s.createProvider("aws-main", s.providerTypeID)
	s.http = newHTTPHelpers(&s.Suite, s.BaseURL)
}

func (s *BlockAPISuite) TestCreateBlockHappyPathCreatesDynamicRelations() {
	ctx := context.Background()
	targetTemplate := s.createBlockTemplate(ctx, "network", []domblock.Field{})
	targetBlockID := s.createBlockViaRepo(ctx, "network", targetTemplate, map[string]any{})
	sourceTemplate := s.createBlockTemplate(ctx, "database", []domblock.Field{
		domblock.StringField{BaseField: domblock.BaseField{Name: "region", Mode: domblock.FieldModeRequired}},
		domblock.ProviderField{
			BaseField:      domblock.BaseField{Name: "provider", Mode: domblock.FieldModeRequired},
			ProviderTypeID: s.providerTypeID,
			ProviderAlias:  "aws",
		},
		domblock.BlockField{
			BaseField:       domblock.BaseField{Name: "parent", Mode: domblock.FieldModeRequired},
			BlockTemplateID: targetTemplate.ID,
			BlockAccessor:   "outputs.id",
		},
	})

	resp := s.http.postJSON("/api/blocks", map[string]any{
		"scope":          s.scopeID,
		"name":           "database",
		"block_template": sourceTemplate.ID,
		"status":         "applied",
		"values": map[string]any{
			"region":   "eu-central-1",
			"provider": s.providerID,
			"parent":   targetBlockID,
		},
	})
	defer resp.Body.Close()

	s.Equal(http.StatusCreated, resp.StatusCode)
	var created blockCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
	s.NotZero(created.ID)
	s.Equal("database", created.Name)

	got := s.fetchBlock(created.ID)
	s.Equal("database", got.Name)
	s.Equal(domblock.BlockStatusNew, got.Status)
	s.False(got.OwnerManaged)
	s.Equal(jsonLink{ID: s.scopeID, Name: "prod"}, got.Scope)
	s.Equal(jsonLink{ID: s.infraID, Name: "core"}, got.Infra)
	s.Equal(sourceTemplate.ID, got.BlockTemplate.ID)
	s.JSONEq(
		fmt.Sprintf(`{"region":"eu-central-1","provider":%d,"parent":%d}`, s.providerID, targetBlockID),
		string(got.Values),
	)
	s.Empty(got.DefinedSecrets)
	s.NotNil(got.DefinedSecrets)
	s.Equal(2, s.countDynamicRelations(created.ID))
	s.True(s.hasProviderRelation(created.ID, s.providerID))
	s.True(s.hasBlockRelation(created.ID, targetBlockID))
}

func (s *BlockAPISuite) TestCreateBlockStoresUnsetOptionalValuesAsNull() {
	ctx := context.Background()
	targetTemplate := s.createBlockTemplate(ctx, "network", []domblock.Field{})
	tmpl := s.createBlockTemplate(ctx, "database", []domblock.Field{
		domblock.StringField{
			BaseField: domblock.BaseField{Name: "region", Mode: domblock.FieldModeOptional},
			Default:   new("eu-central-1"),
		},
		domblock.NumberField{
			BaseField: domblock.BaseField{Name: "replicas", Mode: domblock.FieldModeOptional},
			Default:   new(float64(2)),
		},
		domblock.BooleanField{
			BaseField: domblock.BaseField{Name: "enabled", Mode: domblock.FieldModeOptional},
			Default:   new(true),
		},
		domblock.ProviderField{
			BaseField:      domblock.BaseField{Name: "provider", Mode: domblock.FieldModeOptional},
			ProviderTypeID: s.providerTypeID,
		},
		domblock.BlockField{
			BaseField:       domblock.BaseField{Name: "parent", Mode: domblock.FieldModeOptional},
			BlockTemplateID: targetTemplate.ID,
			BlockAccessor:   "outputs.id",
		},
	})

	resp := s.http.postJSON("/api/blocks", blockCreateRequest{
		ScopeID:         s.scopeID,
		Name:            "database",
		BlockTemplateID: tmpl.ID,
		Values:          map[string]any{},
	})
	defer resp.Body.Close()

	s.Equal(http.StatusCreated, resp.StatusCode)
	var created blockCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
	s.JSONEq(
		`{"region":null,"replicas":null,"enabled":null,"provider":null,"parent":null}`,
		string(s.fetchBlock(created.ID).Values),
	)
	s.Zero(s.countDynamicRelations(created.ID))
}

func (s *BlockAPISuite) TestCreateBlockValidationFailed() {
	ctx := context.Background()
	tmpl := s.createBlockTemplate(ctx, "network", []domblock.Field{})
	resp := s.http.postJSON("/api/blocks", blockCreateRequest{
		ScopeID:         s.scopeID,
		Name:            "invalid name",
		BlockTemplateID: tmpl.ID,
		Values:          map[string]any{},
	})
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertBlockError(resp, "validation")
}

func (s *BlockAPISuite) TestGetBlockByID() {
	ctx := context.Background()
	tmpl := s.createBlockTemplate(ctx, "network", []domblock.Field{
		domblock.StringField{BaseField: domblock.BaseField{Name: "region", Mode: domblock.FieldModeOptional}},
		domblock.StringField{
			BaseField: domblock.BaseField{Name: "token", Mode: domblock.FieldModeOptional},
			Secret:    true,
		},
	})
	id := s.createBlockViaRepo(ctx, "network", tmpl, map[string]any{"region": "eu", "token": "secret"})

	got := s.fetchBlock(id)
	s.Equal("network", got.Name)
	s.Equal(domblock.BlockStatusNew, got.Status)
	s.Equal(s.scopeID, got.Scope.ID)
	s.Equal(tmpl.ID, got.BlockTemplate.ID)
	s.JSONEq(`{"region":"eu"}`, string(got.Values))
	s.Equal([]string{"/token"}, got.DefinedSecrets)
	s.JSONEq(`{}`, string(got.Outputs))
}

func (s *BlockAPISuite) TestBlockOutputsAreReadOnly() {
	ctx := context.Background()
	tmpl := s.createBlockTemplate(ctx, "network", []domblock.Field{})
	id := s.createBlockViaRepo(ctx, "network", tmpl, map[string]any{})
	_, err := s.Pool.Exec(ctx, `UPDATE blocks SET outputs = '{"id":"vpc-1"}' WHERE id = $1`, id)
	s.Require().NoError(err)

	resp := s.http.patchJSON(fmt.Sprintf("/api/blocks/%d", id), map[string]any{
		"name":    "network-new",
		"outputs": map[string]any{"id": "forged"},
	})
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	got := s.fetchBlock(id)
	s.Equal("network-new", got.Name)
	s.JSONEq(`{"id":"vpc-1"}`, string(got.Outputs))
}

func (s *BlockAPISuite) TestUpdateBlockHappyPathReplacesDynamicRelations() {
	ctx := context.Background()
	targetTemplate := s.createBlockTemplate(ctx, "network", []domblock.Field{})
	firstTargetID := s.createBlockViaRepo(ctx, "network", targetTemplate, map[string]any{})
	secondTargetID := s.createBlockViaRepo(ctx, "network-backup", targetTemplate, map[string]any{})
	secondProviderID := s.createProvider("aws-backup", s.providerTypeID)
	sourceTemplate := s.createBlockTemplate(ctx, "database", []domblock.Field{
		domblock.ProviderField{
			BaseField:      domblock.BaseField{Name: "provider", Mode: domblock.FieldModeOptional},
			ProviderTypeID: s.providerTypeID,
			ProviderAlias:  "aws",
		},
		domblock.BlockField{
			BaseField:       domblock.BaseField{Name: "parent", Mode: domblock.FieldModeOptional},
			BlockTemplateID: targetTemplate.ID,
			BlockAccessor:   "outputs.id",
		},
	})
	id := s.createBlockViaRepo(ctx, "database", sourceTemplate, map[string]any{
		"provider": s.providerID,
		"parent":   firstTargetID,
	})
	s.Equal(2, s.countDynamicRelations(id))
	s.setBlockStatus(ctx, id, domblock.BlockStatusApplied)

	newName := "database-new"
	resp := s.http.patchJSON(fmt.Sprintf("/api/blocks/%d", id), blockUpdateRequest{
		Name: &newName,
		Values: mapPtr(map[string]any{
			"provider": secondProviderID,
			"parent":   secondTargetID,
		}),
	})
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	got := s.fetchBlock(id)
	s.Equal("database-new", got.Name)
	s.Equal(domblock.BlockStatusChanged, got.Status)
	s.JSONEq(fmt.Sprintf(`{"provider":%d,"parent":%d}`, secondProviderID, secondTargetID), string(got.Values))
	s.Equal(2, s.countDynamicRelations(id))
	s.False(s.hasProviderRelation(id, s.providerID))
	s.False(s.hasBlockRelation(id, firstTargetID))
	s.True(s.hasProviderRelation(id, secondProviderID))
	s.True(s.hasBlockRelation(id, secondTargetID))
}

func (s *BlockAPISuite) TestCreateAndUpdateBlockRejectRelatedBlockWithDifferentTemplate() {
	ctx := context.Background()
	targetTemplate := s.createBlockTemplate(ctx, "network", []domblock.Field{})
	otherTemplate := s.createBlockTemplate(ctx, "cache", []domblock.Field{})
	targetID := s.createBlockViaRepo(ctx, "network", targetTemplate, map[string]any{})
	otherID := s.createBlockViaRepo(ctx, "cache", otherTemplate, map[string]any{})
	sourceTemplate := s.createBlockTemplate(ctx, "database", []domblock.Field{
		domblock.BlockField{
			BaseField:       domblock.BaseField{Name: "parent", Mode: domblock.FieldModeRequired},
			BlockTemplateID: targetTemplate.ID,
			BlockAccessor:   "outputs.id",
		},
	})
	expectedMessage := fmt.Sprintf("block must use block template %d", targetTemplate.ID)

	createResp := s.http.postJSON("/api/blocks", blockCreateRequest{
		ScopeID:         s.scopeID,
		Name:            "database",
		BlockTemplateID: sourceTemplate.ID,
		Values:          map[string]any{"parent": otherID},
	})
	defer createResp.Body.Close()
	s.Equal(http.StatusUnprocessableEntity, createResp.StatusCode)
	s.assertValuesSchemaError(createResp, "$.parent", expectedMessage)

	id := s.createBlockViaRepo(ctx, "database", sourceTemplate, map[string]any{"parent": targetID})
	updateResp := s.http.patchJSON(fmt.Sprintf("/api/blocks/%d", id), blockUpdateRequest{
		Values: mapPtr(map[string]any{"parent": otherID}),
	})
	defer updateResp.Body.Close()
	s.Equal(http.StatusUnprocessableEntity, updateResp.StatusCode)
	s.assertValuesSchemaError(updateResp, "$.parent", expectedMessage)
	s.JSONEq(fmt.Sprintf(`{"parent":%d}`, targetID), string(s.fetchBlock(id).Values))
}

func (s *BlockAPISuite) TestCreateAndUpdateBlockRejectProviderWithDifferentType() {
	ctx := context.Background()
	otherProviderTypeID := s.createProviderType("google", "hashicorp/google", "6.0.0")
	otherProviderID := s.createProvider("google-main", otherProviderTypeID)
	sourceTemplate := s.createBlockTemplate(ctx, "database", []domblock.Field{
		domblock.ProviderField{
			BaseField:      domblock.BaseField{Name: "provider", Mode: domblock.FieldModeRequired},
			ProviderTypeID: s.providerTypeID,
		},
	})
	expectedMessage := fmt.Sprintf("provider must have provider type %d", s.providerTypeID)

	createResp := s.http.postJSON("/api/blocks", blockCreateRequest{
		ScopeID:         s.scopeID,
		Name:            "database",
		BlockTemplateID: sourceTemplate.ID,
		Values:          map[string]any{"provider": otherProviderID},
	})
	defer createResp.Body.Close()
	s.Equal(http.StatusUnprocessableEntity, createResp.StatusCode)
	s.assertValuesSchemaError(createResp, "$.provider", expectedMessage)

	id := s.createBlockViaRepo(ctx, "database", sourceTemplate, map[string]any{"provider": s.providerID})
	updateResp := s.http.patchJSON(fmt.Sprintf("/api/blocks/%d", id), blockUpdateRequest{
		Values: mapPtr(map[string]any{"provider": otherProviderID}),
	})
	defer updateResp.Body.Close()
	s.Equal(http.StatusUnprocessableEntity, updateResp.StatusCode)
	s.assertValuesSchemaError(updateResp, "$.provider", expectedMessage)
	s.JSONEq(fmt.Sprintf(`{"provider":%d}`, s.providerID), string(s.fetchBlock(id).Values))
}

func (s *BlockAPISuite) TestCreateBlockReportsMissingRelationAtField() {
	ctx := context.Background()
	targetTemplate := s.createBlockTemplate(ctx, "network", []domblock.Field{})
	sourceTemplate := s.createBlockTemplate(ctx, "database", []domblock.Field{
		domblock.BlockField{
			BaseField:       domblock.BaseField{Name: "parent", Mode: domblock.FieldModeRequired},
			BlockTemplateID: targetTemplate.ID,
			BlockAccessor:   "outputs.id",
		},
	})

	resp := s.http.postJSON("/api/blocks", blockCreateRequest{
		ScopeID:         s.scopeID,
		Name:            "database",
		BlockTemplateID: sourceTemplate.ID,
		Values:          map[string]any{"parent": 999999},
	})
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertValuesSchemaError(resp, "$.parent", fmt.Sprintf("block 999999 not found in scope %d", s.scopeID))
}

func (s *BlockAPISuite) TestDeleteBlockHappyPath() {
	ctx := context.Background()
	tmpl := s.createBlockTemplate(ctx, "network", []domblock.Field{})
	id := s.createBlockViaRepo(ctx, "network", tmpl, map[string]any{})

	resp := s.http.delete(fmt.Sprintf("/api/blocks/%d", id))
	defer resp.Body.Close()
	s.Equal(http.StatusNoContent, resp.StatusCode)

	check := s.http.get(fmt.Sprintf("/api/blocks/%d", id))
	defer check.Body.Close()
	s.Equal(http.StatusNotFound, check.StatusCode)
}

func (s *BlockAPISuite) TestListBlocksByScopePaginationAndSearch() {
	ctx := context.Background()
	tmpl := s.createBlockTemplate(ctx, "network", []domblock.Field{})
	otherTemplate := s.createBlockTemplate(ctx, "database", []domblock.Field{})
	alphaID := s.createBlockViaRepo(ctx, "alpha", tmpl, map[string]any{})
	_ = s.createBlockViaRepo(ctx, "beta", tmpl, map[string]any{})
	_ = s.createBlockViaRepo(ctx, "gamma", tmpl, map[string]any{})
	_ = s.createBlockViaRepo(ctx, "alpha-other", otherTemplate, map[string]any{})

	firstPage := s.fetchBlocksPage(1, 2)
	secondPage := s.fetchBlocksPage(2, 2)
	s.False(firstPage.LastPage)
	s.Equal(4, firstPage.Total)
	s.Len(firstPage.Items, 2)
	s.True(secondPage.LastPage)
	s.Equal(4, secondPage.Total)
	s.Len(secondPage.Items, 2)

	filtered := s.fetchBlocksQuery(url.Values{
		"block_template": {fmt.Sprint(tmpl.ID)},
		"q":              {"alpha"},
		"page":           {"1"},
		"size":           {"10"},
	})
	s.Equal(1, filtered.Total)
	s.Require().Len(filtered.Items, 1)
	s.Equal("alpha", filtered.Items[0].Name)

	filtered = s.fetchBlocksQuery(url.Values{
		"block_template__in": {fmt.Sprint(tmpl.ID), "999999"},
		"name__regex":        {`^(alpha|gamma)$`},
	})
	s.Equal(2, filtered.Total)
	s.Require().Len(filtered.Items, 2)

	filtered = s.fetchBlocksQuery(url.Values{"id": {fmt.Sprint(alphaID)}})
	s.Equal(1, filtered.Total)
	s.Require().Len(filtered.Items, 1)
	s.Equal("alpha", filtered.Items[0].Name)
}

func (s *BlockAPISuite) TestListBlocksByStatus() {
	ctx := context.Background()
	tmpl := s.createBlockTemplate(ctx, "network", []domblock.Field{})
	firstAppliedID := s.createBlockViaRepo(ctx, "first-applied", tmpl, map[string]any{})
	secondAppliedID := s.createBlockViaRepo(ctx, "second-applied", tmpl, map[string]any{})
	_ = s.createBlockViaRepo(ctx, "new-block", tmpl, map[string]any{})
	s.setBlockStatus(ctx, firstAppliedID, domblock.BlockStatusApplied)
	s.setBlockStatus(ctx, secondAppliedID, domblock.BlockStatusApplied)

	filtered := s.fetchBlocksQuery(url.Values{
		"status": {string(domblock.BlockStatusApplied)},
	})
	s.Equal(2, filtered.Total)
	s.Require().Len(filtered.Items, 2)
	s.ElementsMatch([]int64{firstAppliedID, secondAppliedID}, []int64{filtered.Items[0].ID, filtered.Items[1].ID})
}

func (s *BlockAPISuite) TestListBlocksByValues() {
	ctx := context.Background()
	tmpl := s.createBlockTemplate(ctx, "network", []domblock.Field{})
	_ = s.createBlockViaRepo(ctx, "eu-prod", tmpl, map[string]any{
		"region": "eu-central-1",
		"tier":   "prod",
	})
	_ = s.createBlockViaRepo(ctx, "us-prod", tmpl, map[string]any{
		"region": "us-east-1",
		"tier":   "prod",
	})
	euDevID := s.createBlockViaRepo(ctx, "eu-dev", tmpl, map[string]any{
		"region": "eu-central-1",
		"tier":   "dev",
	})

	filtered := s.fetchBlocksQuery(url.Values{
		"values__region": {"eu-central-1", "us-east-1"},
		"values__tier":   {"dev"},
	})
	s.Equal(1, filtered.Total)
	s.Require().Len(filtered.Items, 1)
	s.Equal(euDevID, filtered.Items[0].ID)
}

func (s *BlockAPISuite) TestListBlocksBySavedFilter() {
	ctx := context.Background()
	tmpl := s.createBlockTemplate(ctx, "network", []domblock.Field{})
	_ = s.createBlockViaRepo(ctx, "eu-prod", tmpl, map[string]any{"region": "eu-central-1", "tier": "prod"})
	euDevID := s.createBlockViaRepo(ctx, "eu-dev", tmpl, map[string]any{"region": "eu-central-1", "tier": "dev"})
	usDevID := s.createBlockViaRepo(ctx, "us-dev", tmpl, map[string]any{"region": "us-east-1", "tier": "dev"})

	resp := s.http.postJSON("/api/savedfilters", map[string]any{
		"type": "block", "bound_to": s.scopeID, "name": "dev regions",
		"belongs_to_owner": true, "weight": 0,
		"filters": map[string]any{
			"values__region": []string{"eu-central-1", "us-east-1"},
			"values__tier":   "dev",
		},
	})
	defer resp.Body.Close()
	s.Require().Equal(http.StatusCreated, resp.StatusCode)
	var created struct {
		ID int64 `json:"id"`
	}
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))

	filtered := s.fetchBlocksQuery(url.Values{"saved_filter": {fmt.Sprint(created.ID)}})
	s.Equal(2, filtered.Total)
	s.Require().Len(filtered.Items, 2)
	s.ElementsMatch([]int64{euDevID, usDevID}, []int64{filtered.Items[0].ID, filtered.Items[1].ID})

	filtered = s.fetchBlocksQuery(url.Values{
		"saved_filter": {fmt.Sprint(created.ID)}, "name": {"eu-dev"}, "size": {"1"},
	})
	s.Equal(1, filtered.Total)
	s.Require().Len(filtered.Items, 1)
	s.Equal(euDevID, filtered.Items[0].ID)
}

func (s *BlockAPISuite) TestListBlocksByTemplate() {
	ctx := context.Background()
	firstTemplate := s.createBlockTemplate(ctx, "network", []domblock.Field{})
	secondTemplate := s.createBlockTemplate(ctx, "database", []domblock.Field{})
	_ = s.createBlockViaRepo(ctx, "network-a", firstTemplate, map[string]any{})
	_ = s.createBlockViaRepo(ctx, "network-b", firstTemplate, map[string]any{})
	_ = s.createBlockViaRepo(ctx, "database", secondTemplate, map[string]any{})

	got := s.fetchBlocksQuery(url.Values{"block_template": {fmt.Sprint(firstTemplate.ID)}})
	s.Equal(2, got.Total)
	s.Len(got.Items, 2)
	for i := range got.Items {
		s.Equal(firstTemplate.ID, got.Items[i].BlockTemplate.ID)
		s.Equal(domblock.BlockStatusNew, got.Items[i].Status)
	}
}

func (s *BlockAPISuite) TestListInfraBlocksAcrossScopes() {
	ctx := context.Background()
	tmpl := s.createBlockTemplate(ctx, "network", []domblock.Field{})
	prodID := s.createBlockViaRepo(ctx, "network", tmpl, map[string]any{})
	stageScopeID := s.createScopeInInfra(s.infraID, "stage", "stg_")
	stageID := s.createBlockInScope(ctx, s.infraID, stageScopeID, "network", tmpl, map[string]any{})
	devScopeID := s.createScopeInInfra(s.infraID, "dev", "dev_")
	devID := s.createBlockInScope(ctx, s.infraID, devScopeID, "network", tmpl, map[string]any{})
	otherInfraID := s.createInfra("other")
	otherTmpl := s.createBlockTemplateInInfra(ctx, otherInfraID, "network", []domblock.Field{})
	otherScopeID := s.createScopeInInfra(otherInfraID, "prod", "prd_")
	_ = s.createBlockInScope(ctx, otherInfraID, otherScopeID, "network", otherTmpl, map[string]any{})

	all := s.fetchBlocksQuery(url.Values{})
	s.Equal(3, all.Total)
	s.ElementsMatch([]int64{prodID, stageID, devID}, blockIDs(all.Items))
	for i := range all.Items {
		s.Equal(jsonLink{ID: s.infraID, Name: "core"}, all.Items[i].Infra)
	}

	byScope := s.fetchBlocksQuery(url.Values{"scope": {fmt.Sprint(stageScopeID)}})
	s.Equal(1, byScope.Total)
	s.Require().Len(byScope.Items, 1)
	s.Equal(stageID, byScope.Items[0].ID)
	s.Equal(jsonLink{ID: stageScopeID, Name: "stage"}, byScope.Items[0].Scope)

	byScopes := s.fetchBlocksQuery(url.Values{
		"scope__in": {fmt.Sprint(s.scopeID), fmt.Sprint(devScopeID), fmt.Sprint(otherScopeID)},
	})
	s.Equal(2, byScopes.Total)
	s.ElementsMatch([]int64{prodID, devID}, blockIDs(byScopes.Items))
}

func (s *BlockAPISuite) TestListBlocksIgnoresSavedFilterFromAnotherInfra() {
	ctx := context.Background()
	tmpl := s.createBlockTemplate(ctx, "network", []domblock.Field{})
	_ = s.createBlockViaRepo(ctx, "network", tmpl, map[string]any{})
	_ = s.createBlockViaRepo(ctx, "database", tmpl, map[string]any{})
	otherInfraID := s.createInfra("other")
	otherScopeID := s.createScopeInInfra(otherInfraID, "prod", "prd_")

	resp := s.http.postJSON("/api/savedfilters", map[string]any{
		"type": "block", "bound_to": otherScopeID, "name": "networks",
		"belongs_to_owner": true, "weight": 0,
		"filters": map[string]any{"name": "network"},
	})
	defer resp.Body.Close()
	s.Require().Equal(http.StatusCreated, resp.StatusCode)
	var created struct {
		ID int64 `json:"id"`
	}
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))

	got := s.fetchBlocksQuery(url.Values{"saved_filter": {fmt.Sprint(created.ID)}})
	s.Equal(2, got.Total)
}

func (s *BlockAPISuite) TestRemovedBlockRoutes() {
	for _, path := range []string{
		fmt.Sprintf("/api/scopes/%d/blocks", s.scopeID),
		"/api/blocktemplates/1/blocks",
	} {
		resp := s.http.get(path)
		resp.Body.Close()
		s.Equal(http.StatusNotFound, resp.StatusCode, path)
	}
}

func (s *BlockAPISuite) TestCreateBlockRequiresScope() {
	ctx := context.Background()
	tmpl := s.createBlockTemplate(ctx, "network", []domblock.Field{})
	resp := s.http.postJSON("/api/blocks", blockCreateRequest{
		Name:            "network",
		BlockTemplateID: tmpl.ID,
		Values:          map[string]any{},
	})
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertBlockError(resp, "validation")
}

func (s *BlockAPISuite) TestCreateBlockRejectsScopeFromAnotherInfra() {
	ctx := context.Background()
	tmpl := s.createBlockTemplate(ctx, "network", []domblock.Field{})
	otherInfraID := s.createInfra("other")
	otherScopeID := s.createScopeInInfra(otherInfraID, "prod", "prd_")

	resp := s.http.postJSON("/api/blocks", blockCreateRequest{
		ScopeID:         otherScopeID,
		Name:            "network",
		BlockTemplateID: tmpl.ID,
		Values:          map[string]any{},
	})
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertBlockError(resp, "validation")
}

func blockIDs(items []blockResponse) []int64 {
	ids := make([]int64, 0, len(items))
	for i := range items {
		ids = append(ids, items[i].ID)
	}
	return ids
}

type blockCreateRequest struct {
	ScopeID         int64          `json:"scope"`
	Name            string         `json:"name"`
	BlockTemplateID int64          `json:"block_template"`
	Values          map[string]any `json:"values"`
}

type blockUpdateRequest struct {
	Name   *string         `json:"name,omitempty"`
	Values *map[string]any `json:"values,omitempty"`
}

type blockCreateResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type blockResponse struct {
	OwnerManaged   bool                 `json:"owner_managed"`
	ID             int64                `json:"id"`
	Name           string               `json:"name"`
	Scope          jsonLink             `json:"scope"`
	Infra          jsonLink             `json:"infra"`
	BlockTemplate  jsonLink             `json:"block_template"`
	Values         json.RawMessage      `json:"values"`
	DefinedSecrets []string             `json:"defined_secrets"`
	Outputs        json.RawMessage      `json:"outputs"`
	Status         domblock.BlockStatus `json:"status"`
	CreatedAt      time.Time            `json:"created_at"`
	UpdatedAt      time.Time            `json:"updated_at"`
}

func (s *BlockAPISuite) fetchBlock(id int64) blockResponse {
	resp := s.http.get(fmt.Sprintf("/api/blocks/%d", id))
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var got blockResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *BlockAPISuite) fetchBlocksPage(page, size int) listResponse[blockResponse] {
	resp := s.http.get(
		fmt.Sprintf("/api/infras/%d/blocks?scope=%d&page=%d&size=%d", s.infraID, s.scopeID, page, size),
	)
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var got listResponse[blockResponse]
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *BlockAPISuite) fetchBlocksQuery(q url.Values) listResponse[blockResponse] {
	path := fmt.Sprintf("/api/infras/%d/blocks?%s", s.infraID, q.Encode())
	resp := s.http.get(path)
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var got listResponse[blockResponse]
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *BlockAPISuite) assertBlockError(resp *http.Response, expected string) {
	var errResp errorResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&errResp))
	s.Equal(expected, errResp.Category)
}

func (s *BlockAPISuite) assertValuesSchemaError(resp *http.Response, path, message string) {
	var errResp struct {
		Category string `json:"category"`
		Extra    struct {
			FieldErrors []struct {
				FieldName    string `json:"field_name"`
				SchemaErrors []struct {
					Message string `json:"message"`
					Path    string `json:"path"`
				} `json:"schema_errors"`
			} `json:"field_errors"`
		} `json:"extra"`
	}
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&errResp))
	s.Equal("validation", errResp.Category)
	s.Require().Len(errResp.Extra.FieldErrors, 1)
	s.Equal("values", errResp.Extra.FieldErrors[0].FieldName)
	s.Require().Len(errResp.Extra.FieldErrors[0].SchemaErrors, 1)
	s.Equal(path, errResp.Extra.FieldErrors[0].SchemaErrors[0].Path)
	s.Equal(message, errResp.Extra.FieldErrors[0].SchemaErrors[0].Message)
}

func (s *BlockAPISuite) createBlockTemplate(
	ctx context.Context,
	name string,
	fields []domblock.Field,
) domblock.BlockTemplate {
	return s.createBlockTemplateInInfra(ctx, s.infraID, name, fields)
}

func (s *BlockAPISuite) createBlockTemplateInInfra(
	ctx context.Context,
	infraID int64,
	name string,
	fields []domblock.Field,
) domblock.BlockTemplate {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	created, err := uow.BlockTemplateRepo().Create(ctx, infraID, domblock.BlockTemplate{
		Name:       name,
		FormFields: fields,
		Module: domblock.IaCModule{
			Path: "modules/" + name,
			Source: datasource.GenericDataSource{
				ID:   s.dataSourceID,
				Name: "modules",
			},
		},
	})
	s.Require().NoError(err)
	return created.Obj
}

func (s *BlockAPISuite) createBlockViaRepo(
	ctx context.Context,
	name string,
	tmpl domblock.BlockTemplate,
	values map[string]any,
) int64 {
	return s.createBlockInScope(ctx, s.infraID, s.scopeID, name, tmpl, values)
}

func (s *BlockAPISuite) createBlockInScope(
	ctx context.Context,
	infraID, scopeID int64,
	name string,
	tmpl domblock.BlockTemplate,
	values map[string]any,
) int64 {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	created, err := uow.BlockRepo().Create(ctx, scopeID, domblock.Block{
		Name:     name,
		Template: tmpl,
		Scope:    domblock.ScopeLink{ID: scopeID, Infra: meta.Link{ID: infraID}},
		Values:   values,
	})
	s.Require().NoError(err)
	return created.Obj.ID
}

func (s *BlockAPISuite) setBlockStatus(ctx context.Context, id int64, status domblock.BlockStatus) {
	_, err := s.Pool.Exec(ctx, "UPDATE blocks SET status = $1 WHERE id = $2", string(status), id)
	s.Require().NoError(err)
}

func (s *BlockAPISuite) createTeam() int64 {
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

func (s *BlockAPISuite) createInfra(name string) int64 {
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

func (s *BlockAPISuite) createScope(name, deduplicator string) int64 {
	return s.createScopeInInfra(s.infraID, name, deduplicator)
}

func (s *BlockAPISuite) createScopeInInfra(infraID int64, name, deduplicator string) int64 {
	row := s.Pool.QueryRow(
		s.Ctx,
		`INSERT INTO infra_scopes (infra_id, name, deduplicator)
		 VALUES ($1, $2, $3)
		 RETURNING id`,
		infraID,
		name,
		deduplicator,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *BlockAPISuite) createDataSource(name string) int64 {
	row := s.Pool.QueryRow(
		s.Ctx,
		"INSERT INTO data_sources (team_id, name, type, type_values) VALUES ($1, $2, $3, '{}') RETURNING id",
		s.teamID,
		name,
		datasource.DataSourceTypeLocal,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *BlockAPISuite) createProviderType(name, link, version string) int64 {
	row := s.Pool.QueryRow(
		s.Ctx,
		`INSERT INTO provider_types (infra_id, name, link, version)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id`,
		s.infraID,
		name,
		link,
		version,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *BlockAPISuite) createProvider(name string, providerTypeID int64) int64 {
	conn, err := s.Pool.Acquire(s.Ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	created, err := uow.ProviderRepo().Create(s.Ctx, s.infraID, provider.Provider{
		Name:   name,
		Values: json.RawMessage(`{}`),
		Type:   provider.ProviderType{ID: providerTypeID},
	})
	s.Require().NoError(err)
	return created.Obj.ID
}

func (s *BlockAPISuite) countDynamicRelations(sourceBlockID int64) int {
	row := s.Pool.QueryRow(
		s.Ctx,
		"SELECT COUNT(*) FROM dynamic_relations WHERE src_block_id = $1",
		sourceBlockID,
	)
	var count int
	s.Require().NoError(row.Scan(&count))
	return count
}

func (s *BlockAPISuite) hasProviderRelation(sourceBlockID, providerID int64) bool {
	row := s.Pool.QueryRow(
		s.Ctx,
		`SELECT EXISTS(
			SELECT 1 FROM dynamic_relations
			WHERE type = 'block-provider'
			  AND src_block_id = $1
			  AND dst_provider_id = $2
		)`,
		sourceBlockID,
		providerID,
	)
	var exists bool
	s.Require().NoError(row.Scan(&exists))
	return exists
}

func (s *BlockAPISuite) hasBlockRelation(sourceBlockID, targetBlockID int64) bool {
	row := s.Pool.QueryRow(
		s.Ctx,
		`SELECT EXISTS(
			SELECT 1 FROM dynamic_relations
			WHERE type = 'block-block'
			  AND src_block_id = $1
			  AND dst_block_id = $2
		)`,
		sourceBlockID,
		targetBlockID,
	)
	var exists bool
	s.Require().NoError(row.Scan(&exists))
	return exists
}

func mapPtr(values map[string]any) *map[string]any {
	return &values
}

func TestBlockAPISuite(t *testing.T) {
	suite.Run(t, new(BlockAPISuite))
}
