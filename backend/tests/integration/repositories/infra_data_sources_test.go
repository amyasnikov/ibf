//go:build integration

package repositories

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/iacinator/internal/infra/db"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/tests/integration/helpers"
)

type InfraDataSourceRepositorySuite struct {
	helpers.DBSuite
	ownerTeamID int64
	infraID     int64
	dsID        int64
}

func (s *InfraDataSourceRepositorySuite) SetupTest() {
	s.TruncateTables(
		"infra_data_sources",
		"data_files",
		"data_sources",
		"infras",
		"teams",
	)
	s.ownerTeamID = s.createTeam("OWNR", "Owner Team")
	s.infraID = s.createInfra(s.ownerTeamID, "core")
	s.dsID = s.createDataSource(s.ownerTeamID, "modules")
}

func (s *InfraDataSourceRepositorySuite) createTeam(shortName, fullName string) int64 {
	row := s.Pool.QueryRow(s.Ctx,
		`INSERT INTO teams (short_name, full_name) VALUES ($1, $2) RETURNING id`,
		shortName, fullName,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *InfraDataSourceRepositorySuite) createInfra(teamID int64, name string) int64 {
	row := s.Pool.QueryRow(s.Ctx,
		`INSERT INTO infras (team_id, name, description, type, dedup_is_suffix)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		teamID, name, "desc", "terraform", false,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *InfraDataSourceRepositorySuite) createDataSource(teamID int64, name string) int64 {
	row := s.Pool.QueryRow(s.Ctx,
		`INSERT INTO data_sources (team_id, name, type, type_values)
		 VALUES ($1, $2, 'local', '{}') RETURNING id`,
		teamID, name,
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *InfraDataSourceRepositorySuite) withRepo(
	ctx context.Context,
	fn func(repo repository.InfraDataSourceRepository),
) {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	fn(uow.InfraDataSourceRepo())
}

func (s *InfraDataSourceRepositorySuite) refCount(infraID, dataSourceID int64) int {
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

func (s *InfraDataSourceRepositorySuite) TestApplyRefCountDelta_IncrementAndDecrement() {
	ctx := context.Background()

	s.withRepo(ctx, func(repo repository.InfraDataSourceRepository) {
		err := repo.ApplyRefCountDelta(ctx, s.infraID, nil, []int64{s.dsID})
		s.Require().NoError(err)
	})
	s.Equal(1, s.refCount(s.infraID, s.dsID))

	s.withRepo(ctx, func(repo repository.InfraDataSourceRepository) {
		err := repo.ApplyRefCountDelta(ctx, s.infraID, nil, []int64{s.dsID})
		s.Require().NoError(err)
	})
	s.Equal(2, s.refCount(s.infraID, s.dsID))

	s.withRepo(ctx, func(repo repository.InfraDataSourceRepository) {
		err := repo.ApplyRefCountDelta(ctx, s.infraID, []int64{s.dsID}, nil)
		s.Require().NoError(err)
	})
	s.Equal(1, s.refCount(s.infraID, s.dsID))

	s.withRepo(ctx, func(repo repository.InfraDataSourceRepository) {
		err := repo.ApplyRefCountDelta(ctx, s.infraID, []int64{s.dsID}, nil)
		s.Require().NoError(err)
	})
	s.Equal(0, s.refCount(s.infraID, s.dsID))
}

func (s *InfraDataSourceRepositorySuite) TestApplyRefCountDelta_DecrementMissingRow() {
	ctx := context.Background()

	s.withRepo(ctx, func(repo repository.InfraDataSourceRepository) {
		err := repo.ApplyRefCountDelta(ctx, s.infraID, []int64{s.dsID}, nil)
		s.Require().Error(err)
		s.True(errors.Is(err, repository.ErrNotFound))
	})
}

func TestInfraDataSourceRepositorySuite(t *testing.T) {
	suite.Run(t, new(InfraDataSourceRepositorySuite))
}
