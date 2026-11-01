//go:build integration

package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	mapset "github.com/deckarep/golang-set/v2"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/suite"

	domblock "github.com/amyasnikov/infrabuf/internal/domain/block"
	"github.com/amyasnikov/infrabuf/internal/domain/datasource"
	domaininfra "github.com/amyasnikov/infrabuf/internal/domain/infra"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/provider"
	"github.com/amyasnikov/infrabuf/internal/infra/db"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/tests/integration/helpers"
)

type BlockRepositorySuite struct {
	helpers.DBSuite
	teamID         int64
	infraID        int64
	scopeID        int64
	dataSourceID   int64
	providerTypeID int64
	providerID     int64
}

func (s *BlockRepositorySuite) SetupTest() {
	s.TruncateTables(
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
	s.teamID = s.createTeam("TST", "Test Team")
	s.infraID = s.createInfra("core")
	s.scopeID = s.createScope("prod", "prd_")
	s.dataSourceID = s.createDataSource("modules")
	s.providerTypeID = s.createProviderType("aws", "hashicorp/aws", "1.2.3")
	s.providerID = s.createProvider("aws-main", s.providerTypeID)
}

func (s *BlockRepositorySuite) TestCreateGetListCountAndGetByID() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.BlockRepository) {
		tmpl := s.createBlockTemplate(ctx, "network", []domblock.Field{
			domblock.StringField{
				BaseField: domblock.BaseField{Name: "region", Mode: domblock.FieldModeOptional},
				Secret:    true,
			},
		})
		created, err := repo.Create(ctx, s.scopeID, s.newBlock("network", tmpl, map[string]any{
			"region": "eu-central-1",
			"count":  json.Number("3"),
		}))
		s.Require().NoError(err)
		s.NotZero(created.Obj.ID)
		s.Equal(domblock.BlockStatusNew, created.Obj.Status)

		got, err := repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal("network", got.Obj.Name)
		s.Equal(domblock.BlockStatusNew, got.Obj.Status)
		s.False(got.Obj.OwnerManaged)
		s.Equal(s.scopeID, got.Obj.Scope.ID)
		s.Equal("prod", got.Obj.Scope.Name)
		s.Equal("prd_", got.Obj.Scope.Deduplicator)
		s.Equal(meta.Link{ID: s.infraID, Name: "core"}, got.Obj.Scope.Infra)
		s.Equal(tmpl.ID, got.Obj.Template.ID)
		s.Equal("network", got.Obj.Template.Name)
		s.Require().Len(got.Obj.Template.FormFields, 1)
		s.True(got.Obj.Template.FormFields[0].(domblock.StringField).Secret)
		s.Equal("eu-central-1", got.Obj.Values["region"])
		s.Equal(json.Number("3"), got.Obj.Values["count"])

		count, err := repo.Count(ctx, repository.WithScopeID(s.scopeID))
		s.Require().NoError(err)
		s.Equal(1, count)

		list, err := repo.GetList(
			ctx,
			repository.WithScopeID(s.scopeID),
			repository.WithPage(1),
			repository.WithPageSize(10),
		)
		s.Require().NoError(err)
		s.Len(list.Items, 1)
		s.Equal(created.Obj.ID, list.Items[0].Obj.ID)
		s.Equal(domblock.BlockStatusNew, list.Items[0].Obj.Status)
		s.Equal(tmpl.ID, list.Items[0].Obj.Template.ID)
		s.Equal(s.scopeID, list.Items[0].Obj.Scope.ID)
		s.Equal(meta.Link{ID: s.infraID, Name: "core"}, list.Items[0].Obj.Scope.Infra)
	})
}

