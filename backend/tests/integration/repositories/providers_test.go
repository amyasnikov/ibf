//go:build integration

package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/suite"

	domblock "github.com/amyasnikov/ibf/internal/domain/block"
	"github.com/amyasnikov/ibf/internal/domain/datasource"
	domaininfra "github.com/amyasnikov/ibf/internal/domain/infra"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/domain/provider"
	"github.com/amyasnikov/ibf/internal/infra/db"
	"github.com/amyasnikov/ibf/internal/ports/repository"
	"github.com/amyasnikov/ibf/tests/integration/helpers"
)

type ProviderRepositorySuite struct {
	helpers.DBSuite
	teamID         int64
	infraID        int64
	scopeID        int64
	dataSourceID   int64
	providerTypeID int64
}

func (s *ProviderRepositorySuite) SetupTest() {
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
}

func (s *ProviderRepositorySuite) TestCount() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderRepository) {
		_, err := repo.Create(ctx, s.infraID, newProvider("first", s.providerTypeID))
		s.Require().NoError(err)
		_, err = repo.Create(ctx, s.infraID, newProvider("second", s.providerTypeID))
		s.Require().NoError(err)

		count, err := repo.Count(ctx, repository.WithInfraID(s.infraID))
		s.Require().NoError(err)
		s.Equal(2, count)
	})
}

func (s *ProviderRepositorySuite) TestGetList() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderRepository) {
		_, err := repo.Create(ctx, s.infraID, newProvider("alpha", s.providerTypeID))
		s.Require().NoError(err)
		_, err = repo.Create(ctx, s.infraID, newProvider("beta", s.providerTypeID))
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

func (s *ProviderRepositorySuite) TestGetByID() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderRepository) {
		p := provider.Provider{
			Name:   "my-provider",
			Values: map[string]any{"region": "us-east-1"},
			Type:   provider.ProviderType{ID: s.providerTypeID},
		}
		created, err := repo.Create(ctx, s.infraID, p)
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal(created.Obj.ID, got.Obj.ID)
		s.Equal("my-provider", got.Obj.Name)
		s.Equal(map[string]any{"region": "us-east-1"}, got.Obj.Values)
		s.Equal(s.providerTypeID, got.Obj.Type.ID)
		s.Equal("aws", got.Obj.Type.Name)
		s.Equal(s.infraID, got.GetLink("Infra").ID)
	})
}

func (s *ProviderRepositorySuite) TestGetByIDNotFound() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderRepository) {
		_, err := repo.GetByID(ctx, 999)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *ProviderRepositorySuite) TestCreateDuplicateNameInSameInfra() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderRepository) {
		_, err := repo.Create(ctx, s.infraID, newProvider("my-provider", s.providerTypeID))
		s.Require().NoError(err)

		_, err = repo.Create(ctx, s.infraID, newProvider("my-provider", s.providerTypeID))
		s.Require().Error(err)
		meta.AssertDuplicateFieldError(s.T(), err, "Provider", "Name")
	})
}

func (s *ProviderRepositorySuite) TestUpdate() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderRepository) {
		created, err := repo.Create(ctx, s.infraID, newProvider("my-provider", s.providerTypeID))
		s.Require().NoError(err)

		updated := created.Obj
		updated.Name = "renamed"
		updated.Values = map[string]any{"region": "eu-west-1"}
		err = repo.Update(ctx, updated)
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, updated.ID)
		s.Require().NoError(err)
		s.Equal("my-provider", got.Obj.Name, "the name is immutable")
		s.Equal(map[string]any{"region": "eu-west-1"}, got.Obj.Values)
	})
}

