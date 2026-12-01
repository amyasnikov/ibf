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
	"github.com/amyasnikov/ibf/internal/domain/filevalidation"
	domaininfra "github.com/amyasnikov/ibf/internal/domain/infra"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/infra/db"
	"github.com/amyasnikov/ibf/tests/integration/helpers"
)

type BlockTemplateAPISuite struct {
	helpers.APISuite
	http           httpHelpers
	teamID         int64
	infraID        int64
	dataSourceID   int64
	providerTypeID int64
}

func (s *BlockTemplateAPISuite) SetupTest() {
	s.TruncateTables(
		"dynamic_relations",
		"block_templates",
		"infra_data_sources",
		"data_files",
		"data_sources",
		"provider_types",
		"infras",
		"teams",
	)
	s.teamID = s.createTeam()
	s.infraID = s.createInfra("core")
	s.dataSourceID = s.createDataSource("modules")
	s.providerTypeID = s.createProviderType("aws", "hashicorp/aws", "1.2.3")
	s.http = newHTTPHelpers(&s.Suite, s.BaseURL)
}

func (s *BlockTemplateAPISuite) TestCreateBlockTemplateHappyPath() {
	ctx := context.Background()
	targetID := s.createBlockTemplateViaRepo(ctx, "network", []domblock.Field{})
	body := blockTemplateCreateRequest{
		Name: "database",
		FormFields: []map[string]any{
			{"name": "region", "type": "string", "mode": "required"},
			{
				"name":           "aws",
				"type":           "provider",
				"mode":           "optional",
				"provider_type":  s.providerTypeID,
				"provider_alias": "aws",
			},
			{
				"name":           "vpc",
				"type":           "block",
				"mode":           "optional",
				"block_template": targetID,
				"block_accessor": "outputs.id",
			},
		},
		IaC: blockTemplateIaCRequest{
			DataSourceID: s.dataSourceID,
			Path:         "modules/database",
		},
	}
	resp := s.http.postJSON(fmt.Sprintf("/api/infras/%d/blocktemplates", s.infraID), body)
	defer resp.Body.Close()

	s.Equal(http.StatusCreated, resp.StatusCode)

	var created blockTemplateCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
	s.NotZero(created.ID)
	s.Equal("database", created.Name)

	got := s.fetchBlockTemplate(created.ID)
	s.Equal("database", got.Name)
	s.Equal(s.infraID, got.Infra.ID)
	s.Equal(s.dataSourceID, got.IaC.DataSource.ID)
	s.Equal("modules/database", got.IaC.Path)
	s.JSONEq(
		`[
			{"name":"region","type":"string","mode":"required"},
			{"name":"aws","type":"provider","mode":"optional","provider_type":`+fmt.Sprint(s.providerTypeID)+`,"provider_alias":"aws"},
			{"name":"vpc","type":"block","mode":"optional","block_template":`+fmt.Sprint(targetID)+`,"block_accessor":"outputs.id"}
		]`,
		string(got.FormFields),
	)
	s.Equal(2, s.countDynamicRelations(created.ID))
}

