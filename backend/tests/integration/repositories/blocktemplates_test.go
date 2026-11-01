//go:build integration

package repositories

import (
	"context"
	"errors"
	"testing"

	mapset "github.com/deckarep/golang-set/v2"
	"github.com/stretchr/testify/suite"

	domblock "github.com/amyasnikov/infrabuf/internal/domain/block"
	"github.com/amyasnikov/infrabuf/internal/domain/datasource"
	"github.com/amyasnikov/infrabuf/internal/domain/filevalidation"
	domaininfra "github.com/amyasnikov/infrabuf/internal/domain/infra"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/infra/db"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/tests/integration/helpers"
)

type BlockTemplateRepositorySuite struct {
	helpers.DBSuite
	teamID         int64
	infraID        int64
	scopeID        int64
	dataSourceID   int64
	providerTypeID int64
}

func (s *BlockTemplateRepositorySuite) SetupTest() {
	s.TruncateTables(
		"dynamic_relations",
		"blocks",
		"block_templates",
		"data_files",
		"data_sources",
		"provider_types",
		"infra_scopes",
		"infras",
		"teams",
	)
	s.teamID = s.createTeam("TST", "Test Team")
	s.infraID = s.createInfra("core")
	s.scopeID = s.createScope("prod", "prd_")
	s.dataSourceID = s.createDataSource("modules")
	s.providerTypeID = s.createProviderType("aws", "hashicorp/aws", "1.2.3")
}

func (s *BlockTemplateRepositorySuite) TestCreateGetListAndGetByID() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.BlockTemplateRepository) {
		target, err := repo.Create(ctx, s.infraID, s.newBlockTemplate("network", []domblock.Field{}))
		s.Require().NoError(err)

		tmpl := s.newBlockTemplate("database", []domblock.Field{
			domblock.StringField{BaseField: domblock.BaseField{Name: "region", Mode: domblock.FieldModeOptional}},
			domblock.ProviderField{
				BaseField:      domblock.BaseField{Name: "aws", Mode: domblock.FieldModeOptional},
				ProviderTypeID: s.providerTypeID,
				ProviderAlias:  "aws",
			},
			domblock.BlockField{
				BaseField:       domblock.BaseField{Name: "vpc", Mode: domblock.FieldModeOptional},
				BlockTemplateID: target.Obj.ID,
				BlockAccessor:   "outputs.id",
			},
		})
		created, err := repo.Create(ctx, s.infraID, tmpl)
		s.Require().NoError(err)
		s.NotZero(created.Obj.ID)
		s.Equal(s.infraID, created.GetLink("Infra").ID)
		s.Equal(s.dataSourceID, created.Obj.Module.Source.ID)

		got, err := repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal("database", got.Obj.Name)
		s.Equal("modules/database", got.Obj.Module.Path)
		s.Equal(s.dataSourceID, got.Obj.Module.Source.ID)
		s.Equal(s.infraID, got.GetLink("Infra").ID)
		s.Require().Len(got.Obj.FormFields, 3)
		s.IsType(domblock.ProviderField{}, got.Obj.FormFields[1])
		s.IsType(domblock.BlockField{}, got.Obj.FormFields[2])

		count, err := repo.Count(ctx, repository.WithInfraID(s.infraID))
		s.Require().NoError(err)
		s.Equal(2, count)

		list, err := repo.GetList(
			ctx,
			repository.WithInfraID(s.infraID),
			repository.WithPage(1),
			repository.WithPageSize(10),
		)
		s.Require().NoError(err)
		s.Len(list.Items, 2)
		foundDatabase := false
		for _, item := range list.Items {
			if item.Obj.Name != "database" {
				continue
			}
			foundDatabase = true
			s.Nil(item.Obj.FormFields)
		}
		s.True(foundDatabase)
	})
}

