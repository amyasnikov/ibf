//go:build integration

package repositories

import (
	"context"
	"errors"
	"testing"

	mapset "github.com/deckarep/golang-set/v2"
	"github.com/stretchr/testify/suite"

	domaininfra "github.com/amyasnikov/infrabuf/internal/domain/infra"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	domainprovider "github.com/amyasnikov/infrabuf/internal/domain/provider"
	"github.com/amyasnikov/infrabuf/internal/infra/db"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/tests/integration/helpers"
)

type InfraScopeRepositorySuite struct {
	helpers.DBSuite
	ownerTeamID    int64
	consumerTeamID int64
	infraID        int64
	lockUserID     int64
	lockJobID      int64
}

func (s *InfraScopeRepositorySuite) SetupTest() {
	s.TruncateTables(
		"dynamic_relations",
		"blocks",
		"block_templates",
		"providers",
		"provider_types",
		"data_files",
		"data_sources",
		"jobs",
		"infra_scopes",
		"infras",
		"team_users",
		"teams",
		"users",
	)
	s.lockUserID = s.createUser("locker")
	s.lockJobID = s.createLockJob()
	s.ownerTeamID = s.createTeam("OWN", "Owner Team")
	s.consumerTeamID = s.createTeam("APP", "App Team")
	s.infraID = s.createInfra(s.ownerTeamID, "core", 3)
}

func (s *InfraScopeRepositorySuite) TestCreateAndGetByID() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraScopeRepository) {
		providerID := s.createProvider(ctx, s.infraID, "aws-main")
		scope := newScope(s.infraID, "prod", "prd")
		scope.GrantedTo = meta.Link{ID: s.consumerTeamID}
		scope.DefaultProvider = &domainprovider.Provider{ID: providerID}

		created, err := repo.Create(ctx, scope)
		s.Require().NoError(err)
		_, err = s.Pool.Exec(
			ctx,
			`UPDATE infra_scopes SET state = $1 WHERE id = $2`,
			`{"serial":1}`,
			created.Obj.ID,
		)
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal("prod", got.Obj.Name)
		s.Equal("prd", got.Obj.Deduplicator)
		s.Equal(s.infraID, got.Obj.Infra.ID)
		s.Equal("core", got.Obj.Infra.Name)
		s.Equal("/usr/bin/terraform", got.Obj.Infra.Executable)
		s.Equal(domaininfra.InfraTypeTerraform, got.Obj.Infra.Type)
		s.Equal(3, got.Obj.Infra.DedupLength)
		s.Equal(s.consumerTeamID, got.Obj.GrantedTo.ID)
		s.Equal("APP", got.Obj.GrantedTo.Name)
		s.Require().NotNil(got.Obj.DefaultProvider)
		s.Equal(providerID, got.Obj.DefaultProvider.ID)
		s.Equal("aws-main", got.Obj.DefaultProvider.Name)
		s.JSONEq(`{"serial":1}`, string(got.Obj.State))
	})
}

func (s *InfraScopeRepositorySuite) TestCreateWithoutGrant() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraScopeRepository) {
		created, err := repo.Create(ctx, newScope(s.infraID, "prod", "prd"))
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.True(got.Obj.GrantedTo.IsEmpty())
	})
}

func (s *InfraScopeRepositorySuite) TestGetFullByID() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraScopeRepository) {
		providerID := s.createProvider(ctx, s.infraID, "aws-main")
		scope := newScope(s.infraID, "prod", "prd")
		scope.DefaultProvider = &domainprovider.Provider{ID: providerID}
		created, err := repo.Create(ctx, scope)
		s.Require().NoError(err)
		_, err = s.Pool.Exec(
			ctx,
			`UPDATE infra_scopes SET state = $1 WHERE id = $2`,
			`{"serial":1}`,
			created.Obj.ID,
		)
		s.Require().NoError(err)
		dataSourceID := s.insertDataSource(ctx)
		templateID := s.insertBlockTemplate(ctx, dataSourceID)
		blockID := s.insertBlock(ctx, created.Obj.ID, templateID)

		full, err := repo.GetFullByID(ctx, created.Obj.ID)
		s.Require().NoError(err)

		s.Equal(created.Obj.ID, full.ID)
		s.Equal("prod", full.Name)
		s.Equal(s.infraID, full.Infra.ID)
		s.Equal("/usr/bin/terraform", full.Infra.Executable)
		s.Equal(domaininfra.InfraTypeTerraform, full.Infra.Type)
		s.Equal(3, full.Infra.DedupLength)
		s.JSONEq(`{"serial":1}`, string(full.State))
		s.Require().NotNil(full.DefaultProvider)
		s.Equal(providerID, full.DefaultProvider.ID)
		s.Equal("aws-main", full.DefaultProvider.Name)
		s.Equal("hashicorp/aws-main-type", full.DefaultProvider.Type.Link)
		s.Equal("1.0.0", full.DefaultProvider.Type.Version)

		p, err := full.ResolveProvider(providerID)
		s.Require().NoError(err)
		s.Equal("hashicorp/aws-main-type", p.Type.Link)
		s.Equal("1.0.0", p.Type.Version)

		block, err := full.ResolveBlock(blockID)
		s.Require().NoError(err)
		s.Equal("network", block.Name)
		s.Equal(created.Obj.ID, block.Scope.ID)
		s.Equal("prod", block.Scope.Name)
		s.Equal(templateID, block.Template.ID)
		s.Equal("modules/network", block.Template.Module.Path)
		s.Empty(block.Template.FormFields)
	})
}

