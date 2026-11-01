//go:build integration

package repositories

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	domaininfra "github.com/amyasnikov/infrabuf/internal/domain/infra"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/infra/db"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/tests/integration/helpers"
)

type InfraRepositorySuite struct {
	helpers.DBSuite
	teamID int64
}

func (s *InfraRepositorySuite) SetupTest() {
	s.TruncateTables(
		"dynamic_relations",
		"blocks",
		"block_templates",
		"infra_data_sources",
		"providers",
		"provider_types",
		"infra_scopes",
		"data_files",
		"data_sources",
		"infras",
		"teams",
	)
	s.teamID = s.createTeam("TST", "Test Team")
}

func (s *InfraRepositorySuite) TestCount() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraRepository) {
		_, err := repo.Create(ctx, newInfra(s.teamID, "core", "Core infra"))
		s.Require().NoError(err)
		_, err = repo.Create(ctx, newInfra(s.teamID, "edge", "Edge infra"))
		s.Require().NoError(err)

		count, err := repo.Count(ctx, repository.WithTeamID(s.teamID))
		s.Require().NoError(err)
		s.Equal(2, count)
	})
}

func (s *InfraRepositorySuite) TestGetList() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraRepository) {
		_, err := repo.Create(ctx, newInfra(s.teamID, "core", "Core infra"))
		s.Require().NoError(err)
		_, err = repo.Create(ctx, newInfra(s.teamID, "edge", "Edge infra"))
		s.Require().NoError(err)

		list, err := repo.GetList(
			ctx,
			repository.WithTeamID(s.teamID),
			repository.WithPage(1),
			repository.WithPageSize(10),
		)
		s.Require().NoError(err)
		s.Len(list.Items, 2)
	})
}

func (s *InfraRepositorySuite) TestGetByID() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraRepository) {
		created, err := repo.Create(ctx, newInfra(s.teamID, "core", "Core infra"))
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal(created.Obj.ID, got.Obj.ID)
		s.Equal("core", got.Obj.Name)
		s.Equal("Core infra", got.Obj.Description)
		s.Equal("/usr/bin/terraform", got.Obj.Executable)
		s.Equal(domaininfra.InfraTypeTerraform, got.Obj.Type)
		s.Equal(3, got.Obj.DedupLength)
		s.Equal(meta.Link{ID: s.teamID, Name: "TST"}, got.Obj.Team)
		s.Equal(0, got.GetRelatedCounter("InfraScope"))
	})
}

func (s *InfraRepositorySuite) TestGetListAndGetByIDIncludeScopeCount() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraRepository) {
		created, err := repo.Create(ctx, newInfra(s.teamID, "core", "Core infra"))
		s.Require().NoError(err)
		s.insertInfraScopeNamed(ctx, created.Obj.ID, "prod", "prd")
		s.insertInfraScopeNamed(ctx, created.Obj.ID, "dev", "dev")

		list, err := repo.GetList(
			ctx,
			repository.WithTeamID(s.teamID),
			repository.WithPage(1),
			repository.WithPageSize(10),
		)
		s.Require().NoError(err)
		s.Require().Len(list.Items, 1)
		s.Equal(2, list.Items[0].GetRelatedCounter("InfraScope"))

		got, err := repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal(2, got.GetRelatedCounter("InfraScope"))
	})
}

func (s *InfraRepositorySuite) TestGetByIDNotFound() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraRepository) {
		_, err := repo.GetByID(ctx, 999)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *InfraRepositorySuite) TestCreateDuplicateNameInSameTeam() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraRepository) {
		_, err := repo.Create(ctx, newInfra(s.teamID, "core", "Core infra"))
		s.Require().NoError(err)

		_, err = repo.Create(ctx, newInfra(s.teamID, "core", "Different"))
		s.Require().Error(err)
		meta.AssertDuplicateFieldError(s.T(), err, "Infra", "Name")
	})
}

func (s *InfraRepositorySuite) TestCreateSameNameInDifferentTeamAllowed() {
	ctx := context.Background()
	otherTeamID := s.createTeam("OTH", "Other Team")
	s.withRepo(ctx, func(repo repository.InfraRepository) {
		_, err := repo.Create(ctx, newInfra(s.teamID, "core", "Core infra"))
		s.Require().NoError(err)
		_, err = repo.Create(ctx, newInfra(otherTeamID, "core", "Other core infra"))
		s.Require().NoError(err)
	})
}

func (s *InfraRepositorySuite) TestUpdate() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraRepository) {
		created, err := repo.Create(ctx, newInfra(s.teamID, "core", "Core infra"))
		s.Require().NoError(err)

		updated := created.Obj
		updated.Description = "Updated description"
		updated.Executable = "/opt/bin/terraform"
		updated.DedupLength = 4
		err = repo.Update(ctx, updated)
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, updated.ID)
		s.Require().NoError(err)
		s.Equal("Updated description", got.Obj.Description)
		s.Equal("/opt/bin/terraform", got.Obj.Executable)
		s.Equal(4, got.Obj.DedupLength)
	})
}