func (s *BlockRepositorySuite) TestInfraFilterAndInfraConsistency() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.BlockRepository) {
		tmpl := s.createBlockTemplate(ctx, "network", []domblock.Field{})
		created, err := repo.Create(ctx, s.scopeID, s.newBlock("network", tmpl, map[string]any{}))
		s.Require().NoError(err)
		otherInfraID := s.createInfra("other")
		otherScopeID := s.createScopeInInfra(otherInfraID, "prod", "prd_")

		count, err := repo.Count(ctx, repository.WithInfraID(s.infraID))
		s.Require().NoError(err)
		s.Equal(1, count)
		list, err := repo.GetList(ctx, repository.WithInfraID(otherInfraID))
		s.Require().NoError(err)
		s.Empty(list.Items)
		existing, err := repo.Exist(ctx, mapset.NewSet(created.Obj.ID), repository.WithInfraID(otherInfraID))
		s.Require().NoError(err)
		s.Zero(existing.Cardinality())

		// the template belongs to s.infraID, so neither infra is consistent for the other scope
		for _, infraID := range []int64{s.infraID, otherInfraID} {
			blk := s.newBlock("mismatch", tmpl, map[string]any{})
			blk.Scope = domblock.ScopeLink{ID: otherScopeID, Infra: meta.Link{ID: infraID}}
			_, err = repo.Create(ctx, otherScopeID, blk)
			pgErr, ok := errors.AsType[*pgconn.PgError](err)
			s.Require().True(ok, "expected postgres error, got %v", err)
			s.Equal("23503", pgErr.Code)
		}
	})
}

func (s *BlockRepositorySuite) TestGetByIDNotFound() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.BlockRepository) {
		_, err := repo.GetByID(ctx, 999)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *BlockRepositorySuite) TestCreateDuplicateNameInSameScope() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.BlockRepository) {
		tmpl := s.createBlockTemplate(ctx, "network", []domblock.Field{})
		_, err := repo.Create(ctx, s.scopeID, s.newBlock("network", tmpl, map[string]any{}))
		s.Require().NoError(err)

		_, err = repo.Create(ctx, s.scopeID, s.newBlock("network", tmpl, map[string]any{}))
		s.Require().Error(err)
		meta.AssertDuplicateFieldError(s.T(), err, "Block", "Name")
	})
}

func (s *BlockRepositorySuite) TestUpdate() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.BlockRepository) {
		tmpl := s.createBlockTemplate(ctx, "network", []domblock.Field{})
		blk := s.newBlock("network", tmpl, map[string]any{"region": "us"})
		blk.OwnerManaged = true
		created, err := repo.Create(ctx, s.scopeID, blk)
		s.Require().NoError(err)
		s.True(created.Obj.OwnerManaged)

		updated := created.Obj
		updated.Name = "renamed"
		updated.Values = map[string]any{"region": "eu", "count": json.Number("2")}
		updated.Status = domblock.BlockStatusChanged
		updated.OwnerManaged = false
		s.Require().NoError(repo.Update(ctx, s.scopeID, updated))

		got, err := repo.GetByID(ctx, updated.ID)
		s.Require().NoError(err)
		s.Equal("renamed", got.Obj.Name)
		s.True(got.Obj.OwnerManaged)
		s.Equal(domblock.BlockStatusChanged, got.Obj.Status)
		s.Equal("eu", got.Obj.Values["region"])
		s.Equal(json.Number("2"), got.Obj.Values["count"])
	})
}

func (s *BlockRepositorySuite) TestBulkUpdate() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.BlockRepository) {
		tmpl := s.createBlockTemplate(ctx, "network", []domblock.Field{})
		first, err := repo.Create(ctx, s.scopeID, s.newBlock("network", tmpl, map[string]any{"region": "us"}))
		s.Require().NoError(err)
		second, err := repo.Create(ctx, s.scopeID, s.newBlock("database", tmpl, map[string]any{"region": "us"}))
		s.Require().NoError(err)

		firstUpdate := domblock.Block{
			ID:     first.Obj.ID,
			Status: domblock.BlockStatusChanged,
		}
		secondUpdate := domblock.Block{
			ID:     second.Obj.ID,
			Status: domblock.BlockStatusApplied,
		}
		err = repo.BulkUpdate(
			ctx,
			[]domblock.Block{firstUpdate, secondUpdate},
			repository.BlockFieldStatus,
		)
		s.Require().NoError(err)

		gotFirst, err := repo.GetByID(ctx, first.Obj.ID)
		s.Require().NoError(err)
		s.Equal(domblock.BlockStatusChanged, gotFirst.Obj.Status)
		s.Equal(map[string]any{"region": "us"}, gotFirst.Obj.Values)

		gotSecond, err := repo.GetByID(ctx, second.Obj.ID)
		s.Require().NoError(err)
		s.Equal(domblock.BlockStatusApplied, gotSecond.Obj.Status)
		s.Equal(map[string]any{"region": "us"}, gotSecond.Obj.Values)
	})
}