func (s *InfraScopeRepositorySuite) TestListFilterByInfraID() {
	ctx := context.Background()
	otherInfraID := s.createInfra(s.ownerTeamID, "edge", 3)
	s.withRepo(ctx, func(repo repository.InfraScopeRepository) {
		providerID := s.createProvider(ctx, s.infraID, "aws-main")
		scope := newScope(s.infraID, "prod", "prd")
		scope.GrantedTo = meta.Link{ID: s.consumerTeamID}
		scope.DefaultProvider = &domainprovider.Provider{ID: providerID}
		_, err := repo.Create(ctx, scope)
		s.Require().NoError(err)
		_, err = s.Pool.Exec(
			ctx,
			`UPDATE infra_scopes SET state = $1 WHERE name = $2`,
			`{"serial":1}`,
			"prod",
		)
		s.Require().NoError(err)
		_, err = repo.Create(ctx, newScope(s.infraID, "dev", "dev"))
		s.Require().NoError(err)
		_, err = repo.Create(ctx, newScope(otherInfraID, "other", "oth"))
		s.Require().NoError(err)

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
		foundProvider := false
		for _, item := range list.Items {
			s.Equal(s.infraID, item.Obj.Infra.ID)
			s.Empty(item.Obj.State)
			if item.Obj.Name == "prod" {
				s.Require().NotNil(item.Obj.DefaultProvider)
				s.Equal(providerID, item.Obj.DefaultProvider.ID)
				foundProvider = true
			}
		}
		s.True(foundProvider)
	})
}

func (s *InfraScopeRepositorySuite) TestCreateDuplicateNameInSameInfra() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraScopeRepository) {
		_, err := repo.Create(ctx, newScope(s.infraID, "prod", "prd"))
		s.Require().NoError(err)

		_, err = repo.Create(ctx, newScope(s.infraID, "prod", "dev"))
		s.Require().Error(err)
		meta.AssertDuplicateFieldError(s.T(), err, "InfraScope", "Name")
	})
}

func (s *InfraScopeRepositorySuite) TestCreateDuplicateDeduplicatorInSameInfra() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraScopeRepository) {
		_, err := repo.Create(ctx, newScope(s.infraID, "prod", "prd"))
		s.Require().NoError(err)

		_, err = repo.Create(ctx, newScope(s.infraID, "dev", "prd"))
		s.Require().Error(err)
		meta.AssertDuplicateFieldError(s.T(), err, "InfraScope", "Deduplicator")
	})
}

func (s *InfraScopeRepositorySuite) TestUpdateClearsGrant() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraScopeRepository) {
		scope := newScope(s.infraID, "prod", "prd")
		scope.GrantedTo = meta.Link{ID: s.consumerTeamID}
		created, err := repo.Create(ctx, scope)
		s.Require().NoError(err)

		scope = created.Obj
		scope.Infra.ID = s.infraID
		scope.Name = "renamed"
		scope.GrantedTo = meta.EmptyLink
		err = repo.Update(ctx, scope)
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal("renamed", got.Obj.Name)
		s.True(got.Obj.GrantedTo.IsEmpty())
	})
}

func (s *InfraScopeRepositorySuite) TestUpdateFieldMaskClearsGrantOnly() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraScopeRepository) {
		scope := newScope(s.infraID, "prod", "prd")
		scope.GrantedTo = meta.Link{ID: s.consumerTeamID}
		created, err := repo.Create(ctx, scope)
		s.Require().NoError(err)

		scope = created.Obj
		scope.Infra.ID = s.infraID
		scope.Name = "ignored"
		scope.GrantedTo = meta.EmptyLink
		err = repo.Update(ctx, scope, repository.InfraScopeFieldGrantedTo)
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal("prod", got.Obj.Name)
		s.True(got.Obj.GrantedTo.IsEmpty())
	})
}

