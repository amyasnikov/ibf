//go:build integration

package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	domblock "github.com/amyasnikov/iacinator/internal/domain/block"
	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/provider"
	"github.com/amyasnikov/iacinator/internal/infra/db"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/tests/integration/helpers"
)

type ProviderTypeRepositorySuite struct {
	helpers.DBSuite
	teamID       int64
	infraID      int64
	tenantID     int64
	dataSourceID int64
	lockUserID   int64
	lockJobID    int64
}

func (s *ProviderTypeRepositorySuite) SetupTest() {
	s.TruncateTables(
		"dynamic_relations",
		"blocks",
		"block_templates",
		"providers",
		"data_files",
		"data_sources",
		"jobs",
		"provider_types",
		"infra_tenants",
		"infras",
		"teams",
		"users",
	)
	s.lockUserID = s.createUser("locker")
	s.lockJobID = s.createLockJob()
	s.teamID = s.createTeam("TST", "Test Team")
	s.infraID = s.createInfra("core")
	s.tenantID = s.createTenant("prod", "prd_")
	s.dataSourceID = s.createDataSource("modules")
}

func (s *ProviderTypeRepositorySuite) TestCount() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderTypeRepository) {
		_, err := repo.Create(ctx, s.infraID, newProviderType("aws", "hashicorp/aws", "1.2.3"))
		s.Require().NoError(err)
		_, err = repo.Create(ctx, s.infraID, newProviderType("azure", "hashicorp/azurerm", "3.4.5"))
		s.Require().NoError(err)

		count, err := repo.Count(ctx, repository.WithInfraID(s.infraID))
		s.Require().NoError(err)
		s.Equal(2, count)
	})
}

func (s *ProviderTypeRepositorySuite) TestGetList() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderTypeRepository) {
		_, err := repo.Create(ctx, s.infraID, newProviderType("aws", "hashicorp/aws", "1.2.3"))
		s.Require().NoError(err)
		_, err = repo.Create(ctx, s.infraID, newProviderType("azure", "hashicorp/azurerm", "3.4.5"))
		s.Require().NoError(err)

		list, err := repo.GetList(
			ctx,
			repository.WithInfraID(s.infraID),
			repository.WithPage(1),
			repository.WithPageSize(10),
		)
		s.Require().NoError(err)
		s.Len(list.Items, 2)
	})
}

func (s *ProviderTypeRepositorySuite) TestGetByID() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderTypeRepository) {
		created, err := repo.Create(ctx, s.infraID, provider.ProviderType{
			Name:    "aws",
			Link:    "hashicorp/aws",
			Version: "1.2.3",
			Schema: provider.ProviderSchema{
				Provider: json.RawMessage(`{"title":"AWS"}`),
			},
		})
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal(created.Obj.ID, got.Obj.ID)
		s.Equal("aws", got.Obj.Name)
		s.Equal("hashicorp/aws", got.Obj.Link)
		s.Equal("1.2.3", got.Obj.Version)
		wantSchema, err := json.Marshal(provider.ProviderSchema{
			Provider: json.RawMessage(`{"title":"AWS"}`),
		})
		s.Require().NoError(err)
		gotSchema, err := json.Marshal(got.Obj.Schema)
		s.Require().NoError(err)
		s.JSONEq(string(wantSchema), string(gotSchema))
		s.Equal(s.infraID, got.GetLink("Infra").ID)
	})
}

func (s *ProviderTypeRepositorySuite) TestGetByIDNotFound() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderTypeRepository) {
		_, err := repo.GetByID(ctx, 999)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *ProviderTypeRepositorySuite) TestCreateDuplicateNameInSameInfra() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderTypeRepository) {
		_, err := repo.Create(ctx, s.infraID, newProviderType("aws", "hashicorp/aws", "1.2.3"))
		s.Require().NoError(err)

		_, err = repo.Create(ctx, s.infraID, newProviderType("aws", "hashicorp/awscc", "1.2.3"))
		s.Require().Error(err)
		meta.AssertDuplicateFieldError(s.T(), err, "Provider Type", "Name")
	})
}