func (s *BlockTemplateAPISuite) TestUpdateBlockTemplateReplacesDynamicRelations() {
	ctx := context.Background()
	firstTargetID := s.createBlockTemplateViaRepo(ctx, "network", []domblock.Field{})
	secondTargetID := s.createBlockTemplateViaRepo(ctx, "cache", []domblock.Field{})
	secondProviderTypeID := s.createProviderType("google", "hashicorp/google", "6.0.0")
	id := s.createBlockTemplateViaRepo(ctx, "database", []domblock.Field{
		domblock.ProviderField{
			BaseField:      domblock.BaseField{Name: "aws", Mode: domblock.FieldModeOptional},
			ProviderTypeID: s.providerTypeID,
			ProviderAlias:  "aws",
		},
		domblock.BlockField{
			BaseField:       domblock.BaseField{Name: "vpc", Mode: domblock.FieldModeOptional},
			BlockTemplateID: firstTargetID,
			BlockAccessor:   "outputs.id",
		},
	})
	s.Equal(2, s.countDynamicRelations(id))

	resp := s.http.patchJSON(
		fmt.Sprintf("/api/blocktemplates/%d", id),
		blockTemplateUpdateRequest{
			FormFields: []map[string]any{
				{
					"name":           "google",
					"type":           "provider",
					"mode":           "optional",
					"provider_type":  secondProviderTypeID,
					"provider_alias": "google",
				},
				{
					"name":           "cache",
					"type":           "block",
					"mode":           "optional",
					"block_template": secondTargetID,
					"block_accessor": "outputs.id",
				},
			},
		},
	)
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)
	s.Equal(2, s.countDynamicRelations(id))
	s.False(s.hasProviderTypeRelation(id, s.providerTypeID))
	s.False(s.hasBlockTemplateRelation(id, firstTargetID))
	s.True(s.hasProviderTypeRelation(id, secondProviderTypeID))
	s.True(s.hasBlockTemplateRelation(id, secondTargetID))

	resp = s.http.patchJSON(
		fmt.Sprintf("/api/blocktemplates/%d", id),
		blockTemplateUpdateRequest{FormFields: []map[string]any{}},
	)
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)
	s.Equal(0, s.countDynamicRelations(id))
}

func (s *BlockTemplateAPISuite) TestCreateBlockTemplateValidationFailed() {
	body := blockTemplateCreateRequest{
		Name: "database",
		FormFields: []map[string]any{
			{
				"name":           "aws",
				"type":           "provider",
				"mode":           "optional",
				"provider_type":  int64(999),
				"provider_alias": "aws",
			},
		},
		IaC: blockTemplateIaCRequest{
			DataSourceID: s.dataSourceID,
			Path:         "modules/database",
		},
	}
	resp := s.http.postJSON(fmt.Sprintf("/api/infras/%d/blocktemplates", s.infraID), body)
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertBlockTemplateError(resp, "validation")
}

func (s *BlockTemplateAPISuite) TestBlockTemplateRequestsRejectNonObjectValidatorContext() {
	id := s.createBlockTemplateViaRepo(s.Ctx, "network", []domblock.Field{})
	validator := map[string]any{
		"type":         "javascript",
		"data_source":  s.dataSourceID,
		"path":         "validate.js",
		"user_context": []string{"unexpected"},
	}

	for _, resp := range []*http.Response{
		s.http.postJSON(fmt.Sprintf("/api/infras/%d/blocktemplates", s.infraID), map[string]any{
			"name":      "database",
			"iac":       blockTemplateIaCRequest{DataSourceID: s.dataSourceID, Path: "modules/database"},
			"validator": validator,
		}),
		s.http.patchJSON(fmt.Sprintf("/api/blocktemplates/%d", id), map[string]any{"validator": validator}),
	} {
		defer resp.Body.Close()
		s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
		var got errorResponse
		s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
		s.Equal("validation", got.Category)
		s.Require().Len(got.Extra.FieldErrors, 1)
		s.Equal("validator.user_context", got.Extra.FieldErrors[0].FieldName)
	}
}

func (s *BlockTemplateAPISuite) TestCreateBlockTemplateRejectsInvalidIaCPath() {
	for name, path := range map[string]string{
		"empty":    "",
		"absolute": "/tmp/module",
		"escaping": "../module",
	} {
		s.Run(name, func() {
			body := blockTemplateCreateRequest{
				Name:       "database",
				FormFields: []map[string]any{},
				IaC: blockTemplateIaCRequest{
					DataSourceID: s.dataSourceID,
					Path:         path,
				},
			}
			resp := s.http.postJSON(fmt.Sprintf("/api/infras/%d/blocktemplates", s.infraID), body)
			defer resp.Body.Close()

			s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
			s.assertBlockTemplateError(resp, "validation")
		})
	}
}