func (s *BlockTemplateRepositorySuite) TestValidatorByDataSourceAndPath() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.BlockTemplateRepository) {
		s.createDataFile(
			"validate.js",
			[]byte("function validate(values, context) { return null; }"),
		)
		tmpl := s.newBlockTemplate("database", []domblock.Field{})
		validator, err := filevalidation.NewFileValidator(
			filevalidation.ValidatorTypeJS,
			meta.Link{ID: s.dataSourceID, Name: "modules"},
			"validate.js",
			[]byte("function validate(values, context) { return null; }"),
			filevalidation.ValidationContext{UserContext: map[string]any{"env": "prod"}},
		)
		s.Require().NoError(err)
		tmpl.Validator = validator

		created, err := repo.Create(ctx, s.infraID, tmpl)
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Require().NotNil(got.Obj.Validator)
		s.Equal(filevalidation.ValidatorTypeJS, got.Obj.Validator.GetType())
		s.Equal(s.dataSourceID, got.Obj.Validator.GetDataSource().ID)
		s.Equal("validate.js", got.Obj.Validator.GetPath())
		s.Equal(map[string]any{"env": "prod"}, got.Obj.Validator.GetContext().UserContext)
		s.NoError(got.Obj.Validator.Warning())
	})
}

func (s *BlockTemplateRepositorySuite) TestGetByIDReturnsMissingFileValidator() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.BlockTemplateRepository) {
		validatorFileID := s.createDataFile(
			"validate.js",
			[]byte("function validate(values, context) { return null; }"),
		)
		tmpl := s.newBlockTemplate("database", []domblock.Field{})
		validator, err := filevalidation.NewFileValidator(
			filevalidation.ValidatorTypeJS,
			meta.Link{ID: s.dataSourceID, Name: "modules"},
			"validate.js",
			[]byte("function validate(values, context) { return null; }"),
			filevalidation.ValidationContext{},
		)
		s.Require().NoError(err)
		tmpl.Validator = validator
		created, err := repo.Create(ctx, s.infraID, tmpl)
		s.Require().NoError(err)

		_, err = s.Pool.Exec(ctx, "DELETE FROM data_files WHERE id = $1", validatorFileID)
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Require().NotNil(got.Obj.Validator)
		s.Equal("validate.js", got.Obj.Validator.GetPath())
		s.Require().Error(got.Obj.Validator.Warning())
		s.Contains(got.Obj.Validator.Warning().Error(), "does not have validator file")
	})
}

func (s *BlockTemplateRepositorySuite) TestDynamicRelationsAreReplacedOnUpdate() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.BlockTemplateRepository) {
		firstTarget, err := repo.Create(ctx, s.infraID, s.newBlockTemplate("network", []domblock.Field{}))
		s.Require().NoError(err)
		secondTarget, err := repo.Create(ctx, s.infraID, s.newBlockTemplate("cache", []domblock.Field{}))
		s.Require().NoError(err)
		secondProviderTypeID := s.createProviderType("google", "hashicorp/google", "6.0.0")

		tmpl := s.newBlockTemplate("database", []domblock.Field{
			domblock.ProviderField{
				BaseField:      domblock.BaseField{Name: "aws", Mode: domblock.FieldModeOptional},
				ProviderTypeID: s.providerTypeID,
				ProviderAlias:  "aws",
			},
			domblock.ProviderField{
				BaseField:      domblock.BaseField{Name: "aws_duplicate", Mode: domblock.FieldModeOptional},
				ProviderTypeID: s.providerTypeID,
				ProviderAlias:  "aws_duplicate",
			},
			domblock.BlockField{
				BaseField:       domblock.BaseField{Name: "vpc", Mode: domblock.FieldModeOptional},
				BlockTemplateID: firstTarget.Obj.ID,
				BlockAccessor:   "outputs.id",
			},
		})
		created, err := repo.Create(ctx, s.infraID, tmpl)
		s.Require().NoError(err)
		s.Equal(2, s.countDynamicRelations(created.Obj.ID))
		s.True(s.hasProviderTypeRelation(created.Obj.ID, s.providerTypeID))
		s.True(s.hasBlockTemplateRelation(created.Obj.ID, firstTarget.Obj.ID))

		updated := created.Obj
		updated.FormFields = []domblock.Field{
			domblock.ProviderField{
				BaseField:      domblock.BaseField{Name: "google", Mode: domblock.FieldModeOptional},
				ProviderTypeID: secondProviderTypeID,
				ProviderAlias:  "google",
			},
			domblock.BlockField{
				BaseField:       domblock.BaseField{Name: "cache", Mode: domblock.FieldModeOptional},
				BlockTemplateID: secondTarget.Obj.ID,
				BlockAccessor:   "outputs.id",
			},
		}
		s.Require().NoError(repo.Update(ctx, s.infraID, updated))
		s.Equal(2, s.countDynamicRelations(created.Obj.ID))
		s.False(s.hasProviderTypeRelation(created.Obj.ID, s.providerTypeID))
		s.False(s.hasBlockTemplateRelation(created.Obj.ID, firstTarget.Obj.ID))
		s.True(s.hasProviderTypeRelation(created.Obj.ID, secondProviderTypeID))
		s.True(s.hasBlockTemplateRelation(created.Obj.ID, secondTarget.Obj.ID))

		updated.FormFields = []domblock.Field{}
		s.Require().NoError(repo.Update(ctx, s.infraID, updated))
		s.Equal(0, s.countDynamicRelations(created.Obj.ID))
	})
}