func (s *ProviderRepositorySuite) TestDelete() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderRepository) {
		created, err := repo.Create(ctx, s.infraID, newProvider("my-provider", s.providerTypeID))
		s.Require().NoError(err)

		err = repo.Delete(ctx, created.Obj.ID)
		s.Require().NoError(err)

		_, err = repo.GetByID(ctx, created.Obj.ID)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *ProviderRepositorySuite) TestDeleteBlockedByDynamicBlockDependents() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderRepository) {
		created, err := repo.Create(ctx, s.infraID, newProvider("my-provider", s.providerTypeID))
		s.Require().NoError(err)
		providerTemplate := s.createBlockTemplate(ctx, "database", []domblock.Field{
			domblock.ProviderField{
				BaseField:      domblock.BaseField{Name: "provider", Mode: domblock.FieldModeOptional},
				ProviderTypeID: s.providerTypeID,
				ProviderAlias:  "aws",
			},
		})
		dependentTemplate := s.createBlockTemplate(ctx, "app", []domblock.Field{
			domblock.BlockField{
				BaseField:       domblock.BaseField{Name: "parent", Mode: domblock.FieldModeOptional},
				BlockTemplateID: providerTemplate.ID,
				BlockAccessor:   "outputs.id",
			},
		})
		providerBlockID := s.createBlock(ctx, "database", providerTemplate, map[string]any{
			"provider": created.Obj.ID,
		})
		dependentBlockID := s.createBlock(ctx, "app", dependentTemplate, map[string]any{
			"parent": providerBlockID,
		})

		err = repo.Delete(ctx, created.Obj.ID)
		requireDeletionBlocked(s.T(), err)

		_, err = repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.True(s.blockExists(providerBlockID))
		s.True(s.blockExists(dependentBlockID))
	})
}

func (s *ProviderRepositorySuite) TestGetDeletePreviewShowsDynamicBlockDependents() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderRepository) {
		created, err := repo.Create(ctx, s.infraID, newProvider("my-provider", s.providerTypeID))
		s.Require().NoError(err)
		providerTemplate := s.createBlockTemplate(ctx, "database", []domblock.Field{
			domblock.ProviderField{
				BaseField:      domblock.BaseField{Name: "provider", Mode: domblock.FieldModeOptional},
				ProviderTypeID: s.providerTypeID,
				ProviderAlias:  "aws",
			},
		})
		dependentTemplate := s.createBlockTemplate(ctx, "app", []domblock.Field{
			domblock.BlockField{
				BaseField:       domblock.BaseField{Name: "parent", Mode: domblock.FieldModeOptional},
				BlockTemplateID: providerTemplate.ID,
				BlockAccessor:   "outputs.id",
			},
		})
		providerBlockID := s.createBlock(ctx, "database", providerTemplate, map[string]any{
			"provider": created.Obj.ID,
		})
		dependentBlockID := s.createBlock(ctx, "app", dependentTemplate, map[string]any{
			"parent": providerBlockID,
		})

		preview, err := repo.GetDeletePreview(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal(0, preview.CascadeDeleted.Total)
		blocks, ok := previewEntity(preview.PreventingDeletion, meta.EntityTypeBlock)
		s.Require().True(ok)
		s.Equal([]int64{providerBlockID}, previewLinkIDs(blocks))
		s.NotContains(previewLinkIDs(blocks), dependentBlockID)
	})
}

func (s *ProviderRepositorySuite) TestDeleteBlockedByScopeState() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderRepository) {
		created, err := repo.Create(ctx, s.infraID, newProvider("my-provider", s.providerTypeID))
		s.Require().NoError(err)
		scopeID := s.createScope("state", "stt")
		s.addStateProvider(scopeID, created.Obj.ID)

		preview, err := repo.GetDeletePreview(ctx, created.Obj.ID)
		s.Require().NoError(err)
		scopes, ok := previewEntity(preview.PreventingDeletion, meta.EntityTypeInfraScope)
		s.Require().True(ok)
		s.Equal([]int64{scopeID}, previewLinkIDs(scopes))

		err = repo.Delete(ctx, created.Obj.ID)
		requireDeletionBlocked(s.T(), err)
		_, err = repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
	})
}

func (s *ProviderRepositorySuite) addStateProvider(scopeID, providerID int64) {
	_, err := s.Pool.Exec(
		s.Ctx,
		"INSERT INTO infra_scope_providers (scope_id, provider_id) VALUES ($1, $2)",
		scopeID,
		providerID,
	)
	s.Require().NoError(err)
}