func (s *BlockTemplateAPISuite) TestCreateBlockTemplateRejectsMissingValidatorFile() {
	body := blockTemplateCreateRequest{
		Name:       "database",
		FormFields: []map[string]any{},
		Validator: &blockTemplateValidatorRequest{
			Type:         "javascript",
			DataSourceID: s.dataSourceID,
			Path:         "missing.js",
		},
		IaC: blockTemplateIaCRequest{
			DataSourceID: s.dataSourceID,
			Path:         "modules/database",
		},
	}
	resp := s.http.postJSON(fmt.Sprintf("/api/infras/%d/blocktemplates", s.infraID), body)
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertBlockTemplateError(resp, "validation")
}

func (s *BlockTemplateAPISuite) TestUpdateBlockTemplateRejectsMissingValidatorFile() {
	ctx := context.Background()
	id := s.createBlockTemplateViaRepo(ctx, "database", []domblock.Field{})

	resp := s.http.patchJSON(
		fmt.Sprintf("/api/blocktemplates/%d", id),
		map[string]any{
			"validator": map[string]any{
				"type":        "javascript",
				"data_source": s.dataSourceID,
				"path":        "missing.js",
			},
		},
	)
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertBlockTemplateError(resp, "validation")
}

func (s *BlockTemplateAPISuite) TestCreateBlockTemplateRejectsInvalidFormFieldsJSON() {
	tests := []struct {
		name       string
		formFields any
	}{
		{name: "null", formFields: nil},
		{name: "empty string", formFields: ""},
	}

	for _, test := range tests {
		s.Run(test.name, func() {
			body := map[string]any{
				"name":        "database",
				"form_fields": test.formFields,
				"iac": map[string]any{
					"data_source": s.dataSourceID,
					"path":        "modules/database",
				},
			}

			resp := s.http.postJSON(fmt.Sprintf("/api/infras/%d/blocktemplates", s.infraID), body)
			defer resp.Body.Close()

			s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
			s.assertBlockTemplateError(resp, "validation")
		})
	}
}

func (s *BlockTemplateAPISuite) TestListBlockTemplatesPaginationAndSearch() {
	ctx := context.Background()
	networkID := s.createBlockTemplateViaRepo(ctx, "network", []domblock.Field{})
	_ = s.createBlockTemplateViaRepo(ctx, "database", []domblock.Field{})
	_ = s.createBlockTemplateViaRepo(ctx, "cache", []domblock.Field{})

	firstPage := s.fetchBlockTemplatesPage(1, 2)
	secondPage := s.fetchBlockTemplatesPage(2, 2)

	s.False(firstPage.LastPage)
	s.Equal(3, firstPage.Total)
	s.Len(firstPage.Items, 2)

	s.True(secondPage.LastPage)
	s.Equal(3, secondPage.Total)
	s.Len(secondPage.Items, 1)

	filtered := s.fetchBlockTemplatesQuery(url.Values{"q": {"data"}, "page": {"1"}, "size": {"10"}})
	s.Equal(1, filtered.Total)
	s.Require().Len(filtered.Items, 1)
	s.Equal("database", filtered.Items[0].Name)

	filtered = s.fetchBlockTemplatesQuery(url.Values{"id": {fmt.Sprint(networkID)}})
	s.Equal(1, filtered.Total)
	s.Require().Len(filtered.Items, 1)
	s.Equal("network", filtered.Items[0].Name)
}

