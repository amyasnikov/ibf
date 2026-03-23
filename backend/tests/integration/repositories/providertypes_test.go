//go:build integration

package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	"github.com/amyasnikov/iacinator/internal/domain/provider"
	"github.com/amyasnikov/iacinator/internal/infra/db"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/tests/integration/helpers"
)

type ProviderTypeRepositorySuite struct {
	helpers.DBSuite
	teamID  int64
	infraID int64
}

func (s *ProviderTypeRepositorySuite) SetupTest() {
	s.TruncateTables("provider_types", "infras", "teams")
	s.teamID = s.createTeam("TST", "Test Team")
	s.infraID = s.createInfra("core")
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

		items, err := repo.GetList(
			ctx,
			repository.WithInfraID(s.infraID),
			repository.WithPage(1),
			repository.WithPageSize(10),
		)
		s.Require().NoError(err)
		s.Len(items, 2)
	})
}

func (s *ProviderTypeRepositorySuite) TestGetByID() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderTypeRepository) {
		created, err := repo.Create(ctx, s.infraID, provider.ProviderType{
			Name:            "aws",
			Link:            "hashicorp/aws",
			Version:         "1.2.3",
			Schema: provider.ProviderSchema{
				Provider: json.RawMessage(`{"title":"AWS"}`),
			},
			SchemaIsSyncing: true,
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
		s.True(got.Obj.SchemaIsSyncing)
		s.Equal(s.infraID, got.GetRelatedFieldID("Infra"))
	})
}

func (s *ProviderTypeRepositorySuite) TestGetByIDNotFound() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderTypeRepository) {
		_, err := repo.GetByID(ctx, 999)
		s.Require().True(errors.Is(err, db.ErrNotFound))
	})
}

func (s *ProviderTypeRepositorySuite) TestCreateDuplicateNameInSameInfra() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderTypeRepository) {
		_, err := repo.Create(ctx, s.infraID, newProviderType("aws", "hashicorp/aws", "1.2.3"))
		s.Require().NoError(err)

		_, err = repo.Create(ctx, s.infraID, newProviderType("aws", "hashicorp/awscc", "1.2.3"))
		s.Require().Error(err)
		s.Contains(err.Error(), "Name")
	})
}

func (s *ProviderTypeRepositorySuite) TestCreateDuplicateLinkVersionInSameInfra() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.ProviderTypeRepository) {
		_, err := repo.Create(ctx, s.infraID, newProviderType("aws", "hashicorp/aws", "1.2.3"))
		s.Require().NoError(err)

		_, err = repo.Create(ctx, s.infraID, newProviderType("aws-alt", "hashicorp/aws", "1.2.3"))
		s.Require().Error(err)
		s.Contains(err.Error(), "Version")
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
		updated.SchemaIsSyncing = true
		updated.Schema = provider.ProviderSchema{
			Provider: json.RawMessage(`{"title":"Updated"}`),
		}
		err = repo.Update(ctx, updated)
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, updated.ID)
		s.Require().NoError(err)
		s.Equal("1.2.4", got.Obj.Version)
		s.True(got.Obj.SchemaIsSyncing)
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
			repository.Field{Name: "schema_is_syncing", Value: true},
			repository.Field{Name: "schema", Value: json.RawMessage(schemaPayload)},
		)
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.True(got.Obj.SchemaIsSyncing)
		wantFld, err := json.Marshal(provider.ProviderSchema{
			Provider: json.RawMessage(`{"title":"AWS Schema"}`),
		})
		s.Require().NoError(err)
		gotFld, err := json.Marshal(got.Obj.Schema)
		s.Require().NoError(err)
		s.JSONEq(string(wantFld), string(gotFld))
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
		s.Require().True(errors.Is(err, db.ErrNotFound))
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

func newProviderType(name, link, version string) provider.ProviderType {
	return provider.ProviderType{
		Name:            name,
		Link:            link,
		Version:         version,
		Schema:          provider.EmptyProviderSchema,
		SchemaIsSyncing: false,
	}
}

func TestProviderTypeRepositorySuite(t *testing.T) {
	suite.Run(t, new(ProviderTypeRepositorySuite))
}