func (s *BlockTemplateRepositorySuite) TestCreateDuplicateNameInSameInfra() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.BlockTemplateRepository) {
		_, err := repo.Create(ctx, s.infraID, s.newBlockTemplate("network", []domblock.Field{}))
		s.Require().NoError(err)

		_, err = repo.Create(ctx, s.infraID, s.newBlockTemplate("network", []domblock.Field{}))
		s.Require().Error(err)
		meta.AssertDuplicateFieldError(s.T(), err, "Block Template", "Name")
	})
}

func (s *BlockTemplateRepositorySuite) TestDelete() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.BlockTemplateRepository) {
		created, err := repo.Create(ctx, s.infraID, s.newBlockTemplate("network", []domblock.Field{}))
		s.Require().NoError(err)

		s.Require().NoError(repo.Delete(ctx, created.Obj.ID))

		_, err = repo.GetByID(ctx, created.Obj.ID)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *BlockTemplateRepositorySuite) TestDeleteBlockedByTemplateBlocks() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.BlockTemplateRepository) {
		root, err := repo.Create(ctx, s.infraID, s.newBlockTemplate("network", []domblock.Field{}))
		s.Require().NoError(err)
		dependent, err := repo.Create(ctx, s.infraID, s.newBlockTemplate("database", []domblock.Field{
			domblock.BlockField{
				BaseField:       domblock.BaseField{Name: "parent", Mode: domblock.FieldModeOptional},
				BlockTemplateID: root.Obj.ID,
				BlockAccessor:   "outputs.id",
			},
		}))
		s.Require().NoError(err)
		grandchild, err := repo.Create(ctx, s.infraID, s.newBlockTemplate("app", []domblock.Field{
			domblock.BlockField{
				BaseField:       domblock.BaseField{Name: "parent", Mode: domblock.FieldModeOptional},
				BlockTemplateID: dependent.Obj.ID,
				BlockAccessor:   "outputs.id",
			},
		}))
		s.Require().NoError(err)
		rootBlockID := s.createBlock(ctx, "network", root.Obj, map[string]any{})
		dependentBlockID := s.createBlock(ctx, "database", dependent.Obj, map[string]any{})
		grandchildBlockID := s.createBlock(ctx, "app", grandchild.Obj, map[string]any{})

		requireDeletionBlocked(s.T(), repo.Delete(ctx, root.Obj.ID))

		_, err = repo.GetByID(ctx, root.Obj.ID)
		s.Require().NoError(err)
		_, err = repo.GetByID(ctx, dependent.Obj.ID)
		s.Require().NoError(err)
		_, err = repo.GetByID(ctx, grandchild.Obj.ID)
		s.Require().NoError(err)
		s.True(s.blockExists(rootBlockID))
		s.True(s.blockExists(dependentBlockID))
		s.True(s.blockExists(grandchildBlockID))
	})
}