func (s *ProviderTypeRepositorySuite) TestCreateDuplicateLinkVersionInSameInfra() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderTypeRepository) {
		_, err := repo.Create(ctx, s.infraID, newProviderType("aws", "hashicorp/aws", "1.2.3"))
		s.Require().NoError(err)

		_, err = repo.Create(ctx, s.infraID, newProviderType("aws-alt", "hashicorp/aws", "1.2.3"))
		s.Require().Error(err)
		meta.AssertDuplicateFieldError(s.T(), err, "Provider Type", "Version")
	})
}

func (s *ProviderTypeRepositorySuite) TestCreateSameLinkVersionInDifferentInfraAllowed() {
	ctx := context.Background()
	otherInfraID := s.createInfra("edge")
	s.withRepo(ctx, func(repo repository.ProviderTypeRepository) {
		_, err := repo.Create(ctx, s.infraID, newProviderType("aws", "hashicorp/aws", "1.2.3"))
		s.Require().NoError(err)

		_, err = repo.Create(ctx, otherInfraID, newProviderType("aws", "hashicorp/aws", "1.2.3"))
		s.Require().NoError(err)
	})
}

func (s *ProviderTypeRepositorySuite) TestUpdate() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderTypeRepository) {
		created, err := repo.Create(ctx, s.infraID, newProviderType("aws", "hashicorp/aws", "1.2.3"))
		s.Require().NoError(err)

		updated := created.Obj
		updated.Version = "1.2.4"
		updated.Schema = provider.ProviderSchema{
			Provider: json.RawMessage(`{"title":"Updated"}`),
		}
		err = repo.Update(ctx, updated)
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, updated.ID)
		s.Require().NoError(err)
		s.Equal("1.2.4", got.Obj.Version)
		wantUpd, err := json.Marshal(provider.ProviderSchema{
			Provider: json.RawMessage(`{"title":"Updated"}`),
		})
		s.Require().NoError(err)
		gotUpd, err := json.Marshal(got.Obj.Schema)
		s.Require().NoError(err)
		s.JSONEq(string(wantUpd), string(gotUpd))
	})
}

func (s *ProviderTypeRepositorySuite) TestUpdateFields() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderTypeRepository) {
		created, err := repo.Create(ctx, s.infraID, newProviderType("aws", "hashicorp/aws", "1.2.3"))
		s.Require().NoError(err)

		schemaPayload, err := json.Marshal(provider.ProviderSchema{
			Provider: json.RawMessage(`{"title":"AWS Schema"}`),
		})
		s.Require().NoError(err)
		err = repo.UpdateFields(
			ctx,
			created.Obj.ID,
			repository.Field{Name: "schema", Value: json.RawMessage(schemaPayload)},
		)
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		wantFld, err := json.Marshal(provider.ProviderSchema{
			Provider: json.RawMessage(`{"title":"AWS Schema"}`),
		})
		s.Require().NoError(err)
		gotFld, err := json.Marshal(got.Obj.Schema)
		s.Require().NoError(err)
		s.JSONEq(string(wantFld), string(gotFld))
	})
}

func (s *ProviderTypeRepositorySuite) TestLockedByJobID() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderTypeRepository) {
		created, err := repo.Create(ctx, s.infraID, newProviderType("aws", "hashicorp/aws", "1.2.3"))
		s.Require().NoError(err)

		err = repo.SetLockedByJobID(ctx, created.Obj.ID, s.lockJobID)
		s.Require().NoError(err)

		var lockedBy *int64
		err = s.Pool.QueryRow(
			ctx,
			`SELECT locked_by_job_id FROM provider_types WHERE id = $1`,
			created.Obj.ID,
		).Scan(&lockedBy)
		s.Require().NoError(err)
		s.Require().NotNil(lockedBy)
		s.Equal(s.lockJobID, *lockedBy)

		got, err := repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal(s.lockJobID, got.GetLink("LockedBy").ID)

		err = repo.ClearLockedByJobIDIfMatches(ctx, created.Obj.ID, s.lockJobID+1)
		s.Require().NoError(err)
		err = s.Pool.QueryRow(
			ctx,
			`SELECT locked_by_job_id FROM provider_types WHERE id = $1`,
			created.Obj.ID,
		).Scan(&lockedBy)
		s.Require().NoError(err)
		s.Require().NotNil(lockedBy)

		err = repo.ClearLockedByJobIDIfMatches(ctx, created.Obj.ID, s.lockJobID)
		s.Require().NoError(err)
		err = s.Pool.QueryRow(
			ctx,
			`SELECT locked_by_job_id FROM provider_types WHERE id = $1`,
			created.Obj.ID,
		).Scan(&lockedBy)
		s.Require().NoError(err)
		s.Nil(lockedBy)
	})
}

