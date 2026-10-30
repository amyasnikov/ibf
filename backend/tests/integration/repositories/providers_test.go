//go:build integration

package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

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
			Values: json.RawMessage(`{"region":"us-east-1"}`),
			Type:   provider.ProviderType{ID: s.providerTypeID},
		}
		created, err := repo.Create(ctx, s.infraID, p)
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal(created.Obj.ID, got.Obj.ID)
		s.Equal("my-provider", got.Obj.Name)
		s.JSONEq(`{"region":"us-east-1"}`, string(got.Obj.Values))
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

func (s *ProviderRepositorySuite) TestUpdatePreservesName() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderRepository) {
		created, err := repo.Create(ctx, s.infraID, newProvider("my-provider", s.providerTypeID))
		s.Require().NoError(err)

		updated := created.Obj
		updated.Name = "renamed"
		updated.Values = json.RawMessage(`{"region":"eu-west-1"}`)
		err = repo.Update(ctx, updated)
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, updated.ID)
		s.Require().NoError(err)
		s.Equal("my-provider", got.Obj.Name)
		s.JSONEq(`{"region":"eu-west-1"}`, string(got.Obj.Values))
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

func (s *ProviderRepositorySuite) TestDeleteCascadesDynamicBlockDependents() {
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
		s.Require().NoError(err)

		_, err = repo.GetByID(ctx, created.Obj.ID)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
		s.False(s.blockExists(providerBlockID))
		s.False(s.blockExists(dependentBlockID))
	})
}

func (s *ProviderRepositorySuite) TestGetDeletePreviewShowsDynamicBlockCascades() {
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
		s.Equal(0, preview.PreventingDeletion.Total)
		s.Equal(2, preview.CascadeDeleted.Total)
		blocks, ok := previewEntity(preview.CascadeDeleted, meta.EntityTypeBlock)
		s.Require().True(ok)
		s.ElementsMatch([]int64{providerBlockID, dependentBlockID}, previewLinkIDs(blocks))
	})
}

func (s *ProviderRepositorySuite) TestStateReferencesPreventDeletion() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderRepository) {
		created, err := repo.Create(ctx, s.infraID, newProvider("my-provider", s.providerTypeID))
		s.Require().NoError(err)
		for _, test := range []struct {
			name, state string
			blocked     bool
		}{
			{"empty state", `{}`, false},
			{"no resources", `{"resources":[]}`, false},
			{"different alias", `{"resources":[{"provider":"provider[\"registry.terraform.io/hashicorp/aws\"].other-my-provider"}]}`, false},
			{"module-local alias", `{"resources":[{"provider":"module.child.provider[\"example.org/vendor/aws\"].my-provider"}]}`, false},
			{"state-only provider", `{"resources":[{"provider":"provider[\"example.org/vendor/aws\"].my-provider"},{"provider":"provider[\"example.org/vendor/aws\"].my-provider"}]}`, true},
		} {
			s.Run(test.name, func() {
				_, err := s.Pool.Exec(ctx, "UPDATE infra_scopes SET state = $1 WHERE id = $2", test.state, s.scopeID)
				s.Require().NoError(err)
				preview, err := repo.GetDeletePreview(ctx, created.Obj.ID)
				s.Require().NoError(err)
				if test.blocked {
					s.Equal(1, preview.PreventingDeletion.Total)
					s.Equal(meta.EntityTypeInfraScope, preview.PreventingDeletion.Entities[0].Entity)
					s.Equal([]meta.Link{{ID: s.scopeID, Name: "prod"}}, preview.PreventingDeletion.Entities[0].Items)
					err = repo.Delete(ctx, created.Obj.ID)
					s.Require().Error(err)
					s.ErrorContains(err, "still referenced by state")
					_, err = repo.GetByID(ctx, created.Obj.ID)
					s.Require().NoError(err)
				} else {
					s.Zero(preview.PreventingDeletion.Total)
				}
			})
		}
		otherInfraID := s.createInfra("other")
		_, err = s.Pool.Exec(ctx, "UPDATE infra_scopes SET infra_id = $1 WHERE id = $2", otherInfraID, s.scopeID)
		s.Require().NoError(err)
		preview, err := repo.GetDeletePreview(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Zero(preview.PreventingDeletion.Total)
		s.Require().NoError(repo.Delete(ctx, created.Obj.ID))
	})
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
		Values: json.RawMessage(`{}`),
		Type:   provider.ProviderType{ID: providerTypeID},
	}
}

func TestProviderRepositorySuite(t *testing.T) {
	suite.Run(t, new(ProviderRepositorySuite))
}