func (s *BlockTemplateRepositorySuite) TestDeleteBlockedByDependentTemplateBlock() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.BlockTemplateRepository) {
		root, err := repo.Create(ctx, s.infraID, s.newBlockTemplate("network", []domblock.Field{}))
		s.Require().NoError(err)
		dependent, err := repo.Create(ctx, s.infraID, s.newBlockTemplate("database", []domblock.Field{
			domblock.BlockField{
				BaseField:       domblock.BaseField{Name: "parent", Mode: domblock.FieldModeOptional},
				BlockTemplateID: root.Obj.ID,
				BlockAccessor:   "outputs.id",
			},
		}))
		s.Require().NoError(err)
		dependentBlockID := s.createBlock(ctx, "database", dependent.Obj, map[string]any{})

		requireDeletionBlocked(s.T(), repo.Delete(ctx, root.Obj.ID))

		_, err = repo.GetByID(ctx, root.Obj.ID)
		s.Require().NoError(err)
		_, err = repo.GetByID(ctx, dependent.Obj.ID)
		s.Require().NoError(err)
		s.True(s.blockExists(dependentBlockID))
	})
}

func (s *BlockTemplateRepositorySuite) TestDeleteCascadesDependentTemplatesWithoutBlocks() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.BlockTemplateRepository) {
		root, err := repo.Create(ctx, s.infraID, s.newBlockTemplate("network", []domblock.Field{}))
		s.Require().NoError(err)
		dependent, err := repo.Create(ctx, s.infraID, s.newBlockTemplate("database", []domblock.Field{
			domblock.BlockField{
				BaseField:       domblock.BaseField{Name: "parent", Mode: domblock.FieldModeOptional},
				BlockTemplateID: root.Obj.ID,
				BlockAccessor:   "outputs.id",
			},
		}))
		s.Require().NoError(err)
		grandchild, err := repo.Create(ctx, s.infraID, s.newBlockTemplate("app", []domblock.Field{
			domblock.BlockField{
				BaseField:       domblock.BaseField{Name: "parent", Mode: domblock.FieldModeOptional},
				BlockTemplateID: dependent.Obj.ID,
				BlockAccessor:   "outputs.id",
			},
		}))
		s.Require().NoError(err)

		s.Require().NoError(repo.Delete(ctx, root.Obj.ID))

		for _, id := range []int64{root.Obj.ID, dependent.Obj.ID, grandchild.Obj.ID} {
			_, err = repo.GetByID(ctx, id)
			s.Require().True(errors.Is(err, repository.ErrNotFound))
		}
	})
}

func (s *BlockTemplateRepositorySuite) TestGetDeletePreviewShowsDynamicTemplateAndBlockCascades() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.BlockTemplateRepository) {
		root, err := repo.Create(ctx, s.infraID, s.newBlockTemplate("network", []domblock.Field{}))
		s.Require().NoError(err)
		dependent, err := repo.Create(ctx, s.infraID, s.newBlockTemplate("database", []domblock.Field{
			domblock.BlockField{
				BaseField:       domblock.BaseField{Name: "parent", Mode: domblock.FieldModeOptional},
				BlockTemplateID: root.Obj.ID,
				BlockAccessor:   "outputs.id",
			},
		}))
		s.Require().NoError(err)
		grandchild, err := repo.Create(ctx, s.infraID, s.newBlockTemplate("app", []domblock.Field{
			domblock.BlockField{
				BaseField:       domblock.BaseField{Name: "parent", Mode: domblock.FieldModeOptional},
				BlockTemplateID: dependent.Obj.ID,
				BlockAccessor:   "outputs.id",
			},
		}))
		s.Require().NoError(err)
		rootBlockID := s.createBlock(ctx, "network", root.Obj, map[string]any{})
		dependentBlockID := s.createBlock(ctx, "database", dependent.Obj, map[string]any{})
		grandchildBlockID := s.createBlock(ctx, "app", grandchild.Obj, map[string]any{})

		preview, err := repo.GetDeletePreview(ctx, root.Obj.ID)
		s.Require().NoError(err)
		blockTemplates, ok := previewEntity(preview.CascadeDeleted, meta.EntityTypeBlockTemplate)
		s.Require().True(ok)
		s.ElementsMatch([]int64{dependent.Obj.ID, grandchild.Obj.ID}, previewLinkIDs(blockTemplates))
		_, ok = previewEntity(preview.CascadeDeleted, meta.EntityTypeBlock)
		s.False(ok)
		blocks, ok := previewEntity(preview.PreventingDeletion, meta.EntityTypeBlock)
		s.Require().True(ok)
		s.ElementsMatch([]int64{rootBlockID, dependentBlockID, grandchildBlockID}, previewLinkIDs(blocks))
	})
}