func (s *InfraRepositorySuite) TestUpdateNotFound() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraRepository) {
		i := newInfra(s.teamID, "core", "Core infra")
		i.ID = 999
		err := repo.Update(ctx, i)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *InfraRepositorySuite) TestDelete() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraRepository) {
		created, err := repo.Create(ctx, newInfra(s.teamID, "core", "Core infra"))
		s.Require().NoError(err)

		err = repo.Delete(ctx, created.Obj.ID)
		s.Require().NoError(err)

		_, err = repo.GetByID(ctx, created.Obj.ID)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *InfraRepositorySuite) TestDeleteCascadesBlocksAndProviderRelations() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraRepository) {
		created, err := repo.Create(ctx, newInfra(s.teamID, "core", "Core infra"))
		s.Require().NoError(err)
		scopeID := s.insertInfraScope(ctx, created.Obj.ID)
		providerTypeID := s.insertProviderType(ctx, created.Obj.ID)
		providerID := s.insertProvider(ctx, created.Obj.ID, providerTypeID)
		dataSourceID := s.insertDataSource(ctx)
		blockTemplateID := s.insertBlockTemplate(ctx, created.Obj.ID, dataSourceID)
		blockID := s.insertBlock(ctx, scopeID, blockTemplateID)
		_, err = s.Pool.Exec(
			ctx,
			"INSERT INTO dynamic_relations (type, src_block_id, dst_provider_id) VALUES ('block-provider', $1, $2)",
			blockID,
			providerID,
		)
		s.Require().NoError(err)

		err = repo.Delete(ctx, created.Obj.ID)
		s.Require().NoError(err)

		_, err = repo.GetByID(ctx, created.Obj.ID)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
		var blocks int
		s.Require().NoError(s.Pool.QueryRow(ctx, "SELECT COUNT(*) FROM blocks WHERE id = $1", blockID).Scan(&blocks))
		s.Equal(0, blocks)
	})
}

func (s *InfraRepositorySuite) TestDeleteNotFound() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraRepository) {
		err := repo.Delete(ctx, 999)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *InfraRepositorySuite) TestGetDeletePreviewShowsCascades() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraRepository) {
		created, err := repo.Create(ctx, newInfra(s.teamID, "core", "Core infra"))
		s.Require().NoError(err)
		scopeID := s.insertInfraScope(ctx, created.Obj.ID)
		providerTypeID := s.insertProviderType(ctx, created.Obj.ID)
		providerID := s.insertProvider(ctx, created.Obj.ID, providerTypeID)
		dataSourceID := s.insertDataSource(ctx)
		blockTemplateID := s.insertBlockTemplate(ctx, created.Obj.ID, dataSourceID)
		blockID := s.insertBlock(ctx, scopeID, blockTemplateID)

		preview, err := repo.GetDeletePreview(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal(0, preview.PreventingDeletion.Total)

		scopes, ok := previewEntity(preview.CascadeDeleted, meta.EntityTypeInfraScope)
		s.Require().True(ok)
		s.Equal([]int64{scopeID}, previewLinkIDs(scopes))
		providerTypes, ok := previewEntity(preview.CascadeDeleted, meta.EntityTypeProviderType)
		s.Require().True(ok)
		s.Equal([]int64{providerTypeID}, previewLinkIDs(providerTypes))
		providers, ok := previewEntity(preview.CascadeDeleted, meta.EntityTypeProvider)
		s.Require().True(ok)
		s.Equal([]int64{providerID}, previewLinkIDs(providers))
		blockTemplates, ok := previewEntity(preview.CascadeDeleted, meta.EntityTypeBlockTemplate)
		s.Require().True(ok)
		s.Equal([]int64{blockTemplateID}, previewLinkIDs(blockTemplates))
		blocks, ok := previewEntity(preview.CascadeDeleted, meta.EntityTypeBlock)
		s.Require().True(ok)
		s.Equal([]int64{blockID}, previewLinkIDs(blocks))
	})
}

func (s *InfraRepositorySuite) withRepo(ctx context.Context, fn func(repo repository.InfraRepository)) {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	fn(uow.InfraRepo())
}

