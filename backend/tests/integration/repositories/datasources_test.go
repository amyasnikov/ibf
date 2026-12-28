//go:build integration

package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/ibf/internal/domain/datasource"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/infra/db"
	"github.com/amyasnikov/ibf/internal/ports/repository"
	"github.com/amyasnikov/ibf/tests/integration/helpers"
)

type DataSourceRepositorySuite struct {
	helpers.DBSuite
	teamID int64
}

func (s *DataSourceRepositorySuite) SetupTest() {
	s.TruncateTables(
		"dynamic_relations",
		"blocks",
		"block_templates",
		"data_files",
		"data_sources",
		"infras",
		"teams",
	)
	s.teamID = s.createTeam()
}

func (s *DataSourceRepositorySuite) TestCount() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.DataSourceRepository) {
		_, err := repo.Create(ctx, s.teamID, newLocalDataSource("ds-one"))
		s.Require().NoError(err)
		_, err = repo.Create(ctx, s.teamID, newLocalDataSource("ds-two"))
		s.Require().NoError(err)

		count, err := repo.Count(ctx)
		s.Require().NoError(err)
		s.Equal(2, count)
	})
}

func (s *DataSourceRepositorySuite) TestGetList() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.DataSourceRepository) {
		_, err := repo.Create(ctx, s.teamID, newLocalDataSource("ds-one"))
		s.Require().NoError(err)
		_, err = repo.Create(ctx, s.teamID, newLocalDataSource("ds-two"))
		s.Require().NoError(err)

		list, err := repo.GetList(ctx, repository.WithPage(1), repository.WithPageSize(10))
		s.Require().NoError(err)
		s.Len(list.Items, 2)
		s.Equal(10, list.PageSize)
		s.containsDataSourceNames(list.Items, []string{"ds-one", "ds-two"})
	})
}

func (s *DataSourceRepositorySuite) TestGetByID() {
	ctx := context.Background()
	var dsID int64
	s.withRepo(ctx, func(repo repository.DataSourceRepository) {
		created, err := repo.Create(ctx, s.teamID, newLocalDataSource("ds-one"))
		s.Require().NoError(err)
		dsID = created.Obj.ID
	})

	s.withRepo(ctx, func(repo repository.DataSourceRepository) {
		got, err := repo.GetByID(ctx, dsID)
		s.Require().NoError(err)
		s.Equal(dsID, got.Obj.ID)
		s.Equal("ds-one", got.Obj.Name)
		s.Equal(datasource.DataSourceTypeLocal, got.Obj.Type)
		s.Equal(0, got.GetRelatedCounter("DataFile"))
	})
}

func (s *DataSourceRepositorySuite) TestGetByDataFileID() {
	ctx := context.Background()
	var dataFileID int64
	s.withRepo(ctx, func(repo repository.DataSourceRepository) {
		created, err := repo.Create(ctx, s.teamID, newLocalDataSource("ds-one"))
		s.Require().NoError(err)
		dataFileID = s.insertDataFile(ctx, created.Obj.ID)
	})

	s.withRepo(ctx, func(repo repository.DataSourceRepository) {
		got, err := repo.GetByDataFileID(ctx, dataFileID)
		s.Require().NoError(err)
		s.Equal("ds-one", got.Obj.Name)
		s.Equal(1, got.GetRelatedCounter("DataFile"))
	})
}

func (s *DataSourceRepositorySuite) TestCreate() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.DataSourceRepository) {
		created, err := repo.Create(ctx, s.teamID, newLocalDataSource("ds-one"))
		s.Require().NoError(err)
		s.NotZero(created.Obj.ID)
		s.False(created.CreatedAt.IsZero())
		s.False(created.UpdatedAt.IsZero())
		s.Equal("ds-one", created.Obj.Name)
	})
}