func (s *BlockTemplateRepositorySuite) TestDeleteNotFound() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.BlockTemplateRepository) {
		err := repo.Delete(ctx, 999)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *BlockTemplateRepositorySuite) TestExist() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.BlockTemplateRepository) {
		created, err := repo.Create(ctx, s.infraID, s.newBlockTemplate("network", []domblock.Field{}))
		s.Require().NoError(err)
		otherInfraID := s.createInfra("edge")
		other, err := repo.Create(ctx, otherInfraID, s.newBlockTemplate("external", []domblock.Field{}))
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

func (s *BlockTemplateRepositorySuite) withRepo(ctx context.Context, fn func(repo repository.BlockTemplateRepository)) {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	fn(uow.BlockTemplateRepo())
}

func (s *BlockTemplateRepositorySuite) newBlockTemplate(name string, fields []domblock.Field) domblock.BlockTemplate {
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

func (s *BlockTemplateRepositorySuite) createTeam(shortName, fullName string) int64 {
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

func (s *BlockTemplateRepositorySuite) createInfra(name string) int64 {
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

func (s *BlockTemplateRepositorySuite) createScope(name, deduplicator string) int64 {
	row := s.Pool.QueryRow(
		s.Ctx,
		`INSERT INTO infra_scopes (infra_id, name, deduplicator)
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

func (s *BlockTemplateRepositorySuite) createDataSource(name string) int64 {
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

func (s *BlockTemplateRepositorySuite) createProviderType(name, link, version string) int64 {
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

func (s *BlockTemplateRepositorySuite) createBlock(
	ctx context.Context,
	name string,
	tmpl domblock.BlockTemplate,
	values map[string]any,
) int64 {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	created, err := uow.BlockRepo().Create(ctx, s.scopeID, domblock.Block{
		Name:     name,
		Template: tmpl,
		Scope: domblock.ScopeLink{
			ID:           s.scopeID,
			Name:         "prod",
			Deduplicator: "prd_",
			Infra:        meta.Link{ID: s.infraID},
		},
		Values: values,
	})
	s.Require().NoError(err)
	return created.Obj.ID
}

func (s *BlockTemplateRepositorySuite) blockExists(id int64) bool {
	row := s.Pool.QueryRow(s.Ctx, "SELECT EXISTS(SELECT 1 FROM blocks WHERE id = $1)", id)
	var exists bool
	s.Require().NoError(row.Scan(&exists))
	return exists
}

func (s *BlockTemplateRepositorySuite) createDataFile(path string, data []byte) int64 {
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

func (s *BlockTemplateRepositorySuite) countDynamicRelations(sourceBlockTemplateID int64) int {
	row := s.Pool.QueryRow(
		s.Ctx,
		"SELECT COUNT(*) FROM dynamic_relations WHERE src_block_template_id = $1",
		sourceBlockTemplateID,
	)
	var count int
	s.Require().NoError(row.Scan(&count))
	return count
}

func (s *BlockTemplateRepositorySuite) hasProviderTypeRelation(sourceBlockTemplateID, providerTypeID int64) bool {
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

func (s *BlockTemplateRepositorySuite) hasBlockTemplateRelation(
	sourceBlockTemplateID, targetBlockTemplateID int64,
) bool {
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

func mapSet(ids ...int64) mapset.Set[int64] {
	return mapset.NewSet[int64](ids...)
}

func TestBlockTemplateRepositorySuite(t *testing.T) {
	suite.Run(t, new(BlockTemplateRepositorySuite))
}
