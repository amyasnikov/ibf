//go:build integration

package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	"github.com/amyasnikov/iacinator/internal/infra/db"
	"github.com/amyasnikov/iacinator/tests/integration/helpers"
)

type DataFileAPISuite struct {
	helpers.APISuite
	http   httpHelpers
	teamID int64
}

func (s *DataFileAPISuite) SetupTest() {
	s.TruncateTables("data_files", "data_sources", "teams")
	s.teamID = s.createTeam()
	s.http = newHTTPHelpers(&s.Suite, s.BaseURL)
}

func (s *DataFileAPISuite) TestCreateDataFileValidationFailed() {
	ctx := context.Background()
	dsID := s.createLocalDataSource(ctx, "ds-one")

	body := dataFileCreateRequest{
		Path: "/abs/path.txt", // invalid path
		Data: "data",
	}
	resp := s.http.postJSON(fmt.Sprintf("/api/v1/datasources/%d/files", dsID), body)
	defer resp.Body.Close()

	s.Equal(http.StatusBadRequest, resp.StatusCode)
	s.assertError(resp, "validation failed")
}

func (s *DataFileAPISuite) TestCreateDataFileDuplicateError() {
	ctx := context.Background()
	dsID := s.createLocalDataSource(ctx, "ds-one")
	s.createDataFileViaRepo(ctx, dsID, "file.txt", []byte("data"))

	body := dataFileCreateRequest{
		Path: "file.txt",
		Data: "data2",
	}
	resp := s.http.postJSON(fmt.Sprintf("/api/v1/datasources/%d/files", dsID), body)
	defer resp.Body.Close()

	s.Equal(http.StatusBadRequest, resp.StatusCode)
	s.assertError(resp, "validation failed")
}

func (s *DataFileAPISuite) TestCreateDataFileHappyPath() {
	ctx := context.Background()
	dsID := s.createLocalDataSource(ctx, "ds-one")
	payload := []byte("data")

	body := dataFileCreateRequest{
		Path: "file.txt",
		Data: string(payload),
	}
	resp := s.http.postJSON(fmt.Sprintf("/api/v1/datasources/%d/files", dsID), body)
	defer resp.Body.Close()

	s.Equal(http.StatusCreated, resp.StatusCode)
	var got dataFileCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	s.NotZero(got.ID)
	s.Equal("file.txt", got.Path)
	s.Equal(checksum(payload), got.Checksum)
}

func (s *DataFileAPISuite) TestUpdateDataFileValidationFailed() {
	ctx := context.Background()
	dsID := s.createLocalDataSource(ctx, "ds-one")
	fileID := s.createDataFileViaRepo(ctx, dsID, "file.txt", []byte("data"))

	body := dataFileUpdateRequest{
		Path: "/abs/path.txt",
	}
	resp := s.http.patchJSON(fmt.Sprintf("/api/v1/files/%d", fileID), body)
	defer resp.Body.Close()

	s.Equal(http.StatusBadRequest, resp.StatusCode)
	s.assertError(resp, "validation failed")
}

func (s *DataFileAPISuite) TestUpdateDataFileDuplicateError() {
	ctx := context.Background()
	dsID := s.createLocalDataSource(ctx, "ds-one")
	firstID := s.createDataFileViaRepo(ctx, dsID, "file-one.txt", []byte("one"))
	_ = s.createDataFileViaRepo(ctx, dsID, "file-two.txt", []byte("two"))

	body := dataFileUpdateRequest{
		Path: "file-two.txt",
	}
	resp := s.http.patchJSON(fmt.Sprintf("/api/v1/files/%d", firstID), body)
	defer resp.Body.Close()

	s.Equal(http.StatusBadRequest, resp.StatusCode)
	s.assertError(resp, "validation failed")
}