func (s *BlockTemplateAPISuite) TestListBlockTemplatesOmitsHeavyFields() {
	ctx := context.Background()
	s.createDataFile("validate.js", []byte("function validate(values, context) { return null; }"))
	validator, err := filevalidation.NewFileValidator(
		filevalidation.ValidatorTypeJS,
		meta.Link{ID: s.dataSourceID, Name: "modules"},
		"validate.js",
		[]byte("function validate(values, context) { return null; }"),
		filevalidation.ValidationContext{UserContext: map[string]any{"env": "prod"}},
	)
	s.Require().NoError(err)
	id := s.createBlockTemplateWithValidatorViaRepo(
		ctx,
		"database",
		[]domblock.Field{
			domblock.StringField{BaseField: domblock.BaseField{Name: "region", Mode: domblock.FieldModeOptional}},
		},
		validator,
	)

	resp := s.http.get(fmt.Sprintf("/api/infras/%d/blocktemplates?page=1&size=10", s.infraID))
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var page listResponse[map[string]json.RawMessage]
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&page))
	s.Require().Len(page.Items, 1)
	_, hasFormFields := page.Items[0]["form_fields"]
	s.False(hasFormFields)
	var formFieldCount int
	s.Require().NoError(json.Unmarshal(page.Items[0]["form_field_count"], &formFieldCount))
	s.Equal(1, formFieldCount)
	validatorPayload := map[string]json.RawMessage{}
	s.Require().NoError(json.Unmarshal(page.Items[0]["validator"], &validatorPayload))
	_, hasContext := validatorPayload["user_context"]
	s.False(hasContext)

	detail := s.fetchBlockTemplate(id)
	s.NotEmpty(detail.FormFields)
	detailValidator := struct {
		DataSource  jsonLink       `json:"data_source"`
		Path        string         `json:"path"`
		UserContext map[string]any `json:"user_context"`
	}{}
	s.Require().NoError(json.Unmarshal(detail.Validator, &detailValidator))
	s.Equal(s.dataSourceID, detailValidator.DataSource.ID)
	s.Equal("validate.js", detailValidator.Path)
	s.Equal(map[string]any{"env": "prod"}, detailValidator.UserContext)
}

func (s *BlockTemplateAPISuite) TestDeleteBlockTemplateHappyPath() {
	ctx := context.Background()
	id := s.createBlockTemplateViaRepo(ctx, "network", []domblock.Field{})

	resp := s.http.delete(fmt.Sprintf("/api/blocktemplates/%d", id))
	defer resp.Body.Close()
	s.Equal(http.StatusNoContent, resp.StatusCode)

	check := s.http.get(fmt.Sprintf("/api/blocktemplates/%d", id))
	defer check.Body.Close()
	s.Equal(http.StatusNotFound, check.StatusCode)
}

type blockTemplateCreateRequest struct {
	Name       string                         `json:"name"`
	FormFields []map[string]any               `json:"form_fields"`
	Validator  *blockTemplateValidatorRequest `json:"validator,omitempty"`
	IaC        blockTemplateIaCRequest        `json:"iac"`
}

type blockTemplateUpdateRequest struct {
	Name       *string                        `json:"name,omitempty"`
	FormFields []map[string]any               `json:"form_fields"`
	Validator  *blockTemplateValidatorRequest `json:"validator,omitempty"`
	IaC        *blockTemplateIaCRequest       `json:"iac,omitempty"`
}

type blockTemplateValidatorRequest struct {
	Type         string         `json:"type"`
	DataSourceID int64          `json:"data_source"`
	Path         string         `json:"path"`
	UserContext  map[string]any `json:"user_context,omitempty"`
}

type blockTemplateIaCRequest struct {
	DataSourceID int64  `json:"data_source"`
	Path         string `json:"path"`
}

type blockTemplateCreateResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type blockTemplateResponse struct {
	ID         int64                    `json:"id"`
	Infra      jsonLink                 `json:"infra"`
	Name       string                   `json:"name"`
	FormFields json.RawMessage          `json:"form_fields"`
	Validator  json.RawMessage          `json:"validator"`
	IaC        blockTemplateIaCResponse `json:"iac"`
	CreatedAt  time.Time                `json:"created_at"`
	UpdatedAt  time.Time                `json:"updated_at"`
}

type blockTemplateIaCResponse struct {
	DataSource jsonLink `json:"data_source"`
	Path       string   `json:"path"`
}

func (s *BlockTemplateAPISuite) fetchBlockTemplate(id int64) blockTemplateResponse {
	resp := s.http.get(fmt.Sprintf("/api/blocktemplates/%d", id))
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var got blockTemplateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *BlockTemplateAPISuite) fetchBlockTemplatesPage(page, size int) listResponse[blockTemplateResponse] {
	resp := s.http.get(fmt.Sprintf("/api/infras/%d/blocktemplates?page=%d&size=%d", s.infraID, page, size))
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var got listResponse[blockTemplateResponse]
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *BlockTemplateAPISuite) fetchBlockTemplatesQuery(q url.Values) listResponse[blockTemplateResponse] {
	path := fmt.Sprintf("/api/infras/%d/blocktemplates?%s", s.infraID, q.Encode())
	resp := s.http.get(path)
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var got listResponse[blockTemplateResponse]
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *BlockTemplateAPISuite) assertBlockTemplateError(resp *http.Response, expected string) {
	var errResp errorResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&errResp))
	s.Equal(expected, errResp.Category)
}