func (s *ProviderTypeRepositorySuite) TestDelete() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderTypeRepository) {
		created, err := repo.Create(ctx, s.infraID, newProviderType("aws", "hashicorp/aws", "1.2.3"))
		s.Require().NoError(err)

		err = repo.Delete(ctx, created.Obj.ID)
		s.Require().NoError(err)

		_, err = repo.GetByID(ctx, created.Obj.ID)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *ProviderTypeRepositorySuite) TestDeleteCascadesDynamicDependents() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderTypeRepository) {
		created, err := repo.Create(ctx, s.infraID, newProviderType("aws", "hashicorp/aws", "1.2.3"))
		s.Require().NoError(err)
		providerID := s.createProvider(ctx, "aws-main", created.Obj.ID)

		providerBlockTemplate := s.createBlockTemplate(ctx, "external", []domblock.Field{})
		providerBlockID := s.createBlock(ctx, "external", providerBlockTemplate, map[string]any{})
		s.insertBlockProviderRelation(providerBlockID, providerID)
		blockDependentTemplate := s.createBlockTemplate(ctx, "external_child", []domblock.Field{
			domblock.BlockField{
				BaseField:       domblock.BaseField{Name: "parent"},
				BlockTemplateID: providerBlockTemplate.ID,
				BlockAccessor:   "outputs.id",
			},
		})
		blockDependentID := s.createBlock(ctx, "external_child", blockDependentTemplate, map[string]any{
			"parent": providerBlockID,
		})

		template := s.createBlockTemplate(
			ctx,
			"database",
			s.newProviderTypeRelationFields(created.Obj.ID),
		)
		templateDependent := s.createBlockTemplate(ctx, "app", []domblock.Field{
			domblock.BlockField{
				BaseField:       domblock.BaseField{Name: "parent"},
				BlockTemplateID: template.ID,
				BlockAccessor:   "outputs.id",
			},
		})
		templateBlockID := s.createBlock(ctx, "database", template, map[string]any{})
		templateDependentBlockID := s.createBlock(ctx, "app", templateDependent, map[string]any{})

		err = repo.Delete(ctx, created.Obj.ID)
		s.Require().NoError(err)

		_, err = repo.GetByID(ctx, created.Obj.ID)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
		s.False(s.providerExists(providerID))
		s.False(s.blockExists(providerBlockID))
		s.False(s.blockExists(blockDependentID))
		s.True(s.blockTemplateExists(providerBlockTemplate.ID))
		s.True(s.blockTemplateExists(blockDependentTemplate.ID))
		s.False(s.blockTemplateExists(template.ID))
		s.False(s.blockTemplateExists(templateDependent.ID))
		s.False(s.blockExists(templateBlockID))
		s.False(s.blockExists(templateDependentBlockID))
	})
}

