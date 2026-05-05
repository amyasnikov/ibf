//go:build integration

package repositories

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	"github.com/amyasnikov/iacinator/internal/infra/db"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/tests/integration/helpers"
)

type InfraTenantRepositorySuite struct {
	helpers.DBSuite
	ownerTeamID   int64
	granteeTeamID int64
	infraID       int64
}

func (s *InfraTenantRepositorySuite) SetupTest() {
	s.TruncateTables("infra_tenants", "infras", "teams")
	s.ownerTeamID = s.createTeam("OWN", "Owner Team")
	s.granteeTeamID = s.createTeam("APP", "App Team")
	s.infraID = s.createInfra(s.ownerTeamID, "core", 3)
}

func (s *InfraTenantRepositorySuite) TestCreateAndGetByID() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraTenantRepository) {
		created, err := repo.Create(ctx, s.infraID, &s.granteeTeamID, newTenant("prod", "prd"))
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal("prod", got.Obj.Name)
		s.Equal("prd", got.Obj.Deduplicator)
		s.Equal(s.infraID, got.GetLink("Infra").ID)
		s.Equal("core", got.GetLink("Infra").Name)
		s.Equal(s.granteeTeamID, got.GetLink("GrantedTo").ID)
		s.Equal("APP", got.GetLink("GrantedTo").Name)
		s.Empty(got.Obj.State)
		s.Nil(got.Obj.Blocks)
	})
}

func (s *InfraTenantRepositorySuite) TestCreateWithoutGrant() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraTenantRepository) {
		created, err := repo.Create(ctx, s.infraID, nil, newTenant("prod", "prd"))
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.True(got.GetLink("GrantedTo").IsEmpty())
	})
}

func (s *InfraTenantRepositorySuite) TestListFilterByInfraID() {
	ctx := context.Background()
	otherInfraID := s.createInfra(s.ownerTeamID, "edge", 3)
	s.withRepo(ctx, func(repo repository.InfraTenantRepository) {
		_, err := repo.Create(ctx, s.infraID, &s.granteeTeamID, newTenant("prod", "prd"))
		s.Require().NoError(err)
		_, err = repo.Create(ctx, s.infraID, nil, newTenant("dev", "dev"))
		s.Require().NoError(err)
		_, err = repo.Create(ctx, otherInfraID, nil, newTenant("other", "oth"))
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
		for _, item := range list.Items {
			s.Equal(s.infraID, item.GetLink("Infra").ID)
		}
	})
}

func (s *InfraTenantRepositorySuite) TestCreateDuplicateNameInSameInfra() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraTenantRepository) {
		_, err := repo.Create(ctx, s.infraID, nil, newTenant("prod", "prd"))
		s.Require().NoError(err)

		_, err = repo.Create(ctx, s.infraID, nil, newTenant("prod", "dev"))
		s.Require().Error(err)
		s.Contains(err.Error(), "Name")
	})
}

func (s *InfraTenantRepositorySuite) TestCreateDuplicateDeduplicatorInSameInfra() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraTenantRepository) {
		_, err := repo.Create(ctx, s.infraID, nil, newTenant("prod", "prd"))
		s.Require().NoError(err)

		_, err = repo.Create(ctx, s.infraID, nil, newTenant("dev", "prd"))
		s.Require().Error(err)
		s.Contains(err.Error(), "Deduplicator")
	})
}

func (s *InfraTenantRepositorySuite) TestUpdateClearsGrant() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraTenantRepository) {
		created, err := repo.Create(ctx, s.infraID, &s.granteeTeamID, newTenant("prod", "prd"))
		s.Require().NoError(err)

		tenant := created.Obj
		tenant.Infra.ID = s.infraID
		tenant.Name = "renamed"
		err = repo.Update(ctx, nil, tenant)
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal("renamed", got.Obj.Name)
		s.True(got.GetLink("GrantedTo").IsEmpty())
	})
}

func (s *InfraTenantRepositorySuite) TestDelete() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.InfraTenantRepository) {
		created, err := repo.Create(ctx, s.infraID, nil, newTenant("prod", "prd"))
		s.Require().NoError(err)

		err = repo.Delete(ctx, created.Obj.ID)
		s.Require().NoError(err)

		_, err = repo.GetByID(ctx, created.Obj.ID)
		s.Require().True(errors.Is(err, db.ErrNotFound))
	})
}

func (s *InfraTenantRepositorySuite) withRepo(
	ctx context.Context,
	fn func(repo repository.InfraTenantRepository),
) {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	fn(uow.InfraTenantRepo())
}

func (s *InfraTenantRepositorySuite) createTeam(shortName, fullName string) int64 {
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

func (s *InfraTenantRepositorySuite) createInfra(teamID int64, name string, dedupLength int) int64 {
	row := s.Pool.QueryRow(
		s.Ctx,
		`INSERT INTO infras (team_id, name, description, type, dedup_is_suffix, dedup_length)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id`,
		teamID,
		name,
		name+" infra",
		domaininfra.InfraTypeTerraform,
		false,
		dedupLength,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func newTenant(name, deduplicator string) domaininfra.InfraTenant {
	return domaininfra.InfraTenant{
		Name:         name,
		Deduplicator: deduplicator,
	}
}

func TestInfraTenantRepositorySuite(t *testing.T) {
	suite.Run(t, new(InfraTenantRepositorySuite))
}