func (s *InfraScopeRepositorySuite) TestDelete() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraScopeRepository) {
		created, err := repo.Create(ctx, newScope(s.infraID, "prod", "prd"))
		s.Require().NoError(err)

		err = repo.Delete(ctx, created.Obj.ID)
		s.Require().NoError(err)

		_, err = repo.GetByID(ctx, created.Obj.ID)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *InfraScopeRepositorySuite) TestSetStateProvidersReplacesProviders() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraScopeRepository) {
		first := s.createProvider(ctx, s.infraID, "first")
		second := s.createProvider(ctx, s.infraID, "second")
		created, err := repo.Create(ctx, newScope(s.infraID, "prod", "prd"))
		s.Require().NoError(err)

		full, err := repo.GetFullByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.True(full.StateProviderIDs.IsEmpty())

		s.Require().NoError(repo.SetStateProviders(ctx, created.Obj.ID, mapset.NewSet(second, first)))
		full, err = repo.GetFullByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.True(mapset.NewSet(first, second).Equal(full.StateProviderIDs))

		s.Require().NoError(repo.SetStateProviders(ctx, created.Obj.ID, mapset.NewSet(second)))
		full, err = repo.GetFullByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.True(mapset.NewSet(second).Equal(full.StateProviderIDs))

		s.Require().NoError(repo.SetStateProviders(ctx, created.Obj.ID, mapset.NewSet[int64]()))
		full, err = repo.GetFullByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.True(full.StateProviderIDs.IsEmpty())

		s.Require().Error(repo.SetStateProviders(ctx, created.Obj.ID, mapset.NewSet[int64](999)))
	})
}

func (s *InfraScopeRepositorySuite) TestDeleteRemovesStateProviders() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraScopeRepository) {
		providerID := s.createProvider(ctx, s.infraID, "aws-main")
		created, err := repo.Create(ctx, newScope(s.infraID, "prod", "prd"))
		s.Require().NoError(err)
		s.Require().NoError(repo.SetStateProviders(ctx, created.Obj.ID, mapset.NewSet(providerID)))

		s.Require().NoError(repo.Delete(ctx, created.Obj.ID))

		s.Equal(0, s.countStateProviders(providerID))
	})
}

func (s *InfraScopeRepositorySuite) TestInfraDeleteCascadesScopesWithStateProviders() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraScopeRepository) {
		providerID := s.createProvider(ctx, s.infraID, "aws-main")
		created, err := repo.Create(ctx, newScope(s.infraID, "prod", "prd"))
		s.Require().NoError(err)
		s.Require().NoError(repo.SetStateProviders(ctx, created.Obj.ID, mapset.NewSet(providerID)))

		_, err = s.Pool.Exec(ctx, "DELETE FROM infras WHERE id = $1", s.infraID)
		s.Require().NoError(err)

		_, err = repo.GetByID(ctx, created.Obj.ID)
		s.Require().ErrorIs(err, repository.ErrNotFound)
		s.Equal(0, s.countStateProviders(providerID))
	})
}

func (s *InfraScopeRepositorySuite) countStateProviders(providerID int64) int {
	var count int
	s.Require().NoError(s.Pool.QueryRow(
		s.Ctx,
		"SELECT count(*) FROM infra_scope_providers WHERE provider_id = $1",
		providerID,
	).Scan(&count))
	return count
}

func (s *InfraScopeRepositorySuite) TestEntityJobLockLifecycle() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraScopeRepository) {
		created, err := repo.Create(ctx, newScope(s.infraID, "prod", "prd"))
		s.Require().NoError(err)

		lockedBy, err := repo.LockForSchedule(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Nil(lockedBy)

		err = repo.SetLockedByJobID(ctx, created.Obj.ID, s.lockJobID)
		s.Require().NoError(err)

		lockedBy, err = repo.LockForSchedule(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Require().NotNil(lockedBy)
		s.Equal(s.lockJobID, *lockedBy)

		cleared, err := repo.ClearLockedByJobID(ctx, created.Obj.ID, s.lockJobID)
		s.Require().NoError(err)
		s.True(cleared)

		lockedBy, err = repo.LockForSchedule(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Nil(lockedBy)
	})
}

func (s *InfraScopeRepositorySuite) TestClearLockedByJobIDWrongJobIsNoOp() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraScopeRepository) {
		created, err := repo.Create(ctx, newScope(s.infraID, "prod", "prd"))
		s.Require().NoError(err)
		s.Require().NoError(repo.SetLockedByJobID(ctx, created.Obj.ID, s.lockJobID))

		cleared, err := repo.ClearLockedByJobID(ctx, created.Obj.ID, s.lockJobID+1)
		s.Require().NoError(err)
		s.False(cleared)

		lockedBy, err := repo.LockForSchedule(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Require().NotNil(lockedBy)
		s.Equal(s.lockJobID, *lockedBy)
	})
}