func (s *ProviderTypeRepositorySuite) TestGetDeletePreviewShowsNormalAndDynamicCascades() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderTypeRepository) {
		created, err := repo.Create(ctx, s.infraID, newProviderType("aws", "hashicorp/aws", "1.2.3"))
		s.Require().NoError(err)
		providerID := s.createProvider(ctx, "aws-main", created.Obj.ID)

		providerBlockTemplate := s.createBlockTemplate(ctx, "external", []domblock.Field{})
		providerBlockID := s.createBlock(ctx, "external", providerBlockTemplate, map[string]any{})
		s.insertBlockProviderRelation(providerBlockID, providerID)
		blockDependentTemplate := s.createBlockTemplate(ctx, "external_child", []domblock.Field{
			domblock.BlockField{
				BaseField:       domblock.BaseField{Name: "parent"},
				BlockTemplateID: providerBlockTemplate.ID,
				BlockAccessor:   "outputs.id",
			},
		})
		blockDependentID := s.createBlock(ctx, "external_child", blockDependentTemplate, map[string]any{
			"parent": providerBlockID,
		})

		template := s.createBlockTemplate(
			ctx,
			"database",
			s.newProviderTypeRelationFields(created.Obj.ID),
		)
		templateDependent := s.createBlockTemplate(ctx, "app", []domblock.Field{
			domblock.BlockField{
				BaseField:       domblock.BaseField{Name: "parent"},
				BlockTemplateID: template.ID,
				BlockAccessor:   "outputs.id",
			},
		})
		templateBlockID := s.createBlock(ctx, "database", template, map[string]any{})
		templateDependentBlockID := s.createBlock(ctx, "app", templateDependent, map[string]any{})

		preview, err := repo.GetDeletePreview(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal(0, preview.PreventingDeletion.Total)

		providers, ok := previewEntity(preview.CascadeDeleted, meta.EntityTypeProvider)
		s.Require().True(ok)
		s.Equal([]int64{providerID}, previewLinkIDs(providers))
		blockTemplates, ok := previewEntity(preview.CascadeDeleted, meta.EntityTypeBlockTemplate)
		s.Require().True(ok)
		s.ElementsMatch([]int64{template.ID, templateDependent.ID}, previewLinkIDs(blockTemplates))
		blocks, ok := previewEntity(preview.CascadeDeleted, meta.EntityTypeBlock)
		s.Require().True(ok)
		s.ElementsMatch(
			[]int64{providerBlockID, blockDependentID, templateBlockID, templateDependentBlockID},
			previewLinkIDs(blocks),
		)
	})
}

func (s *ProviderTypeRepositorySuite) TestDeleteNotFound() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderTypeRepository) {
		err := repo.Delete(ctx, 999)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *ProviderTypeRepositorySuite) TestExist() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderTypeRepository) {
		created, err := repo.Create(ctx, s.infraID, newProviderType("aws", "hashicorp/aws", "1.2.3"))
		s.Require().NoError(err)
		otherInfraID := s.createInfra("edge")
		other, err := repo.Create(ctx, otherInfraID, newProviderType("google", "hashicorp/google", "6.0.0"))
		s.Require().NoError(err)

		got, err := repo.Exist(ctx, mapSet(created.Obj.ID, 999))
		s.Require().NoError(err)
		s.True(got.Contains(created.Obj.ID))
		s.False(got.Contains(int64(999)))

		scoped, err := repo.Exist(
			ctx,
			mapSet(created.Obj.ID, other.Obj.ID),
			repository.WithInfraID(s.infraID),
		)
		s.Require().NoError(err)
		s.True(scoped.Contains(created.Obj.ID))
		s.False(scoped.Contains(other.Obj.ID))
	})
}

func (s *ProviderTypeRepositorySuite) withRepo(ctx context.Context, fn func(repo repository.ProviderTypeRepository)) {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	fn(uow.ProviderTypeRepo())
}

