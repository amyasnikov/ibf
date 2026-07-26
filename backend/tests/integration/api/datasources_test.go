//go:build integration

package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	"github.com/amyasnikov/iacinator/internal/entrypoints"
	"github.com/amyasnikov/iacinator/internal/infra/db"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/tests/integration/helpers"
)

type DataSourceAPISuite struct {
	helpers.APISuite
	http   httpHelpers
	teamID int64
}

func (s *DataSourceAPISuite) SetupTest() {
	s.TruncateTables(
		"dynamic_relations",
		"blocks",
		"block_templates",
		"data_files",
		"data_sources",
		"infras",
		"teams",
	)
	s.ensureMockAuthUser()
	s.teamID = s.createTeam()
	s.http = newHTTPHelpers(&s.Suite, s.BaseURL)
}

func (s *DataSourceAPISuite) TestCreateDataSourceValidationFailed() {
	body := dataSourceCreateRequest{
		Name: "ds-one",
		Type: "bad",
	}
	resp := s.http.postJSON(fmt.Sprintf("/api/v1/teams/%d/datasources", s.teamID), body)
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertError(resp, "validation")
}

func (s *DataSourceAPISuite) TestCreateDataSourceDuplicateError() {
	ctx := context.Background()
	_ = s.createDataSourceViaRepo(ctx, "ds-one", datasource.DataSourceTypeLocal)

	body := dataSourceCreateRequest{
		Name: "ds-one",
		Type: "local",
	}
	resp := s.http.postJSON(fmt.Sprintf("/api/v1/teams/%d/datasources", s.teamID), body)
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertError(resp, "validation")
}

func (s *DataSourceAPISuite) TestCreateLocalDataSourceHappyPath() {
	body := dataSourceCreateRequest{
		Name: "ds-one",
		Type: "local",
	}
	resp := s.http.postJSON(fmt.Sprintf("/api/v1/teams/%d/datasources", s.teamID), body)
	defer resp.Body.Close()

	s.Equal(http.StatusCreated, resp.StatusCode)

	var got dataSourceCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	s.NotZero(got.ID)
	s.Equal(s.teamID, got.Team.ID)
	s.Equal("ds-one", got.Name)
}

func (s *DataSourceAPISuite) TestCreateGitDataSourceValidationFailed() {
	body := dataSourceCreateRequest{
		Name: "ds-git",
		Type: "git",
		TypeValues: map[string]any{
			"url": "not-a-url",
		},
	}
	resp := s.http.postJSON(fmt.Sprintf("/api/v1/teams/%d/datasources", s.teamID), body)
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertError(resp, "validation")
}

func (s *DataSourceAPISuite) TestCreateGitDataSourceHappyPath() {
	body := dataSourceCreateRequest{
		Name: "ds-git",
		Type: "git",
		TypeValues: map[string]any{
			"url":    "https://example.com/repo.git",
			"branch": "main",
		},
	}
	resp := s.http.postJSON(fmt.Sprintf("/api/v1/teams/%d/datasources", s.teamID), body)
	defer resp.Body.Close()

	s.Equal(http.StatusCreated, resp.StatusCode)

	var created dataSourceCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
	s.NotZero(created.ID)

	got := s.fetchDataSource(created.ID)
	s.Equal("ds-git", got.Name)
	s.Equal("git", got.Type)
	s.Equal("https://example.com/repo.git", got.TypeValues["url"])
	s.Equal("main", got.TypeValues["branch"])
}

