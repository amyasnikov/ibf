//go:build integration

package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	"github.com/amyasnikov/iacinator/internal/infra/db"
	"github.com/amyasnikov/iacinator/tests/integration/helpers"
)

type DataFileAPISuite struct {
	helpers.APISuite
}

func (s *DataFileAPISuite) SetupTest() {
	s.TruncateTables("data_files", "data_sources")
}

func (s *DataFileAPISuite) TestCreateDataFileValidationFailed() {
	ctx := context.Background()
	dsID := s.createLocalDataSource(ctx, "ds-one")

	body := dataFileCreateRequest{
		Path: "/abs/path.txt", // invalid path
		Data: []byte("data"),
	}
	resp := s.postJSON(fmt.Sprintf("/api/v1/datasources/%d/files", dsID), body)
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
		Data: []byte("data2"),
	}
	resp := s.postJSON(fmt.Sprintf("/api/v1/datasources/%d/files", dsID), body)
	defer resp.Body.Close()

	s.Equal(http.StatusBadRequest, resp.StatusCode)
	s.assertError(resp, "duplicate field")
}

func (s *DataFileAPISuite) TestCreateDataFileHappyPath() {
	ctx := context.Background()
	dsID := s.createLocalDataSource(ctx, "ds-one")
	payload := []byte("data")

	body := dataFileCreateRequest{
		Path: "file.txt",
		Data: payload,
	}
	resp := s.postJSON(fmt.Sprintf("/api/v1/datasources/%d/files", dsID), body)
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
	resp := s.patchJSON(fmt.Sprintf("/api/v1/files/%d", fileID), body)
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
	resp := s.patchJSON(fmt.Sprintf("/api/v1/files/%d", firstID), body)
	defer resp.Body.Close()

	s.Equal(http.StatusBadRequest, resp.StatusCode)
	s.assertError(resp, "duplicate field")
}

func (s *DataFileAPISuite) TestUpdateDataFileHappyPath() {
	ctx := context.Background()
	dsID := s.createLocalDataSource(ctx, "ds-one")
	fileID := s.createDataFileViaRepo(ctx, dsID, "file.txt", []byte("data"))

	body := dataFileUpdateRequest{
		Path: "renamed.txt",
		Data: []byte("updated"),
	}
	resp := s.patchJSON(fmt.Sprintf("/api/v1/files/%d", fileID), body)
	defer resp.Body.Close()

	s.Equal(http.StatusOK, resp.StatusCode)

	got := s.fetchDataFile(fileID)
	s.Equal("renamed.txt", got.Path)
	s.Equal(checksum([]byte("updated")), got.Checksum)
	s.Equal([]byte("updated"), got.Data)
}

func (s *DataFileAPISuite) TestDeleteDataFileValidationFailed() {
	ctx := context.Background()
	dsID := s.createGitDataSource(ctx, "ds-git")
	fileID := s.createDataFileViaRepo(ctx, dsID, "file.txt", []byte("data"))

	resp := s.delete(fmt.Sprintf("/api/v1/files/%d", fileID))
	defer resp.Body.Close()

	s.Equal(http.StatusBadRequest, resp.StatusCode)
	s.assertError(resp, "validation failed")
}

func (s *DataFileAPISuite) TestDeleteDataFileHappyPath() {
	ctx := context.Background()
	dsID := s.createLocalDataSource(ctx, "ds-one")
	fileID := s.createDataFileViaRepo(ctx, dsID, "file.txt", []byte("data"))

	resp := s.delete(fmt.Sprintf("/api/v1/files/%d", fileID))
	defer resp.Body.Close()

	s.Equal(http.StatusNoContent, resp.StatusCode)

	check := s.get(fmt.Sprintf("/api/v1/files/%d", fileID))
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

	s.Equal(1, firstPage.Page)
	s.Equal(2, firstPage.PageSize)
	s.Equal(4, firstPage.Total)
	s.Len(firstPage.Items, 2)

	s.Equal(2, secondPage.Page)
	s.Equal(2, secondPage.PageSize)
	s.Equal(4, secondPage.Total)
	s.Len(secondPage.Items, 2)

	s.assertDistinctDataFilePages(firstPage.Items, secondPage.Items)
}

type dataFileCreateRequest struct {
	Path string `json:"path"`
	Data []byte `json:"data"`
}

type dataFileUpdateRequest struct {
	Path string `json:"path,omitempty"`
	Data []byte `json:"data,omitempty"`
}

type dataFileCreateResponse struct {
	ID       int64  `json:"id"`
	Path     string `json:"path"`
	Checksum string `json:"checksum"`
}

type dataFileBriefResponse struct {
	ID           int64     `json:"id"`
	Path         string    `json:"path"`
	Checksum     string    `json:"checksum"`
	IsUsed       bool      `json:"is_used"`
	DataSourceID int64     `json:"data_source_id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type dataFileFullResponse struct {
	dataFileBriefResponse
	Data []byte `json:"data"`
}

type listResponse[T any] struct {
	Total    int `json:"total"`
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
	Items    []T `json:"items"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func (s *DataFileAPISuite) fetchDataFile(id int64) dataFileFullResponse {
	resp := s.get(fmt.Sprintf("/api/v1/files/%d", id))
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
	resp := s.get(fmt.Sprintf("/api/v1/datasources/%d/files?page=%d&size=%d", dsID, page, size))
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

func (s *DataFileAPISuite) postJSON(path string, body any) *http.Response {
	payload, err := json.Marshal(body)
	s.Require().NoError(err)
	resp, err := http.Post(s.BaseURL+path, "application/json", bytes.NewReader(payload))
	s.Require().NoError(err)
	return resp
}

func (s *DataFileAPISuite) patchJSON(path string, body any) *http.Response {
	payload, err := json.Marshal(body)
	s.Require().NoError(err)
	req, err := http.NewRequest(http.MethodPatch, s.BaseURL+path, bytes.NewReader(payload))
	s.Require().NoError(err)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	s.Require().NoError(err)
	return resp
}

func (s *DataFileAPISuite) delete(path string) *http.Response {
	req, err := http.NewRequest(http.MethodDelete, s.BaseURL+path, nil)
	s.Require().NoError(err)
	resp, err := http.DefaultClient.Do(req)
	s.Require().NoError(err)
	return resp
}

func (s *DataFileAPISuite) get(path string) *http.Response {
	resp, err := http.Get(s.BaseURL + path)
	s.Require().NoError(err)
	return resp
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
	created, err := uow.DataSourceRepo().Create(ctx, ds)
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

func checksum(data []byte) string {
	df := datasource.DataFile{Data: data}
	_ = df.CalculateChecksum()
	return df.Checksum
}

func TestDataFileAPISuite(t *testing.T) {
	suite.Run(t, new(DataFileAPISuite))
}