func (s *DataFileAPISuite) TestUpdateDataFileHappyPath() {
	ctx := context.Background()
	dsID := s.createLocalDataSource(ctx, "ds-one")
	fileID := s.createDataFileViaRepo(ctx, dsID, "file.txt", []byte("data"))

	body := dataFileUpdateRequest{
		Path: "renamed.txt",
		Data: "updated",
	}
	resp := s.http.patchJSON(fmt.Sprintf("/api/v1/files/%d", fileID), body)
	defer resp.Body.Close()

	s.Equal(http.StatusOK, resp.StatusCode)

	got := s.fetchDataFile(fileID)
	s.Equal("renamed.txt", got.Path)
	s.Equal(checksum([]byte("updated")), got.Checksum)
	s.Equal("updated", got.Data)
}

func (s *DataFileAPISuite) TestDeleteDataFileValidationFailed() {
	ctx := context.Background()
	dsID := s.createGitDataSource(ctx, "ds-git")
	fileID := s.createDataFileViaRepo(ctx, dsID, "file.txt", []byte("data"))

	resp := s.http.delete(fmt.Sprintf("/api/v1/files/%d", fileID))
	defer resp.Body.Close()

	s.Equal(http.StatusBadRequest, resp.StatusCode)
	s.assertError(resp, "validation failed")
}

func (s *DataFileAPISuite) TestDeleteDataFileHappyPath() {
	ctx := context.Background()
	dsID := s.createLocalDataSource(ctx, "ds-one")
	fileID := s.createDataFileViaRepo(ctx, dsID, "file.txt", []byte("data"))

	resp := s.http.delete(fmt.Sprintf("/api/v1/files/%d", fileID))
	defer resp.Body.Close()

	s.Equal(http.StatusNoContent, resp.StatusCode)

	check := s.http.get(fmt.Sprintf("/api/v1/files/%d", fileID))
	defer check.Body.Close()
	s.Equal(http.StatusNotFound, check.StatusCode)
}

func (s *DataFileAPISuite) TestListDataFilesPagination() {
	ctx := context.Background()
	dsID := s.createLocalDataSource(ctx, "ds-one")
	s.createDataFileViaRepo(ctx, dsID, "one.txt", []byte("one"))
	s.createDataFileViaRepo(ctx, dsID, "two.txt", []byte("two"))
	s.createDataFileViaRepo(ctx, dsID, "three.txt", []byte("three"))
	s.createDataFileViaRepo(ctx, dsID, "four.txt", []byte("four"))

	firstPage := s.fetchDataFilesPage(dsID, 1, 2)
	secondPage := s.fetchDataFilesPage(dsID, 2, 2)

	s.False(firstPage.LastPage)
	s.Equal(4, firstPage.Total)
	s.Len(firstPage.Items, 2)

	s.True(secondPage.LastPage)
	s.Equal(4, secondPage.Total)
	s.Len(secondPage.Items, 2)

	s.assertDistinctDataFilePages(firstPage.Items, secondPage.Items)
}

func (s *DataFileAPISuite) TestListDataFilesFilterByPath() {
	ctx := context.Background()
	dsID := s.createLocalDataSource(ctx, "ds-one")
	s.createDataFileViaRepo(ctx, dsID, "one.txt", []byte("one"))
	s.createDataFileViaRepo(ctx, dsID, "two.txt", []byte("two"))

	got := s.fetchDataFilesQuery(dsID, url.Values{"path": {"%two%"}, "page": {"1"}, "size": {"10"}})
	s.Equal(1, got.Total)
	s.Require().Len(got.Items, 1)
	s.Equal("two.txt", got.Items[0].Path)
}

type dataFileCreateRequest struct {
	Path string `json:"path"`
	Data string `json:"data"`
}

type dataFileUpdateRequest struct {
	Path string `json:"path,omitempty"`
	Data string `json:"data,omitempty"`
}

type dataFileCreateResponse struct {
	ID       int64  `json:"id"`
	Path     string `json:"path"`
	Checksum string `json:"checksum"`
}