func (s *ProviderTypeRepositorySuite) createTeam(shortName, fullName string) int64 {
	row := s.Pool.QueryRow(
		s.Ctx,
		"INSERT INTO teams (short_name, full_name) VALUES ($1, $2) RETURNING id",
		shortName,
		fullName,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *ProviderTypeRepositorySuite) createInfra(name string) int64 {
	row := s.Pool.QueryRow(
		s.Ctx,
		`INSERT INTO infras (team_id, name, description, type, dedup_is_suffix)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id`,
		s.teamID,
		name,
		name+" infra",
		domaininfra.InfraTypeTerraform,
		false,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *ProviderTypeRepositorySuite) createTenant(name, deduplicator string) int64 {
	row := s.Pool.QueryRow(
		s.Ctx,
		`INSERT INTO infra_tenants (infra_id, name, deduplicator)
		 VALUES ($1, $2, $3)
		 RETURNING id`,
		s.infraID,
		name,
		deduplicator,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *ProviderTypeRepositorySuite) createDataSource(name string) int64 {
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

func (s *ProviderTypeRepositorySuite) createProvider(ctx context.Context, name string, providerTypeID int64) int64 {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	created, err := uow.ProviderRepo().Create(ctx, s.infraID, provider.Provider{
		Name:   name,
		Values: json.RawMessage(`{}`),
		Type:   provider.ProviderType{ID: providerTypeID},
	})
	s.Require().NoError(err)
	return created.Obj.ID
}

func (s *ProviderTypeRepositorySuite) createBlockTemplate(
	ctx context.Context,
	name string,
	fields []domblock.Field,
) domblock.BlockTemplate {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	created, err := uow.BlockTemplateRepo().Create(ctx, s.infraID, s.newBlockTemplate(name, fields))
	s.Require().NoError(err)
	return created.Obj
}

func (s *ProviderTypeRepositorySuite) newBlockTemplate(
	name string,
	fields []domblock.Field,
) domblock.BlockTemplate {
	return domblock.BlockTemplate{
		Name:       name,
		FormFields: fields,
		Module: domblock.IaCModule{
			Path: "modules/" + name,
			Source: datasource.GenericDataSource{
				ID:   s.dataSourceID,
				Name: "modules",
			},
		},
	}
}

func (s *ProviderTypeRepositorySuite) newProviderTypeRelationFields(providerTypeID int64) []domblock.Field {
	return []domblock.Field{
		domblock.ProviderField{
			BaseField:      domblock.BaseField{Name: "provider"},
			ProviderTypeID: providerTypeID,
			ProviderAlias:  "aws",
		},
	}
}

func (s *ProviderTypeRepositorySuite) createBlock(
	ctx context.Context,
	name string,
	tmpl domblock.BlockTemplate,
	values map[string]any,
) int64 {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	created, err := uow.BlockRepo().Create(ctx, s.tenantID, domblock.Block{
		Name:     name,
		Template: tmpl,
		Tenant: domblock.TenantLink{
			ID:           s.tenantID,
			Name:         "prod",
			Deduplicator: "prd_",
		},
		Values: values,
	})
	s.Require().NoError(err)
	return created.Obj.ID
}

func (s *ProviderTypeRepositorySuite) insertBlockProviderRelation(blockID, providerID int64) {
	_, err := s.Pool.Exec(
		s.Ctx,
		`INSERT INTO dynamic_relations (type, src_block_id, dst_provider_id)
		 VALUES ('block-provider', $1, $2)`,
		blockID,
		providerID,
	)
	s.Require().NoError(err)
}

func (s *ProviderTypeRepositorySuite) providerExists(id int64) bool {
	row := s.Pool.QueryRow(s.Ctx, "SELECT EXISTS(SELECT 1 FROM providers WHERE id = $1)", id)
	var exists bool
	s.Require().NoError(row.Scan(&exists))
	return exists
}

func (s *ProviderTypeRepositorySuite) blockTemplateExists(id int64) bool {
	row := s.Pool.QueryRow(s.Ctx, "SELECT EXISTS(SELECT 1 FROM block_templates WHERE id = $1)", id)
	var exists bool
	s.Require().NoError(row.Scan(&exists))
	return exists
}

func (s *ProviderTypeRepositorySuite) blockExists(id int64) bool {
	row := s.Pool.QueryRow(s.Ctx, "SELECT EXISTS(SELECT 1 FROM blocks WHERE id = $1)", id)
	var exists bool
	s.Require().NoError(row.Scan(&exists))
	return exists
}

func newProviderType(name, link, version string) provider.ProviderType {
	return provider.ProviderType{
		Name:    name,
		Link:    link,
		Version: version,
		Schema:  provider.EmptyProviderSchema,
	}
}

func (s *ProviderTypeRepositorySuite) createUser(username string) int64 {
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

func (s *ProviderTypeRepositorySuite) createLockJob() int64 {
	row := s.Pool.QueryRow(
		s.Ctx,
		`INSERT INTO jobs (workflow, status, arguments, started_by_user_id)
		 VALUES ($1, $2, '{}'::jsonb, $3)
		 RETURNING id`,
		"provider_type_schema_sync",
		"pending",
		s.lockUserID,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func TestProviderTypeRepositorySuite(t *testing.T) {
	suite.Run(t, new(ProviderTypeRepositorySuite))
}