func (s *BlockRepositorySuite) TestBulkUpdateRejectsValues() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.BlockRepository) {
		tmpl := s.createBlockTemplate(ctx, "network", []domblock.Field{})
		created, err := repo.Create(ctx, s.scopeID, s.newBlock("network", tmpl, map[string]any{"region": "us"}))
		s.Require().NoError(err)

		err = repo.BulkUpdate(
			ctx,
			[]domblock.Block{{ID: created.Obj.ID, Values: map[string]any{"region": "eu"}}},
			repository.BlockFieldValues,
		)
		s.Require().Error(err)

		got, err := repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal(map[string]any{"region": "us"}, got.Obj.Values)
	})
}

func (s *BlockRepositorySuite) TestBulkUpdateOutputs() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.BlockRepository) {
		tmpl := s.createBlockTemplate(ctx, "network", []domblock.Field{})
		created, err := repo.Create(ctx, s.scopeID, s.newBlock("network", tmpl, map[string]any{"region": "us"}))
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal(map[string]any{}, got.Obj.Outputs)

		err = repo.BulkUpdate(
			ctx,
			[]domblock.Block{{
				ID:      created.Obj.ID,
				Outputs: map[string]any{"id": "vpc-1", "port": json.Number("443")},
			}},
			repository.BlockFieldOutputs,
		)
		s.Require().NoError(err)

		got, err = repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal(map[string]any{"id": "vpc-1", "port": json.Number("443")}, got.Obj.Outputs)
		s.Equal(map[string]any{"region": "us"}, got.Obj.Values)
	})
}

func (s *BlockRepositorySuite) TestBulkUpdateNoFieldsNoop() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.BlockRepository) {
		err := repo.BulkUpdate(ctx, []domblock.Block{{ID: 0}})
		s.Require().NoError(err)
	})
}

func (s *BlockRepositorySuite) TestDelete() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.BlockRepository) {
		tmpl := s.createBlockTemplate(ctx, "network", []domblock.Field{})
		created, err := repo.Create(ctx, s.scopeID, s.newBlock("network", tmpl, map[string]any{}))
		s.Require().NoError(err)

		s.Require().NoError(repo.Delete(ctx, created.Obj.ID))

		_, err = repo.GetByID(ctx, created.Obj.ID)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *BlockRepositorySuite) TestDeleteCascadesDynamicBlockDependents() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.BlockRepository) {
		rootTemplate := s.createBlockTemplate(ctx, "network", []domblock.Field{})
		dependentTemplate := s.createBlockTemplate(ctx, "database", []domblock.Field{
			domblock.BlockField{
				BaseField:       domblock.BaseField{Name: "parent", Mode: domblock.FieldModeOptional},
				BlockTemplateID: rootTemplate.ID,
				BlockAccessor:   "outputs.id",
			},
		})
		grandchildTemplate := s.createBlockTemplate(ctx, "app", []domblock.Field{
			domblock.BlockField{
				BaseField:       domblock.BaseField{Name: "parent", Mode: domblock.FieldModeOptional},
				BlockTemplateID: dependentTemplate.ID,
				BlockAccessor:   "outputs.id",
			},
		})
		root, err := repo.Create(ctx, s.scopeID, s.newBlock("network", rootTemplate, map[string]any{}))
		s.Require().NoError(err)
		dependent, err := repo.Create(ctx, s.scopeID, s.newBlock("database", dependentTemplate, map[string]any{
			"parent": root.Obj.ID,
		}))
		s.Require().NoError(err)
		grandchild, err := repo.Create(ctx, s.scopeID, s.newBlock("app", grandchildTemplate, map[string]any{
			"parent": dependent.Obj.ID,
		}))
		s.Require().NoError(err)

		s.Require().NoError(repo.Delete(ctx, root.Obj.ID))

		_, err = repo.GetByID(ctx, root.Obj.ID)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
		_, err = repo.GetByID(ctx, dependent.Obj.ID)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
		_, err = repo.GetByID(ctx, grandchild.Obj.ID)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *BlockRepositorySuite) TestGetDeletePreviewShowsDynamicBlockCascades() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.BlockRepository) {
		rootTemplate := s.createBlockTemplate(ctx, "network", []domblock.Field{})
		dependentTemplate := s.createBlockTemplate(ctx, "database", []domblock.Field{
			domblock.BlockField{
				BaseField:       domblock.BaseField{Name: "parent", Mode: domblock.FieldModeOptional},
				BlockTemplateID: rootTemplate.ID,
				BlockAccessor:   "outputs.id",
			},
		})
		grandchildTemplate := s.createBlockTemplate(ctx, "app", []domblock.Field{
			domblock.BlockField{
				BaseField:       domblock.BaseField{Name: "parent", Mode: domblock.FieldModeOptional},
				BlockTemplateID: dependentTemplate.ID,
				BlockAccessor:   "outputs.id",
			},
		})
		root, err := repo.Create(ctx, s.scopeID, s.newBlock("network", rootTemplate, map[string]any{}))
		s.Require().NoError(err)
		dependent, err := repo.Create(ctx, s.scopeID, s.newBlock("database", dependentTemplate, map[string]any{
			"parent": root.Obj.ID,
		}))
		s.Require().NoError(err)
		grandchild, err := repo.Create(ctx, s.scopeID, s.newBlock("app", grandchildTemplate, map[string]any{
			"parent": dependent.Obj.ID,
		}))
		s.Require().NoError(err)

		preview, err := repo.GetDeletePreview(ctx, root.Obj.ID)
		s.Require().NoError(err)
		s.Equal(0, preview.PreventingDeletion.Total)
		s.Equal(2, preview.CascadeDeleted.Total)
		blocks, ok := previewEntity(preview.CascadeDeleted, meta.EntityTypeBlock)
		s.Require().True(ok)
		s.ElementsMatch([]int64{dependent.Obj.ID, grandchild.Obj.ID}, previewLinkIDs(blocks))
	})
}