func (s *ProviderRepositorySuite) TestDeleteNotFound() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderRepository) {
		err := repo.Delete(ctx, 999)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *ProviderRepositorySuite) TestExist() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderRepository) {
		created, err := repo.Create(ctx, s.infraID, newProvider("my-provider", s.providerTypeID))
		s.Require().NoError(err)
		otherInfraID := s.createInfra("edge")
		otherProviderTypeID := s.createProviderTypeForInfra(otherInfraID, "google", "hashicorp/google", "6.0.0")
		other, err := repo.Create(ctx, otherInfraID, newProvider("other-provider", otherProviderTypeID))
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

func (s *ProviderRepositorySuite) TestBulkCreateSkipsTakenNames() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderRepository) {
		_, err := repo.Create(ctx, s.infraID, newProvider("p-1500", s.providerTypeID))
		s.Require().NoError(err)
		providers := make([]provider.Provider, 1500)
		for i := range providers {
			providers[i] = newProvider(fmt.Sprintf("p-%d", i+1), s.providerTypeID)
			providers[i].Values = map[string]any{"index": i + 1}
			providers[i].ManagedBySync = true
		}

		created, err := repo.BulkCreate(ctx, s.infraID, providers)
		s.Require().NoError(err)
		s.Equal(1499, created.Cardinality())
		s.False(created.Contains("p-1500"), "the second batch skips the taken name")
		count, err := repo.Count(ctx, repository.WithInfraID(s.infraID))
		s.Require().NoError(err)
		s.Equal(1500, count)
		var (
			managed bool
			values  string
		)
		s.Require().NoError(s.Pool.QueryRow(
			s.Ctx,
			"SELECT managed_by_sync, values::text FROM providers WHERE name = 'p-1001'",
		).Scan(&managed, &values))
		s.True(managed)
		s.JSONEq(`{"index":1001}`, values)
	})
}

func (s *ProviderRepositorySuite) TestLockManagedBySyncSkipsOtherProviders() {
	ctx := context.Background()
	otherTypeID := s.createProviderType("google", "hashicorp/google", "6.0.0")
	s.withRepo(ctx, func(repo repository.ProviderRepository) {
		managed := s.createSyncedProvider(ctx, repo, "managed", s.providerTypeID, nil)
		manual, err := repo.Create(ctx, s.infraID, newProvider("manual", s.providerTypeID))
		s.Require().NoError(err)
		foreign := s.createSyncedProvider(ctx, repo, "foreign", otherTypeID, nil)

		locked, err := repo.LockManagedBySync(ctx, s.providerTypeID, []int64{foreign, manual.Obj.ID, managed, 999})
		s.Require().NoError(err)
		s.Equal(mapSet(managed), locked)
	})
}

func (s *ProviderRepositorySuite) TestBulkUpdateSyncValuesCountsChanges() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderRepository) {
		same := s.createSyncedProvider(ctx, repo, "same", s.providerTypeID, map[string]any{"port": 443})
		changed := s.createSyncedProvider(ctx, repo, "changed", s.providerTypeID, map[string]any{"port": 80})

		count, err := repo.BulkUpdateSyncValues(ctx, []provider.Provider{
			{ID: same, Values: map[string]any{"port": json.Number("4.43e2")}},
			{ID: changed, Values: map[string]any{"port": 8080}},
		})
		s.Require().NoError(err)
		s.Equal(1, count, "an equal number in another notation is no change")
		got, err := repo.GetByID(ctx, changed)
		s.Require().NoError(err)
		s.Equal(map[string]any{"port": json.Number("8080")}, got.Obj.Values)
	})
}