func (s *BlockTemplateAPISuite) createBlockTemplateViaRepo(
	ctx context.Context,
	name string,
	fields []domblock.Field,
) int64 {
	return s.createBlockTemplateWithValidatorViaRepo(ctx, name, fields, nil)
}

func (s *BlockTemplateAPISuite) createBlockTemplateWithValidatorViaRepo(
	ctx context.Context,
	name string,
	fields []domblock.Field,
	validator domblock.Validator,
) int64 {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	created, err := uow.BlockTemplateRepo().Create(ctx, s.infraID, domblock.BlockTemplate{
		Name:       name,
		FormFields: fields,
		Validator:  validator,
		Module: domblock.IaCModule{
			Path: "modules/" + name,
			Source: datasource.GenericDataSource{
				ID:   s.dataSourceID,
				Name: "modules",
			},
		},
	})
	s.Require().NoError(err)

	refs := []int64{s.dataSourceID}
	if validator != nil {
		refs = append(refs, validator.GetDataSource().ID)
	}
	s.Require().NoError(uow.InfraRepo().ApplyDataSourceRefCountDelta(ctx, s.infraID, nil, refs))

	return created.Obj.ID
}

func (s *BlockTemplateAPISuite) createDataFile(path string, data []byte) int64 {
	df := datasource.DataFile{
		Path: path,
		Data: data,
	}
	s.Require().NoError(df.CalculateChecksum())
	row := s.Pool.QueryRow(
		s.Ctx,
		`INSERT INTO data_files (data_source_id, path, checksum, data)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id`,
		s.dataSourceID,
		df.Path,
		df.Checksum,
		df.Data,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *BlockTemplateAPISuite) createTeam() int64 {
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

func (s *BlockTemplateAPISuite) createInfra(name string) int64 {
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

func (s *BlockTemplateAPISuite) createDataSource(name string) int64 {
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

func (s *BlockTemplateAPISuite) createProviderType(name, link, version string) int64 {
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

func (s *BlockTemplateAPISuite) countDynamicRelations(sourceBlockTemplateID int64) int {
	row := s.Pool.QueryRow(
		s.Ctx,
		"SELECT COUNT(*) FROM dynamic_relations WHERE src_block_template_id = $1",
		sourceBlockTemplateID,
	)
	var count int
	s.Require().NoError(row.Scan(&count))
	return count
}

func (s *BlockTemplateAPISuite) hasProviderTypeRelation(sourceBlockTemplateID, providerTypeID int64) bool {
	row := s.Pool.QueryRow(
		s.Ctx,
		`SELECT EXISTS(
			SELECT 1 FROM dynamic_relations
			WHERE type = 'blocktemplate-providertype'
			  AND src_block_template_id = $1
			  AND dst_provider_type_id = $2
		)`,
		sourceBlockTemplateID,
		providerTypeID,
	)
	var exists bool
	s.Require().NoError(row.Scan(&exists))
	return exists
}

func (s *BlockTemplateAPISuite) hasBlockTemplateRelation(sourceBlockTemplateID, targetBlockTemplateID int64) bool {
	row := s.Pool.QueryRow(
		s.Ctx,
		`SELECT EXISTS(
			SELECT 1 FROM dynamic_relations
			WHERE type = 'blocktemplate-blocktemplate'
			  AND src_block_template_id = $1
			  AND dst_block_template_id = $2
		)`,
		sourceBlockTemplateID,
		targetBlockTemplateID,
	)
	var exists bool
	s.Require().NoError(row.Scan(&exists))
	return exists
}

func TestBlockTemplateAPISuite(t *testing.T) {
	suite.Run(t, new(BlockTemplateAPISuite))
}