func (s *BlockRepositorySuite) TestDeleteNotFound() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.BlockRepository) {
		err := repo.Delete(ctx, 999)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *BlockRepositorySuite) TestExist() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.BlockRepository) {
		tmpl := s.createBlockTemplate(ctx, "network", []domblock.Field{})
		created, err := repo.Create(ctx, s.scopeID, s.newBlock("network", tmpl, map[string]any{}))
		s.Require().NoError(err)
		otherScopeID := s.createScope("stage", "stg_")
		other, err := repo.Create(ctx, otherScopeID, s.newBlock("other", tmpl, map[string]any{}))
		s.Require().NoError(err)

		got, err := repo.Exist(ctx, mapSet(created.Obj.ID, 999))
		s.Require().NoError(err)
		s.True(got.Contains(created.Obj.ID))
		s.False(got.Contains(int64(999)))

		scoped, err := repo.Exist(
			ctx,
			mapSet(created.Obj.ID, other.Obj.ID),
			repository.WithScopeID(s.scopeID),
		)
		s.Require().NoError(err)
		s.True(scoped.Contains(created.Obj.ID))
		s.False(scoped.Contains(other.Obj.ID))
	})
}

func (s *BlockRepositorySuite) TestDynamicRelationsAreReplacedOnUpdate() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.BlockRepository) {
		targetTemplate := s.createBlockTemplate(ctx, "network", []domblock.Field{})
		secondTargetTemplate := s.createBlockTemplate(ctx, "cache", []domblock.Field{})
		targetBlock, err := repo.Create(ctx, s.scopeID, s.newBlock("network", targetTemplate, map[string]any{}))
		s.Require().NoError(err)
		secondTargetBlock, err := repo.Create(
			ctx,
			s.scopeID,
			s.newBlock("cache", secondTargetTemplate, map[string]any{}),
		)
		s.Require().NoError(err)
		secondProviderTypeID := s.createProviderType("google", "hashicorp/google", "6.0.0")
		secondProviderID := s.createProvider("google-main", secondProviderTypeID)

		sourceTemplate := s.createBlockTemplate(ctx, "database", []domblock.Field{
			domblock.ProviderField{
				BaseField:      domblock.BaseField{Name: "provider", Mode: domblock.FieldModeOptional},
				ProviderTypeID: s.providerTypeID,
				ProviderAlias:  "aws",
			},
			domblock.ProviderField{
				BaseField:      domblock.BaseField{Name: "provider_duplicate", Mode: domblock.FieldModeOptional},
				ProviderTypeID: s.providerTypeID,
				ProviderAlias:  "aws_duplicate",
			},
			domblock.BlockField{
				BaseField:       domblock.BaseField{Name: "parent", Mode: domblock.FieldModeOptional},
				BlockTemplateID: targetTemplate.ID,
				BlockAccessor:   "outputs.id",
			},
			domblock.BlockField{
				BaseField:       domblock.BaseField{Name: "parent_duplicate", Mode: domblock.FieldModeOptional},
				BlockTemplateID: targetTemplate.ID,
				BlockAccessor:   "outputs.id",
			},
		})
		source, err := repo.Create(ctx, s.scopeID, s.newBlock("database", sourceTemplate, map[string]any{
			"provider":           s.providerID,
			"provider_duplicate": s.providerID,
			"parent":             targetBlock.Obj.ID,
			"parent_duplicate":   targetBlock.Obj.ID,
		}))
		s.Require().NoError(err)
		s.Equal(2, s.countDynamicRelations(source.Obj.ID))
		s.True(s.hasProviderRelation(source.Obj.ID, s.providerID))
		s.True(s.hasBlockRelation(source.Obj.ID, targetBlock.Obj.ID))

		updated := source.Obj
		updated.Values = map[string]any{
			"provider": secondProviderID,
			"parent":   secondTargetBlock.Obj.ID,
		}
		s.Require().NoError(repo.Update(ctx, s.scopeID, updated))
		s.Equal(2, s.countDynamicRelations(source.Obj.ID))
		s.False(s.hasProviderRelation(source.Obj.ID, s.providerID))
		s.False(s.hasBlockRelation(source.Obj.ID, targetBlock.Obj.ID))
		s.True(s.hasProviderRelation(source.Obj.ID, secondProviderID))
		s.True(s.hasBlockRelation(source.Obj.ID, secondTargetBlock.Obj.ID))

		updated.Values = map[string]any{}
		s.Require().NoError(repo.Update(ctx, s.scopeID, updated))
		s.Equal(0, s.countDynamicRelations(source.Obj.ID))
	})
}