func (s *InfraScopeRepositorySuite) TestGetDeletePreviewShowsCascadeBlocks() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraScopeRepository) {
		created, err := repo.Create(ctx, newScope(s.infraID, "prod", "prd"))
		s.Require().NoError(err)
		dataSourceID := s.insertDataSource(ctx)
		templateID := s.insertBlockTemplate(ctx, dataSourceID)
		blockID := s.insertBlock(ctx, created.Obj.ID, templateID)

		preview, err := repo.GetDeletePreview(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal(0, preview.PreventingDeletion.Total)
		s.Equal(1, preview.CascadeDeleted.Total)
		blocks, ok := previewEntity(preview.CascadeDeleted, meta.EntityTypeBlock)
		s.Require().True(ok)
		s.Equal([]int64{blockID}, previewLinkIDs(blocks))
		s.Equal("network", blocks.Items[0].Name)
	})
}

func (s *InfraScopeRepositorySuite) withRepo(
	ctx context.Context,
	fn func(repo repository.InfraScopeRepository),
) {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	fn(uow.InfraScopeRepo())
}

func (s *InfraScopeRepositorySuite) createUser(username string) int64 {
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

func (s *InfraScopeRepositorySuite) createLockJob() int64 {
	row := s.Pool.QueryRow(
		s.Ctx,
		`INSERT INTO jobs (workflow, status, river_job_id, arguments, started_by, owner_teams)
		 VALUES ($1, $2, 1, '{}'::jsonb, (SELECT username FROM users WHERE id = $3), '{}')
		 RETURNING id`,
		"apply_planned",
		"pending",
		s.lockUserID,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *InfraScopeRepositorySuite) createTeam(shortName, fullName string) int64 {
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

func (s *InfraScopeRepositorySuite) createInfra(teamID int64, name string, dedupLength int) int64 {
	row := s.Pool.QueryRow(
		s.Ctx,
		`INSERT INTO infras (team_id, name, description, executable, type, dedup_length)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id`,
		teamID,
		name,
		name+" infra",
		"/usr/bin/terraform",
		domaininfra.InfraTypeTerraform,
		dedupLength,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *InfraScopeRepositorySuite) createProvider(ctx context.Context, infraID int64, name string) int64 {
	providerTypeID := s.createProviderType(ctx, infraID, name+"-type")
	row := s.Pool.QueryRow(
		ctx,
		`INSERT INTO providers (infra_id, provider_type_id, name, values)
		 VALUES ($1, $2, $3, '{}'::jsonb)
		 RETURNING id`,
		infraID,
		providerTypeID,
		name,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *InfraScopeRepositorySuite) createProviderType(ctx context.Context, infraID int64, name string) int64 {
	row := s.Pool.QueryRow(
		ctx,
		`INSERT INTO provider_types (infra_id, name, link, version)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id`,
		infraID,
		name,
		"hashicorp/"+name,
		"1.0.0",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *InfraScopeRepositorySuite) insertDataSource(ctx context.Context) int64 {
	row := s.Pool.QueryRow(
		ctx,
		`INSERT INTO data_sources (team_id, name, type, type_values)
		 VALUES ($1, $2, $3, '{}'::jsonb)
		 RETURNING id`,
		s.ownerTeamID,
		"modules",
		"local",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *InfraScopeRepositorySuite) insertBlockTemplate(ctx context.Context, dataSourceID int64) int64 {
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
		s.infraID,
		"network",
		"",
		dataSourceID,
		"modules/network",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *InfraScopeRepositorySuite) insertBlock(ctx context.Context, scopeID int64, blockTemplateID int64) int64 {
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

func newScope(infraID int64, name, deduplicator string) domaininfra.InfraScope {
	return domaininfra.InfraScope{
		Infra:        domaininfra.Infra{ID: infraID},
		Name:         name,
		Deduplicator: deduplicator,
	}
}

func TestInfraScopeRepositorySuite(t *testing.T) {
	suite.Run(t, new(InfraScopeRepositorySuite))
}