func (s *ProviderRepositorySuite) TestGetSyncDeletePreviewsGroupsBlockersByProvider() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderRepository) {
		scoped := s.createSyncedProvider(ctx, repo, "scoped", s.providerTypeID, nil)
		used := s.createSyncedProvider(ctx, repo, "used", s.providerTypeID, nil)
		unused := s.createSyncedProvider(ctx, repo, "unused", s.providerTypeID, nil)
		zeta, alpha := s.createScope("zeta", "zt"), s.createScope("alpha", "al")
		s.addStateProvider(zeta, scoped)
		s.addStateProvider(alpha, scoped)
		_, err := s.Pool.Exec(s.Ctx, "UPDATE infra_scopes SET default_provider_id = $1 WHERE id = $2", scoped, zeta)
		s.Require().NoError(err)
		template := s.createBlockTemplate(ctx, "database", []domblock.Field{
			domblock.ProviderField{
				BaseField:      domblock.BaseField{Name: "provider", Mode: domblock.FieldModeOptional},
				ProviderTypeID: s.providerTypeID,
				ProviderAlias:  "aws",
			},
		})
		blockID := s.createBlock(ctx, "database", template, map[string]any{"provider": used})

		previews, err := repo.GetSyncDeletePreviews(ctx, []int64{scoped, used, unused})
		s.Require().NoError(err)
		s.Len(previews, 2)
		s.NotContains(previews, unused)
		s.Equal(2, previews[scoped].PreventingDeletion.Total, "a default and a state entry of one scope count once")
		scopes, ok := previewEntity(previews[scoped].PreventingDeletion, meta.EntityTypeInfraScope)
		s.Require().True(ok)
		s.Equal([]int64{alpha, zeta}, previewLinkIDs(scopes))
		blocks, ok := previewEntity(previews[used].PreventingDeletion, meta.EntityTypeBlock)
		s.Require().True(ok)
		s.Equal([]int64{blockID}, previewLinkIDs(blocks))
	})
}

func (s *ProviderRepositorySuite) TestBulkDelete() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderRepository) {
		first := s.createSyncedProvider(ctx, repo, "first", s.providerTypeID, nil)
		second := s.createSyncedProvider(ctx, repo, "second", s.providerTypeID, nil)
		stateful := s.createSyncedProvider(ctx, repo, "stateful", s.providerTypeID, nil)
		s.addStateProvider(s.scopeID, stateful)

		s.Require().NoError(repo.BulkDelete(ctx, []int64{first, second}))
		left, err := repo.Exist(ctx, mapSet(first, second, stateful))
		s.Require().NoError(err)
		s.Equal(mapSet(stateful), left)
		requireDeletionBlocked(s.T(), repo.BulkDelete(ctx, []int64{stateful}))
		s.Require().ErrorIs(repo.BulkDelete(ctx, []int64{999}), repository.ErrNotFound)
	})
}

func (s *ProviderRepositorySuite) createSyncedProvider(
	ctx context.Context,
	repo repository.ProviderRepository,
	name string,
	providerTypeID int64,
	values map[string]any,
) int64 {
	p := newProvider(name, providerTypeID)
	p.Values = values
	p.ManagedBySync = true
	created, err := repo.Create(ctx, s.infraID, p)
	s.Require().NoError(err)
	return created.Obj.ID
}

func (s *ProviderRepositorySuite) withRepo(ctx context.Context, fn func(repo repository.ProviderRepository)) {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	fn(uow.ProviderRepo())
}

func (s *ProviderRepositorySuite) createTeam(shortName, fullName string) int64 {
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

func (s *ProviderRepositorySuite) createInfra(name string) int64 {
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

func (s *ProviderRepositorySuite) createScope(name, deduplicator string) int64 {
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

func (s *ProviderRepositorySuite) createDataSource(name string) int64 {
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

func (s *ProviderRepositorySuite) createProviderType(name, link, version string) int64 {
	return s.createProviderTypeForInfra(s.infraID, name, link, version)
}

func (s *ProviderRepositorySuite) createProviderTypeForInfra(infraID int64, name, link, version string) int64 {
	row := s.Pool.QueryRow(
		s.Ctx,
		`INSERT INTO provider_types (infra_id, name, link, version)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id`,
		infraID,
		name,
		link,
		version,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *ProviderRepositorySuite) createBlockTemplate(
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

func (s *ProviderRepositorySuite) createBlock(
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

func (s *ProviderRepositorySuite) blockExists(id int64) bool {
	row := s.Pool.QueryRow(s.Ctx, "SELECT EXISTS(SELECT 1 FROM blocks WHERE id = $1)", id)
	var exists bool
	s.Require().NoError(row.Scan(&exists))
	return exists
}

func newProvider(name string, providerTypeID int64) provider.Provider {
	return provider.Provider{
		Name:   name,
		Values: map[string]any{},
		Type:   provider.ProviderType{ID: providerTypeID},
	}
}

func TestProviderRepositorySuite(t *testing.T) {
	suite.Run(t, new(ProviderRepositorySuite))
}