func (s *BlockRepositorySuite) withRepo(ctx context.Context, fn func(repo repository.BlockRepository)) {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	fn(uow.BlockRepo())
}

func (s *BlockRepositorySuite) newBlock(
	name string,
	tmpl domblock.BlockTemplate,
	values map[string]any,
) domblock.Block {
	return domblock.Block{
		Name:     name,
		Template: tmpl,
		Scope: domblock.ScopeLink{
			ID:           s.scopeID,
			Name:         "prod",
			Deduplicator: "prd_",
			Infra:        meta.Link{ID: s.infraID},
		},
		Values: values,
	}
}

func (s *BlockRepositorySuite) createBlockTemplate(
	ctx context.Context,
	name string,
	fields []domblock.Field,
) domblock.BlockTemplate {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	created, err := uow.BlockTemplateRepo().Create(ctx, s.infraID, domblock.BlockTemplate{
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

func (s *BlockRepositorySuite) createTeam(shortName, fullName string) int64 {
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

func (s *BlockRepositorySuite) createInfra(name string) int64 {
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

func (s *BlockRepositorySuite) createScope(name, deduplicator string) int64 {
	return s.createScopeInInfra(s.infraID, name, deduplicator)
}

func (s *BlockRepositorySuite) createScopeInInfra(infraID int64, name, deduplicator string) int64 {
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

func (s *BlockRepositorySuite) createDataSource(name string) int64 {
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

func (s *BlockRepositorySuite) createProviderType(name, link, version string) int64 {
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

func (s *BlockRepositorySuite) createProvider(name string, providerTypeID int64) int64 {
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

func (s *BlockRepositorySuite) countDynamicRelations(sourceBlockID int64) int {
	row := s.Pool.QueryRow(
		s.Ctx,
		"SELECT COUNT(*) FROM dynamic_relations WHERE src_block_id = $1",
		sourceBlockID,
	)
	var count int
	s.Require().NoError(row.Scan(&count))
	return count
}

func (s *BlockRepositorySuite) hasProviderRelation(sourceBlockID, providerID int64) bool {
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

func (s *BlockRepositorySuite) hasBlockRelation(sourceBlockID, targetBlockID int64) bool {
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

func TestBlockRepositorySuite(t *testing.T) {
	suite.Run(t, new(BlockRepositorySuite))
}