func (s *InfraRepositorySuite) createTeam(shortName, fullName string) int64 {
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

func (s *InfraRepositorySuite) insertInfraScope(ctx context.Context, infraID int64) int64 {
	return s.insertInfraScopeNamed(ctx, infraID, "prod", "prd")
}

func (s *InfraRepositorySuite) insertInfraScopeNamed(
	ctx context.Context,
	infraID int64,
	name string,
	deduplicator string,
) int64 {
	row := s.Pool.QueryRow(
		ctx,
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

func (s *InfraRepositorySuite) insertProviderType(ctx context.Context, infraID int64) int64 {
	row := s.Pool.QueryRow(
		ctx,
		`INSERT INTO provider_types (infra_id, name, link, version)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id`,
		infraID,
		"aws",
		"hashicorp/aws",
		"1.2.3",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *InfraRepositorySuite) insertProvider(ctx context.Context, infraID int64, providerTypeID int64) int64 {
	row := s.Pool.QueryRow(
		ctx,
		`INSERT INTO providers (infra_id, provider_type_id, name, values)
		 VALUES ($1, $2, $3, '{}'::jsonb)
		 RETURNING id`,
		infraID,
		providerTypeID,
		"aws-main",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *InfraRepositorySuite) insertDataSource(ctx context.Context) int64 {
	row := s.Pool.QueryRow(
		ctx,
		`INSERT INTO data_sources (team_id, name, type, type_values)
		 VALUES ($1, $2, $3, '{}'::jsonb)
		 RETURNING id`,
		s.teamID,
		"modules",
		"local",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *InfraRepositorySuite) insertBlockTemplate(ctx context.Context, infraID int64, dataSourceID int64) int64 {
	row := s.Pool.QueryRow(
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
		infraID,
		"network",
		"",
		dataSourceID,
		"modules/network",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *InfraRepositorySuite) insertBlock(ctx context.Context, scopeID int64, blockTemplateID int64) int64 {
	row := s.Pool.QueryRow(
		ctx,
		`INSERT INTO blocks (name, infra_id, scope_id, block_template_id, values)
		 SELECT $1, infra_id, id, $3, '{}'::jsonb FROM infra_scopes WHERE id = $2
		 RETURNING id`,
		"network",
		scopeID,
		blockTemplateID,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *InfraRepositorySuite) TestApplyDataSourceRefCountDelta() {
	ctx := context.Background()
	infraID, err := s.createInfra(ctx, "core")
	s.Require().NoError(err)
	dataSourceID := s.insertDataSource(ctx)

	s.withRepo(ctx, func(repo repository.InfraRepository) {
		err := repo.ApplyDataSourceRefCountDelta(ctx, infraID, nil, []int64{dataSourceID})
		s.Require().NoError(err)
	})
	s.Equal(1, s.dataSourceRefCount(infraID, dataSourceID))

	s.withRepo(ctx, func(repo repository.InfraRepository) {
		err := repo.ApplyDataSourceRefCountDelta(ctx, infraID, nil, []int64{dataSourceID})
		s.Require().NoError(err)
	})
	s.Equal(2, s.dataSourceRefCount(infraID, dataSourceID))

	s.withRepo(ctx, func(repo repository.InfraRepository) {
		err := repo.ApplyDataSourceRefCountDelta(ctx, infraID, []int64{dataSourceID}, nil)
		s.Require().NoError(err)
	})
	s.Equal(1, s.dataSourceRefCount(infraID, dataSourceID))

	s.withRepo(ctx, func(repo repository.InfraRepository) {
		err := repo.ApplyDataSourceRefCountDelta(ctx, infraID, []int64{dataSourceID}, nil)
		s.Require().NoError(err)
	})
	s.Equal(0, s.dataSourceRefCount(infraID, dataSourceID))
}

func (s *InfraRepositorySuite) TestApplyDataSourceRefCountDelta_DecrementMissingRow() {
	ctx := context.Background()
	infraID, err := s.createInfra(ctx, "core")
	s.Require().NoError(err)
	dataSourceID := s.insertDataSource(ctx)

	s.withRepo(ctx, func(repo repository.InfraRepository) {
		err := repo.ApplyDataSourceRefCountDelta(ctx, infraID, []int64{dataSourceID}, nil)
		s.Require().Error(err)
		s.True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *InfraRepositorySuite) dataSourceRefCount(infraID, dataSourceID int64) int {
	row := s.Pool.QueryRow(s.Ctx,
		`SELECT ref_count FROM infra_data_sources
		 WHERE infra_id = $1 AND data_source_id = $2`,
		infraID, dataSourceID,
	)
	var count int
	if err := row.Scan(&count); err != nil {
		return 0
	}
	return count
}

func (s *InfraRepositorySuite) createInfra(ctx context.Context, name string) (int64, error) {
	conn, err := s.Pool.Acquire(ctx)
	if err != nil {
		return 0, err
	}
	defer conn.Release()

	created, err := db.NewPgUoW(conn).InfraRepo().Create(ctx, newInfra(s.teamID, name, name+" infra"))
	if err != nil {
		return 0, err
	}
	return created.Obj.ID, nil
}

func newInfra(teamID int64, name, description string) domaininfra.Infra {
	return domaininfra.Infra{
		Team:        meta.Link{ID: teamID},
		Name:        name,
		Description: description,
		Executable:  "/usr/bin/terraform",
		Type:        domaininfra.InfraTypeTerraform,
		DedupLength: 3,
	}
}

func TestInfraRepositorySuite(t *testing.T) {
	suite.Run(t, new(InfraRepositorySuite))
}