func (s *DataSourceAPISuite) TestSyncDataSourceHappyPath() {
	ctx := context.Background()
	name := "ds-git-sync"
	cancel := s.startWorker()
	defer func() {
		cancel()
		time.Sleep(500 * time.Millisecond)
	}()

	body := dataSourceCreateRequest{
		Name: name,
		Type: "git",
		TypeValues: map[string]any{
			"url":              "https://github.com/octocat/Hello-World",
			"branch":           "master",
			"include_patterns": []string{"README*"},
		},
	}
	resp := s.http.postJSON(fmt.Sprintf("/api/v1/teams/%d/datasources", s.teamID), body)
	defer resp.Body.Close()
	s.Equal(http.StatusCreated, resp.StatusCode)

	var created dataSourceCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
	s.NotZero(created.ID)

	syncResp := s.http.postJSON(fmt.Sprintf("/api/v1/datasources/%d/sync", created.ID), nil)
	defer syncResp.Body.Close()
	s.Equal(http.StatusOK, syncResp.StatusCode)

	s.waitForDataFiles(ctx, created.ID, 40*time.Second)
}

func (s *DataSourceAPISuite) TestUpdateDataSourceValidationFailed() {
	ctx := context.Background()
	dsID := s.createDataSourceViaRepo(ctx, "ds-one", datasource.DataSourceTypeLocal)

	body := dataSourceUpdateRequest{}
	resp := s.http.patchJSON(fmt.Sprintf("/api/v1/datasources/%d", dsID), body)
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertError(resp, "validation")
}

func (s *DataSourceAPISuite) TestUpdateDataSourceDuplicateError() {
	ctx := context.Background()
	firstID := s.createDataSourceViaRepo(ctx, "ds-one", datasource.DataSourceTypeLocal)
	_ = s.createDataSourceViaRepo(ctx, "ds-two", datasource.DataSourceTypeLocal)

	body := dataSourceUpdateRequest{
		Name: ptr("ds-two"),
	}
	resp := s.http.patchJSON(fmt.Sprintf("/api/v1/datasources/%d", firstID), body)
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertError(resp, "validation")
}

func (s *DataSourceAPISuite) TestUpdateDataSourceHappyPath() {
	ctx := context.Background()
	dsID := s.createDataSourceViaRepo(ctx, "ds-one", datasource.DataSourceTypeLocal)

	body := dataSourceUpdateRequest{
		Name: ptr("ds-updated"),
	}
	resp := s.http.patchJSON(fmt.Sprintf("/api/v1/datasources/%d", dsID), body)
	defer resp.Body.Close()

	s.Equal(http.StatusOK, resp.StatusCode)

	got := s.fetchDataSource(dsID)
	s.Equal("ds-updated", got.Name)
}

func (s *DataSourceAPISuite) TestUpdateGitDataSourceMultipleTypeValues() {
	ctx := context.Background()
	dsID := s.createGitDataSourceViaRepo(ctx, "ds-git")

	body := dataSourceUpdateRequest{
		TypeValues: map[string]any{
			"url":    "https://example.com/updated.git",
			"branch": "develop",
		},
	}
	resp := s.http.patchJSON(fmt.Sprintf("/api/v1/datasources/%d", dsID), body)
	defer resp.Body.Close()

	s.Equal(http.StatusOK, resp.StatusCode)

	got := s.fetchDataSource(dsID)
	s.Equal("https://example.com/updated.git", got.TypeValues["url"])
	s.Equal("develop", got.TypeValues["branch"])
}

func (s *DataSourceAPISuite) TestDeleteDataSourceValidationFailed() {
	resp := s.http.delete("/api/v1/datasources/0")
	defer resp.Body.Close()

	s.Equal(http.StatusBadRequest, resp.StatusCode)
	s.assertError(resp, "malformed")
}

func (s *DataSourceAPISuite) TestDeleteDataSourceHappyPath() {
	ctx := context.Background()
	dsID := s.createDataSourceViaRepo(ctx, "ds-one", datasource.DataSourceTypeLocal)

	resp := s.http.delete(fmt.Sprintf("/api/v1/datasources/%d", dsID))
	defer resp.Body.Close()
	s.Equal(http.StatusNoContent, resp.StatusCode)

	check := s.http.get(fmt.Sprintf("/api/v1/datasources/%d", dsID))
	defer check.Body.Close()
	s.Equal(http.StatusNotFound, check.StatusCode)
}