func (s *DataSourceRepositorySuite) TestRESTJSONBRoundTrip() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.DataSourceRepository) {
		source := datasource.GenericDataSource{
			Name: "netbox",
			Type: datasource.DataSourceTypeREST,
			TypeValues: map[string]any{
				"base_url": "https://netbox.example.com",
				"headers": []any{
					map[string]any{"name": "Authorization", "value": "Token secret", "secret": true},
					map[string]any{"name": "X-Public", "value": "visible"},
				},
				"endpoints": []any{map[string]any{
					"path": "/api/dcim/devices/?limit=100",
					"file": "netbox/devices.json",
					"jq":   ".results",
					"pagination": map[string]any{
						"query_param": "offset", "start_from": json.Number("0"), "increment_by": json.Number("100"),
					},
				}},
			},
		}
		s.Require().NoError(source.Validate())
		created, err := repo.Create(ctx, s.teamID, source)
		s.Require().NoError(err)

		stored, err := repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		rest, err := stored.Obj.AsRESTDataSource()
		s.Require().NoError(err)
		s.Equal("https://netbox.example.com", rest.BaseURL)
		s.Equal([]datasource.RESTHeader{
			{Name: "Authorization", Value: "Token secret", Secret: true},
			{Name: "X-Public", Value: "visible"},
		}, rest.Headers)
		s.Require().Len(rest.Endpoints, 1)
		s.Equal(".results", rest.Endpoints[0].JQ)
		s.Equal(datasource.RESTPagination{
			QueryParam: "offset", StartFrom: 0, IncrementBy: 100,
		}, *rest.Endpoints[0].Pagination)
	})
}

func (s *DataSourceRepositorySuite) TestUpdate() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.DataSourceRepository) {
		created, err := repo.Create(ctx, s.teamID, newLocalDataSource("ds-one"))
		s.Require().NoError(err)

		updated := created.Obj
		updated.Name = "ds-updated"
		err = repo.Update(ctx, updated)
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, updated.ID)
		s.Require().NoError(err)
		s.Equal("ds-updated", got.Obj.Name)
	})
}

