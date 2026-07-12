//go:build integration

package repositories

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/infra/db"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/tests/integration/helpers"
)

type DataFileRepositorySuite struct {
	helpers.DBSuite
	teamID int64
}

func (s *DataFileRepositorySuite) SetupTest() {
	s.TruncateTables("data_files", "data_sources", "teams")
	s.teamID = s.createTeam()
}

func (s *DataFileRepositorySuite) TestCount() {
	ctx := context.Background()
	dsID := s.createDataSource(ctx, "ds-one")
	s.withRepo(ctx, func(repo repository.DataFileRepository) {
		_, err := repo.Create(ctx, dsID, newDataFile("one.txt", []byte("one")))
		s.Require().NoError(err)
		_, err = repo.Create(ctx, dsID, newDataFile("two.txt", []byte("two")))
		s.Require().NoError(err)

		count, err := repo.Count(ctx, repository.WithDataSourceID(dsID))
		s.Require().NoError(err)
		s.Equal(2, count)
	})
}

func (s *DataFileRepositorySuite) TestGetList() {
	ctx := context.Background()
	dsID := s.createDataSource(ctx, "ds-one")
	s.withRepo(ctx, func(repo repository.DataFileRepository) {
		_, err := repo.Create(ctx, dsID, newDataFile("one.txt", []byte("one")))
		s.Require().NoError(err)
		_, err = repo.Create(ctx, dsID, newDataFile("two.txt", []byte("two")))
		s.Require().NoError(err)

		list, err := repo.GetList(ctx, repository.WithDataSourceID(dsID))
		s.Require().NoError(err)
		s.Len(list.Items, 2)
		s.containsDataFilePaths(list.Items, []string{"one.txt", "two.txt"})
	})
}