type dataFileBriefResponse struct {
	ID         int64     `json:"id"`
	Path       string    `json:"path"`
	Checksum   string    `json:"checksum"`
	IsUsed     bool      `json:"is_used"`
	DataSource jsonLink  `json:"data_source"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type dataFileFullResponse struct {
	dataFileBriefResponse
	Data string `json:"data"`
}

func (s *DataFileAPISuite) fetchDataFile(id int64) dataFileFullResponse {
	resp := s.http.get(fmt.Sprintf("/api/v1/files/%d", id))
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var got dataFileFullResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *DataFileAPISuite) fetchDataFilesPage(
	dsID int64,
	page int,
	size int,
) listResponse[dataFileBriefResponse] {
	resp := s.http.get(fmt.Sprintf("/api/v1/datasources/%d/files?page=%d&size=%d", dsID, page, size))
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var got listResponse[dataFileBriefResponse]
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *DataFileAPISuite) fetchDataFilesQuery(dsID int64, q url.Values) listResponse[dataFileBriefResponse] {
	path := fmt.Sprintf("/api/v1/datasources/%d/files?%s", dsID, q.Encode())
	resp := s.http.get(path)
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var got listResponse[dataFileBriefResponse]
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *DataFileAPISuite) assertDistinctDataFilePages(
	first []dataFileBriefResponse,
	second []dataFileBriefResponse,
) {
	seen := make(map[int64]struct{}, len(first))
	for _, item := range first {
		seen[item.ID] = struct{}{}
	}
	for _, item := range second {
		_, ok := seen[item.ID]
		s.Require().False(ok)
	}
}

func (s *DataFileAPISuite) assertError(resp *http.Response, expected string) {
	var errResp errorResponse
	body, _ := io.ReadAll(resp.Body)
	isErr := s.Assert().NoError(json.Unmarshal(body, &errResp))
	if isErr {
		s.T().Log(string(body))
	}
	s.Equal(expected, errResp.Error)
}

func (s *DataFileAPISuite) createLocalDataSource(ctx context.Context, name string) int64 {
	return s.createDataSource(ctx, name, datasource.DataSourceTypeLocal)
}

func (s *DataFileAPISuite) createGitDataSource(ctx context.Context, name string) int64 {
	return s.createDataSource(ctx, name, datasource.DataSourceTypeGit)
}

func (s *DataFileAPISuite) createDataSource(
	ctx context.Context,
	name string,
	dsType datasource.DataSourceType,
) int64 {
	var ds datasource.GenericDataSource
	if dsType == datasource.DataSourceTypeGit {
		ds = datasource.GenericDataSource{
			Name: name,
			Type: dsType,
			TypeValues: map[string]any{
				"url":    "https://example.com/repo.git",
				"branch": "main",
			},
		}
	} else {
		ds = datasource.GenericDataSource{
			Name:       name,
			Type:       dsType,
			TypeValues: map[string]any{},
		}
	}
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	created, err := uow.DataSourceRepo().Create(ctx, s.teamID, ds)
	s.Require().NoError(err)
	return created.Obj.ID
}

func (s *DataFileAPISuite) createDataFileViaRepo(
	ctx context.Context,
	dsID int64,
	path string,
	data []byte,
) int64 {
	df := datasource.DataFile{
		Path: path,
		Data: data,
	}
	s.Require().NoError(df.CalculateChecksum())

	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	created, err := uow.DataFileRepo().Create(ctx, dsID, df)
	s.Require().NoError(err)
	return created.Obj.ID
}

func (s *DataFileAPISuite) createTeam() int64 {
	row := s.Pool.QueryRow(
		s.Ctx,
		"INSERT INTO teams (short_name, full_name) VALUES ($1, $2) RETURNING id",
		"TST", "Test Team",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func checksum(data []byte) string {
	df := datasource.DataFile{Data: data}
	_ = df.CalculateChecksum()
	return df.Checksum
}

func TestDataFileAPISuite(t *testing.T) {
	suite.Run(t, new(DataFileAPISuite))
}