func (s *DataSourceAPISuite) TestDeleteDataSourceDeletionBlockedWhenUsedByBlockTemplate() {
	ctx := context.Background()
	dsID := s.createDataSourceViaRepo(ctx, "modules", datasource.DataSourceTypeLocal)
	infraID := s.createInfraViaSQL(ctx)
	s.createBlockTemplateViaSQL(ctx, infraID, dsID)

	resp := s.http.delete(fmt.Sprintf("/api/v1/datasources/%d", dsID))
	defer resp.Body.Close()
	s.Equal(http.StatusConflict, resp.StatusCode)
	s.assertError(resp, "deletion_blocked")
}

func (s *DataSourceAPISuite) TestListDataSourcesPagination() {
	ctx := context.Background()
	_ = s.createDataSourceViaRepo(ctx, "ds-one", datasource.DataSourceTypeLocal)
	_ = s.createDataSourceViaRepo(ctx, "ds-two", datasource.DataSourceTypeLocal)
	_ = s.createDataSourceViaRepo(ctx, "ds-three", datasource.DataSourceTypeLocal)
	_ = s.createDataSourceViaRepo(ctx, "ds-four", datasource.DataSourceTypeLocal)

	firstPage := s.fetchDataSourcesPage(1, 2)
	secondPage := s.fetchDataSourcesPage(2, 2)

	s.False(firstPage.LastPage)
	s.Equal(4, firstPage.Total)
	s.Len(firstPage.Items, 2)

	s.True(secondPage.LastPage)
	s.Equal(4, secondPage.Total)
	s.Len(secondPage.Items, 2)

	s.assertDistinctDataSourcePages(firstPage.Items, secondPage.Items)
}

func (s *DataSourceAPISuite) TestListDataSourcesFilterByType() {
	ctx := context.Background()
	_ = s.createDataSourceViaRepo(ctx, "ds-local", datasource.DataSourceTypeLocal)
	_ = s.createGitDataSourceViaRepo(ctx, "ds-git")

	got := s.fetchDataSourcesQuery(url.Values{"type": {"local"}, "page": {"1"}, "size": {"10"}})
	s.Equal(1, got.Total)
	s.Require().Len(got.Items, 1)
	s.Equal("local", got.Items[0].Type)
	s.Equal("ds-local", got.Items[0].Name)
}

type dataSourceCreateRequest struct {
	Name       string         `json:"name"`
	Type       string         `json:"type"`
	TypeValues map[string]any `json:"type_values,omitempty"`
}

type dataSourceUpdateRequest struct {
	Name       *string        `json:"name,omitempty"`
	TypeValues map[string]any `json:"type_values,omitempty"`
}

type dataSourceCreateResponse struct {
	ID   int64    `json:"id"`
	Team jsonLink `json:"team"`
	Name string   `json:"name"`
}