func (s *DataFileRepositorySuite) TestGetListWithFilePrefix() {
	ctx := context.Background()
	dsID := s.createDataSource(ctx, "ds-one")
	otherDSID := s.createDataSource(ctx, "ds-two")
	prefix := filepath.Join("modules", "aws") + string(filepath.Separator)
	literalDir := `special%_\`
	literalPrefix := literalDir + string(filepath.Separator)

	s.withRepo(ctx, func(repo repository.DataFileRepository) {
		paths := []string{
			filepath.Join("modules", "aws", "main.tf"),
			filepath.Join("modules", "aws", "nested", "variables.tf"),
			filepath.Join("modules", "aws-extra", "main.tf"),
			filepath.Join("modules", "gcp", "main.tf"),
			filepath.Join(literalDir, "match.tf"),
			filepath.Join("specialABX", "decoy.tf"),
		}
		for _, path := range paths {
			_, err := repo.Create(ctx, dsID, newDataFile(path, []byte(path)))
			s.Require().NoError(err)
		}
		_, err := repo.Create(
			ctx,
			otherDSID,
			newDataFile(filepath.Join("modules", "aws", "other.tf"), []byte("other")),
		)
		s.Require().NoError(err)

		list, err := repo.GetList(
			ctx,
			repository.WithDataSourceID(dsID),
			repository.WithFilePrefix(prefix),
		)
		s.Require().NoError(err)
		s.Len(list.Items, 2)
		s.containsDataFilePaths(list.Items, []string{
			filepath.Join("modules", "aws", "main.tf"),
			filepath.Join("modules", "aws", "nested", "variables.tf"),
		})

		count, err := repo.Count(
			ctx,
			repository.WithDataSourceID(dsID),
			repository.WithFilePrefix(prefix),
		)
		s.Require().NoError(err)
		s.Equal(2, count)

		literalList, err := repo.GetList(
			ctx,
			repository.WithDataSourceID(dsID),
			repository.WithFilePrefix(literalPrefix),
		)
		s.Require().NoError(err)
		s.Len(literalList.Items, 1)
		s.Equal(filepath.Join(literalDir, "match.tf"), literalList.Items[0].Obj.Path)
	})
}

func (s *DataFileRepositorySuite) TestGetListPaginated() {
	ctx := context.Background()
	dsID := s.createDataSource(ctx, "ds-one")
	s.withRepo(ctx, func(repo repository.DataFileRepository) {
		_, err := repo.Create(ctx, dsID, newDataFile("one.txt", []byte("one")))
		s.Require().NoError(err)
		_, err = repo.Create(ctx, dsID, newDataFile("two.txt", []byte("two")))
		s.Require().NoError(err)
		_, err = repo.Create(ctx, dsID, newDataFile("three.txt", []byte("three")))
		s.Require().NoError(err)
		_, err = repo.Create(ctx, dsID, newDataFile("four.txt", []byte("four")))
		s.Require().NoError(err)

		firstPage, err := repo.GetList(ctx,
			repository.WithDataSourceID(dsID),
			repository.WithPage(1),
			repository.WithPageSize(2),
		)
		s.Require().NoError(err)
		s.Len(firstPage.Items, 2)
		s.Equal(2, firstPage.PageSize)

		secondPage, err := repo.GetList(ctx,
			repository.WithDataSourceID(dsID),
			repository.WithPage(2),
			repository.WithPageSize(2),
		)
		s.Require().NoError(err)
		s.Len(secondPage.Items, 2)
		s.Equal(2, secondPage.PageSize)

		s.assertDistinctPages(firstPage.Items, secondPage.Items)
	})
}

func (s *DataFileRepositorySuite) TestFillContents() {
	ctx := context.Background()
	dsID := s.createDataSource(ctx, "ds-one")
	payload := []byte("payload")
	s.withRepo(ctx, func(repo repository.DataFileRepository) {
		created, err := repo.Create(ctx, dsID, newDataFile("one.txt", payload))
		s.Require().NoError(err)

		df := datasource.DataFile{ID: created.Obj.ID}
		err = repo.FillContents(ctx, &df)
		s.Require().NoError(err)
		s.Equal(payload, df.Data)
	})
}

func (s *DataFileRepositorySuite) TestBulkCreate() {
	ctx := context.Background()
	dsID := s.createDataSource(ctx, "ds-one")
	s.withRepo(ctx, func(repo repository.DataFileRepository) {
		first := newDataFile("one.txt", []byte("one"))
		second := newDataFile("two.txt", []byte("two"))

		err := repo.BulkCreate(ctx, dsID, []datasource.DataFile{first, second})
		s.Require().NoError(err)

		count, err := repo.Count(ctx, repository.WithDataSourceID(dsID))
		s.Require().NoError(err)
		s.Equal(2, count)
	})
}

func (s *DataFileRepositorySuite) TestBulkUpdate() {
	ctx := context.Background()
	dsID := s.createDataSource(ctx, "ds-one")
	s.withRepo(ctx, func(repo repository.DataFileRepository) {
		created, err := repo.Create(ctx, dsID, newDataFile("one.txt", []byte("one")))
		s.Require().NoError(err)

		updated := created.Obj
		updated.Path = "renamed.txt"
		updated.Data = []byte("updated")
		s.Require().NoError(updated.CalculateChecksum())

		err = repo.BulkUpdate(ctx, []datasource.DataFile{updated})
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, updated.ID)
		s.Require().NoError(err)
		s.Equal("renamed.txt", got.Obj.Path)
		s.Equal(updated.Checksum, got.Obj.Checksum)

		df := datasource.DataFile{ID: updated.ID}
		err = repo.FillContents(ctx, &df)
		s.Require().NoError(err)
		s.Equal([]byte("updated"), df.Data)
	})
}

func (s *DataFileRepositorySuite) TestBulkDelete() {
	ctx := context.Background()
	dsID := s.createDataSource(ctx, "ds-one")
	s.withRepo(ctx, func(repo repository.DataFileRepository) {
		first, err := repo.Create(ctx, dsID, newDataFile("one.txt", []byte("one")))
		s.Require().NoError(err)
		second, err := repo.Create(ctx, dsID, newDataFile("two.txt", []byte("two")))
		s.Require().NoError(err)

		err = repo.BulkDelete(ctx, []int64{first.Obj.ID, second.Obj.ID})
		s.Require().NoError(err)

		count, err := repo.Count(ctx, repository.WithDataSourceID(dsID))
		s.Require().NoError(err)
		s.Equal(0, count)
	})
}

func (s *DataFileRepositorySuite) TestGetByID() {
	ctx := context.Background()
	dsID := s.createDataSource(ctx, "ds-one")
	s.withRepo(ctx, func(repo repository.DataFileRepository) {
		created, err := repo.Create(ctx, dsID, newDataFile("one.txt", []byte("one")))
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal("one.txt", got.Obj.Path)
		s.Equal(created.Obj.Checksum, got.Obj.Checksum)
		s.Equal(dsID, got.GetLink("DataSource").ID)
	})
}

func (s *DataFileRepositorySuite) TestGetByDataSourceAndPath() {
	ctx := context.Background()
	firstDSID := s.createDataSource(ctx, "ds-one")
	secondDSID := s.createDataSource(ctx, "ds-two")
	s.withRepo(ctx, func(repo repository.DataFileRepository) {
		_, err := repo.Create(ctx, firstDSID, newDataFile("validate.js", []byte("first")))
		s.Require().NoError(err)
		_, err = repo.Create(ctx, secondDSID, newDataFile("validate.js", []byte("second")))
		s.Require().NoError(err)

		got, err := repo.GetByDataSourceAndPath(ctx, secondDSID, "validate.js")
		s.Require().NoError(err)
		s.Equal(secondDSID, got.GetLink("DataSource").ID)
		s.Equal("validate.js", got.Obj.Path)
		s.Equal([]byte("second"), got.Obj.Data)

		_, err = repo.GetByDataSourceAndPath(ctx, firstDSID, "missing.js")
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *DataFileRepositorySuite) TestCreate() {
	ctx := context.Background()
	dsID := s.createDataSource(ctx, "ds-one")
	s.withRepo(ctx, func(repo repository.DataFileRepository) {
		created, err := repo.Create(ctx, dsID, newDataFile("one.txt", []byte("one")))
		s.Require().NoError(err)
		s.NotZero(created.Obj.ID)
		s.Equal("one.txt", created.Obj.Path)
		s.Equal(dsID, created.GetLink("DataSource").ID)
		s.False(created.CreatedAt.IsZero())
		s.False(created.UpdatedAt.IsZero())
	})
}

func (s *DataFileRepositorySuite) TestUpdate() {
	ctx := context.Background()
	dsID := s.createDataSource(ctx, "ds-one")
	s.withRepo(ctx, func(repo repository.DataFileRepository) {
		created, err := repo.Create(ctx, dsID, newDataFile("one.txt", []byte("one")))
		s.Require().NoError(err)

		updated := created.Obj
		updated.Path = "renamed.txt"
		updated.Data = []byte("updated")
		s.Require().NoError(updated.CalculateChecksum())

		err = repo.Update(ctx, updated)
		s.Require().NoError(err)

		got, err := repo.GetByID(ctx, updated.ID)
		s.Require().NoError(err)
		s.Equal("renamed.txt", got.Obj.Path)
		s.Equal(updated.Checksum, got.Obj.Checksum)
	})
}

func (s *DataFileRepositorySuite) TestDelete() {
	ctx := context.Background()
	dsID := s.createDataSource(ctx, "ds-one")
	var fileID int64
	s.withRepo(ctx, func(repo repository.DataFileRepository) {
		created, err := repo.Create(ctx, dsID, newDataFile("one.txt", []byte("one")))
		s.Require().NoError(err)
		fileID = created.Obj.ID

		err = repo.Delete(ctx, fileID)
		s.Require().NoError(err)
	})

	s.withRepo(ctx, func(repo repository.DataFileRepository) {
		_, err := repo.GetByID(ctx, fileID)
		s.Require().True(errors.Is(err, repository.ErrNotFound))
	})
}

func (s *DataFileRepositorySuite) TestGetDeletePreviewIsEmpty() {
	ctx := context.Background()
	dsID := s.createDataSource(ctx, "ds-one")
	s.withRepo(ctx, func(repo repository.DataFileRepository) {
		created, err := repo.Create(ctx, dsID, newDataFile("one.txt", []byte("one")))
		s.Require().NoError(err)

		preview, err := repo.GetDeletePreview(ctx, created.Obj.ID)
		s.Require().NoError(err)
		s.Equal(0, preview.PreventingDeletion.Total)
		s.Empty(preview.PreventingDeletion.Entities)
		s.Equal(0, preview.CascadeDeleted.Total)
		s.Empty(preview.CascadeDeleted.Entities)
	})
}

func (s *DataFileRepositorySuite) withRepo(ctx context.Context, fn func(repo repository.DataFileRepository)) {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	fn(uow.DataFileRepo())
}

func (s *DataFileRepositorySuite) createDataSource(ctx context.Context, name string) int64 {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	created, err := uow.DataSourceRepo().Create(ctx, s.teamID, datasource.GenericDataSource{
		Name:       name,
		Type:       datasource.DataSourceTypeLocal,
		TypeValues: map[string]any{},
	})
	s.Require().NoError(err)
	return created.Obj.ID
}

func (s *DataFileRepositorySuite) containsDataFilePaths(
	items []meta.WithMeta[datasource.DataFile],
	paths []string,
) {
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		seen[item.Obj.Path] = struct{}{}
	}
	for _, path := range paths {
		_, ok := seen[path]
		s.Require().True(ok)
	}
}

func (s *DataFileRepositorySuite) assertDistinctPages(
	first []meta.WithMeta[datasource.DataFile],
	second []meta.WithMeta[datasource.DataFile],
) {
	seen := make(map[int64]struct{}, len(first))
	for _, item := range first {
		seen[item.Obj.ID] = struct{}{}
	}
	for _, item := range second {
		_, ok := seen[item.Obj.ID]
		s.Require().False(ok)
	}
}

func (s *DataFileRepositorySuite) createTeam() int64 {
	row := s.Pool.QueryRow(
		s.Ctx,
		"INSERT INTO teams (short_name, full_name) VALUES ($1, $2) RETURNING id",
		"TST", "Test Team",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func newDataFile(path string, data []byte) datasource.DataFile {
	df := datasource.DataFile{
		Path: path,
		Data: data,
	}
	_ = df.CalculateChecksum()
	return df
}

func TestDataFileRepositorySuite(t *testing.T) {
	suite.Run(t, new(DataFileRepositorySuite))
}