func (s *DataSourceRepositorySuite) TestDelete() {
	ctx := context.Background()
	var dsID int64
	s.withRepo(ctx, func(repo repository.DataSourceRepository) {
		created, err := repo.Create(ctx, s.teamID, newLocalDataSource("ds-one"))
		s.Require().NoError(err)
		dsID = created.Obj.ID

		err = repo.Delete(ctx, dsID)
		s.Require().NoError(err)
	})

	s.withRepo(ctx, func(repo repository.DataSourceRepository) {
		_, err := repo.GetByID(ctx, dsID)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *DataSourceRepositorySuite) TestDeleteBlockedWhenUsedAsIaCDataSource() {
	ctx := context.Background()
	var dsID int64
	s.withRepo(ctx, func(repo repository.DataSourceRepository) {
		created, err := repo.Create(ctx, s.teamID, newLocalDataSource("modules"))
		s.Require().NoError(err)
		dsID = created.Obj.ID
		infraID := s.insertInfra(ctx)
		s.insertBlockTemplate(ctx, "network", infraID, dsID, nil)

		err = repo.Delete(ctx, dsID)
		s.requireDeletionBlocked(err)
	})
}

func (s *DataSourceRepositorySuite) TestGetDeletePreviewShowsBlockersAndCascades() {
	ctx := context.Background()
	s.withRepo(ctx, func(repo repository.DataSourceRepository) {
		created, err := repo.Create(ctx, s.teamID, newLocalDataSource("modules"))
		s.Require().NoError(err)
		dataFileID := s.insertDataFile(ctx, created.Obj.ID)
		infraID := s.insertInfra(ctx)
		templateID := s.insertBlockTemplate(ctx, "network", infraID, created.Obj.ID, nil)

		preview, err := repo.GetDeletePreview(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal(1, preview.PreventingDeletion.Total)
		blockTemplates, ok := previewEntity(preview.PreventingDeletion, meta.EntityTypeBlockTemplate)
		s.Require().True(ok)
		s.Equal([]int64{templateID}, previewLinkIDs(blockTemplates))
		s.Equal(1, blockTemplates.Total)
		s.Equal("network", blockTemplates.Items[0].Name)

		s.Equal(1, preview.CascadeDeleted.Total)
		dataFiles, ok := previewEntity(preview.CascadeDeleted, meta.EntityTypeDataFile)
		s.Require().True(ok)
		s.Equal([]int64{dataFileID}, previewLinkIDs(dataFiles))
		s.Equal("file.txt", dataFiles.Items[0].Name)
	})
}

func (s *DataSourceRepositorySuite) TestDeleteBlockedWhenUsedAsValidatorDataSource() {
	ctx := context.Background()
	var validatorDSID int64
	s.withRepo(ctx, func(repo repository.DataSourceRepository) {
		moduleDS, err := repo.Create(ctx, s.teamID, newLocalDataSource("modules"))
		s.Require().NoError(err)
		validatorDS, err := repo.Create(ctx, s.teamID, newLocalDataSource("validators"))
		s.Require().NoError(err)
		validatorDSID = validatorDS.Obj.ID
		infraID := s.insertInfra(ctx)
		s.insertBlockTemplate(ctx, "network", infraID, moduleDS.Obj.ID, &validatorDSID)

		err = repo.Delete(ctx, validatorDSID)
		s.requireDeletionBlocked(err)
	})
}

func (s *DataSourceRepositorySuite) withRepo(ctx context.Context, fn func(repo repository.DataSourceRepository)) {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	fn(uow.DataSourceRepo())
}

func (s *DataSourceRepositorySuite) insertDataFile(ctx context.Context, dataSourceID int64) int64 {
	row := s.Pool.QueryRow(
		ctx,
		`INSERT INTO data_files (data_source_id, path, data, checksum)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id`,
		dataSourceID,
		"file.txt",
		[]byte("data"),
		"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *DataSourceRepositorySuite) insertInfra(ctx context.Context) int64 {
	row := s.Pool.QueryRow(
		ctx,
		"INSERT INTO infras (team_id, name) VALUES ($1, $2) RETURNING id",
		s.teamID,
		"core",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *DataSourceRepositorySuite) insertBlockTemplate(
	ctx context.Context,
	name string,
	infraID int64,
	iacDataSourceID int64,
	validatorDataSourceID *int64,
) int64 {
	validatorType := ""
	validatorPath := ""
	if validatorDataSourceID != nil {
		validatorType = "javascript"
		validatorPath = "validate.js"
	}
	row := s.Pool.QueryRow(
		ctx,
		`INSERT INTO block_templates (
			infra_id,
			name,
			validator_type,
			validator_data_source,
			validator_path,
			iac_data_source_id,
			iac_path
		)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING id`,
		infraID,
		name,
		validatorType,
		validatorDataSourceID,
		validatorPath,
		iacDataSourceID,
		"modules/network",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *DataSourceRepositorySuite) requireDeletionBlocked(err error) {
	var expected interface {
		ErrorKind() meta.ErrorKind
	}
	s.Require().ErrorAs(err, &expected)
	s.Equal(meta.ErrorKindDeletionBlocked, expected.ErrorKind())
}

func (s *DataSourceRepositorySuite) containsDataSourceNames(
	items []meta.WithMeta[datasource.GenericDataSource],
	names []string,
) {
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		seen[item.Obj.Name] = struct{}{}
	}
	for _, name := range names {
		_, ok := seen[name]
		s.Require().True(ok)
	}
}

func (s *DataSourceRepositorySuite) createTeam() int64 {
	row := s.Pool.QueryRow(
		s.Ctx,
		"INSERT INTO teams (short_name, full_name) VALUES ($1, $2) RETURNING id",
		"TST", "Test Team",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func newLocalDataSource(name string) datasource.GenericDataSource {
	return datasource.GenericDataSource{
		Name:       name,
		Type:       datasource.DataSourceTypeLocal,
		TypeValues: map[string]any{},
	}
}

func TestDataSourceRepositorySuite(t *testing.T) {
	suite.Run(t, new(DataSourceRepositorySuite))
}