type dataSourceResponse struct {
	ID            int64          `json:"id"`
	Team          jsonLink       `json:"team"`
	Name          string         `json:"name"`
	Type          string         `json:"type"`
	TypeValues    map[string]any `json:"type_values"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DataFileCount int            `json:"data_file_count"`
	LastSyncJob   *jsonLink      `json:"last_sync_job"`
}

func (s *DataSourceAPISuite) fetchDataSource(id int64) dataSourceResponse {
	resp := s.http.get(fmt.Sprintf("/api/v1/datasources/%d", id))
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var got dataSourceResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *DataSourceAPISuite) fetchDataSourcesPage(page, size int) listResponse[dataSourceResponse] {
	resp := s.http.get(fmt.Sprintf("/api/v1/teams/%d/datasources?page=%d&size=%d", s.teamID, page, size))
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var got listResponse[dataSourceResponse]
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *DataSourceAPISuite) fetchDataSourcesQuery(q url.Values) listResponse[dataSourceResponse] {
	path := fmt.Sprintf("/api/v1/teams/%d/datasources?%s", s.teamID, q.Encode())
	resp := s.http.get(path)
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var got listResponse[dataSourceResponse]
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *DataSourceAPISuite) assertDistinctDataSourcePages(
	first []dataSourceResponse,
	second []dataSourceResponse,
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

func (s *DataSourceAPISuite) assertError(resp *http.Response, expected string) {
	var errResp errorResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&errResp))
	s.Equal(expected, errResp.Category)
}

func (s *DataSourceAPISuite) createDataSourceViaRepo(
	ctx context.Context,
	name string,
	dsType datasource.DataSourceType,
) int64 {
	ds := datasource.GenericDataSource{
		Name:       name,
		Type:       dsType,
		TypeValues: map[string]any{},
	}
	if dsType == datasource.DataSourceTypeGit {
		ds.TypeValues = map[string]any{
			"url":    "https://example.com/repo.git",
			"branch": "main",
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

func (s *DataSourceAPISuite) createGitDataSourceViaRepo(ctx context.Context, name string) int64 {
	return s.createDataSourceViaRepo(ctx, name, datasource.DataSourceTypeGit)
}

func (s *DataSourceAPISuite) createInfraViaSQL(ctx context.Context) int64 {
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

func (s *DataSourceAPISuite) createBlockTemplateViaSQL(
	ctx context.Context,
	infraID int64,
	dataSourceID int64,
) int64 {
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
		infraID,
		"network",
		"",
		dataSourceID,
		"modules/network",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func (s *DataSourceAPISuite) createTeam() int64 {
	row := s.Pool.QueryRow(
		s.Ctx,
		"INSERT INTO teams (short_name, full_name) VALUES ($1, $2) RETURNING id",
		"TST", "Test Team",
	)
	var id int64
	s.Require().NoError(row.Scan(&id))
	return id
}

func ptr(value string) *string {
	return &value
}

func (s *DataSourceAPISuite) startWorker() context.CancelFunc {
	tmpDir := s.syncTmpDir()
	s.Require().NoError(os.MkdirAll(tmpDir, 0o755))

	ctx, cancel := context.WithCancel(context.Background())

	cfg := entrypoints.WorkerConfig{
		DBString:    s.DBURL,
		MaxParallel: 1,
		SyncConfig: entrypoints.SyncConfig{
			FileBatchSize: 2,
			TmpDir:        tmpDir,
		},
	}
	go func() {
		_ = cfg.Run(ctx)
	}()
	time.Sleep(200 * time.Millisecond)
	return cancel
}

func (s *DataSourceAPISuite) waitForDataFiles(
	ctx context.Context,
	dsID int64,
	timeout time.Duration,
) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		count := s.countDataFiles(ctx, dsID)
		if count > 0 {
			return
		}
		time.Sleep(250 * time.Millisecond)
	}
	s.Require().Fail("data files were not synced in time")
}

func (s *DataSourceAPISuite) countDataFiles(ctx context.Context, dsID int64) int {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()

	uow := db.NewPgUoW(conn)
	count, err := uow.DataFileRepo().Count(ctx, repository.WithDataSourceID(dsID))
	s.Require().NoError(err)
	return count
}

func (s *DataSourceAPISuite) syncTmpDir() string {
	return filepath.Join(os.TempDir(), "iacinator_sync_test")
}

func (s *DataSourceAPISuite) ensureMockAuthUser() {
	_, err := s.Pool.Exec(
		s.Ctx,
		`INSERT INTO users (id, username, email, password_hash, is_superuser)
		 VALUES (1, 'mock', 'mock@example.com', 'hash', true)
		 ON CONFLICT (id) DO NOTHING`,
	)
	s.Require().NoError(err)
}

func TestDataSourceAPISuite(t *testing.T) {
	suite.Run(t, new(DataSourceAPISuite))
}
