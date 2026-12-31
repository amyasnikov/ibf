//go:build integration

package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/ibf/internal/domain/datasource"
	"github.com/amyasnikov/ibf/internal/entrypoints"
	"github.com/amyasnikov/ibf/internal/infra/db"
	"github.com/amyasnikov/ibf/internal/ports/repository"
	"github.com/amyasnikov/ibf/tests/integration/helpers"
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
	s.teamID = s.createTeam()
	s.http = newHTTPHelpers(&s.Suite, s.BaseURL)
}

func (s *DataSourceAPISuite) TestCreateDataSourceValidationFailed() {
	body := dataSourceCreateRequest{
		Team: s.teamID,
		Name: "ds-one",
		Type: "bad",
	}
	resp := s.http.postJSON("/api/datasources", body)
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertError(resp, "validation")
}

func (s *DataSourceAPISuite) TestCreateDataSourceDuplicateError() {
	ctx := context.Background()
	_ = s.createDataSourceViaRepo(ctx, "ds-one", datasource.DataSourceTypeLocal)

	body := dataSourceCreateRequest{
		Team: s.teamID,
		Name: "ds-one",
		Type: "local",
	}
	resp := s.http.postJSON("/api/datasources", body)
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertError(resp, "validation")
}

func (s *DataSourceAPISuite) TestCreateLocalDataSourceHappyPath() {
	body := dataSourceCreateRequest{
		Team: s.teamID,
		Name: "ds-one",
		Type: "local",
	}
	resp := s.http.postJSON("/api/datasources", body)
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
		Team: s.teamID,
		Name: "ds-git",
		Type: "git",
		TypeValues: map[string]any{
			"url": "not-a-url",
		},
	}
	resp := s.http.postJSON("/api/datasources", body)
	defer resp.Body.Close()

	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertError(resp, "validation")
}

func (s *DataSourceAPISuite) TestCreateGitDataSourceHappyPath() {
	body := dataSourceCreateRequest{
		Team: s.teamID,
		Name: "ds-git",
		Type: "git",
		TypeValues: map[string]any{
			"url":      "https://example.com/repo.git",
			"branch":   "main",
			"username": "alice",
			"password": "secret",
		},
	}
	resp := s.http.postJSON("/api/datasources", body)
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
	s.Equal("alice", got.TypeValues["username"])
	s.NotContains(got.TypeValues, "password")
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
		Team: s.teamID,
		Name: name,
		Type: "git",
		TypeValues: map[string]any{
			"url":              "https://github.com/octocat/Hello-World",
			"branch":           "master",
			"include_patterns": []string{"README*"},
		},
	}
	resp := s.http.postJSON("/api/datasources", body)
	defer resp.Body.Close()
	s.Equal(http.StatusCreated, resp.StatusCode)

	var created dataSourceCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
	s.NotZero(created.ID)

	syncResp := s.http.postJSON(fmt.Sprintf("/api/datasources/%d/sync", created.ID), nil)
	defer syncResp.Body.Close()
	s.Equal(http.StatusOK, syncResp.StatusCode)

	s.waitForDataFiles(ctx, created.ID, 40*time.Second)
}

func (s *DataSourceAPISuite) TestRESTDataSourceSyncAndEndpointDeletion() {
	ctx := context.Background()
	var deviceRequests atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.Equal("Token integration-secret", r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/devices":
			deviceRequests.Add(1)
			s.Equal("100", r.URL.Query().Get("limit"))
			if r.URL.Query().Get("page") == "1" {
				_, _ = fmt.Fprint(w, `{"results":[{"id":1},{"id":2}]}`)
				return
			}
			s.Equal("2", r.URL.Query().Get("page"))
			_, _ = fmt.Fprint(w, `{"results":[]}`)
		case "/api/sites":
			_, _ = fmt.Fprint(w, `{"results":[{"name":"site-a"}]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	cancel := s.startWorker()
	defer func() {
		cancel()
		time.Sleep(500 * time.Millisecond)
	}()

	devicesEndpoint := map[string]any{
		"path": "/api/devices?limit=100",
		"file": "netbox/devices.json",
		"jq":   ".results",
		"pagination": map[string]any{
			"query_param": "page", "start_from": 1, "increment_by": 1, "unknown": "drop",
		},
		"unknown": "drop",
	}
	body := dataSourceCreateRequest{
		Team: s.teamID,
		Name: "netbox-rest",
		Type: "rest",
		TypeValues: map[string]any{
			"base_url": server.URL,
			"unknown":  "drop",
			"headers": []any{map[string]any{
				"name": "Authorization", "value": "Token integration-secret", "secret": true, "unknown": "drop",
			}},
			"endpoints": []any{
				devicesEndpoint,
				map[string]any{"path": "/api/sites", "file": "netbox/sites.json", "jq": ".results"},
			},
		},
	}
	resp := s.http.postJSON("/api/datasources", body)
	defer resp.Body.Close()
	s.Require().Equal(http.StatusCreated, resp.StatusCode)
	var created dataSourceCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))

	syncResp := s.http.postJSON(fmt.Sprintf("/api/datasources/%d/sync", created.ID), nil)
	defer syncResp.Body.Close()
	s.Require().Equal(http.StatusOK, syncResp.StatusCode)
	s.waitForDataFileCount(ctx, created.ID, 2, 40*time.Second)
	s.waitForDataSourceUnlock(ctx, created.ID, 10*time.Second)
	files := s.dataFileContents(ctx, created.ID)
	s.JSONEq(`[{"id":1},{"id":2}]`, files["netbox/devices.json"])
	s.JSONEq(`[{"name":"site-a"}]`, files["netbox/sites.json"])
	s.Equal(int64(2), deviceRequests.Load())

	patchResp := s.http.patchJSON(fmt.Sprintf("/api/datasources/%d", created.ID), dataSourceUpdateRequest{
		TypeValues: map[string]any{"endpoints": []any{devicesEndpoint}},
	})
	defer patchResp.Body.Close()
	s.Require().Equal(http.StatusOK, patchResp.StatusCode)
	secondSyncResp := s.http.postJSON(fmt.Sprintf("/api/datasources/%d/sync", created.ID), nil)
	defer secondSyncResp.Body.Close()
	s.Require().Equal(http.StatusOK, secondSyncResp.StatusCode)
	s.waitForDataFileCount(ctx, created.ID, 1, 40*time.Second)
	files = s.dataFileContents(ctx, created.ID)
	s.JSONEq(`[{"id":1},{"id":2}]`, files["netbox/devices.json"])
	s.NotContains(files, "netbox/sites.json")
}

func (s *DataSourceAPISuite) TestRESTDataSourceMaxParallelValidationAndDefault() {
	invalidCreate := dataSourceCreateRequest{
		Team: s.teamID,
		Name: "invalid-rest",
		Type: "rest",
		TypeValues: map[string]any{
			"base_url":     "https://api.example.com",
			"max_parallel": 0,
			"endpoints":    []any{},
		},
	}
	resp := s.http.postJSON("/api/datasources", invalidCreate)
	defer resp.Body.Close()
	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.assertError(resp, "validation")

	validCreate := invalidCreate
	validCreate.Name = "valid-rest"
	validCreate.TypeValues = map[string]any{
		"base_url":  "https://api.example.com",
		"endpoints": []any{},
	}
	resp = s.http.postJSON("/api/datasources", validCreate)
	defer resp.Body.Close()
	s.Require().Equal(http.StatusCreated, resp.StatusCode)
	var created dataSourceCreateResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
	got := s.fetchDataSource(created.ID)
	s.Equal(float64(datasource.DefaultRESTMaxParallel), got.TypeValues["max_parallel"])

	invalidUpdate := s.http.patchJSON(fmt.Sprintf("/api/datasources/%d", created.ID), dataSourceUpdateRequest{
		TypeValues: map[string]any{"max_parallel": 0},
	})
	defer invalidUpdate.Body.Close()
	s.Equal(http.StatusUnprocessableEntity, invalidUpdate.StatusCode)
	s.assertError(invalidUpdate, "validation")

	validUpdate := s.http.patchJSON(fmt.Sprintf("/api/datasources/%d", created.ID), dataSourceUpdateRequest{
		TypeValues: map[string]any{"max_parallel": 2},
	})
	defer validUpdate.Body.Close()
	s.Require().Equal(http.StatusOK, validUpdate.StatusCode)
	got = s.fetchDataSource(created.ID)
	s.Equal(float64(2), got.TypeValues["max_parallel"])
}

func (s *DataSourceAPISuite) TestUpdateDataSourceValidationFailed() {
	ctx := context.Background()
	dsID := s.createDataSourceViaRepo(ctx, "ds-one", datasource.DataSourceTypeLocal)

	body := dataSourceUpdateRequest{}
	resp := s.http.patchJSON(fmt.Sprintf("/api/datasources/%d", dsID), body)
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
	resp := s.http.patchJSON(fmt.Sprintf("/api/datasources/%d", firstID), body)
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
	resp := s.http.patchJSON(fmt.Sprintf("/api/datasources/%d", dsID), body)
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
	resp := s.http.patchJSON(fmt.Sprintf("/api/datasources/%d", dsID), body)
	defer resp.Body.Close()

	s.Equal(http.StatusOK, resp.StatusCode)

	got := s.fetchDataSource(dsID)
	s.Equal("https://example.com/updated.git", got.TypeValues["url"])
	s.Equal("develop", got.TypeValues["branch"])
}

func (s *DataSourceAPISuite) TestDeleteDataSourceValidationFailed() {
	resp := s.http.delete("/api/datasources/0")
	defer resp.Body.Close()

	s.Equal(http.StatusBadRequest, resp.StatusCode)
	s.assertError(resp, "malformed")
}

func (s *DataSourceAPISuite) TestDeleteDataSourceHappyPath() {
	ctx := context.Background()
	dsID := s.createDataSourceViaRepo(ctx, "ds-one", datasource.DataSourceTypeLocal)

	resp := s.http.delete(fmt.Sprintf("/api/datasources/%d", dsID))
	defer resp.Body.Close()
	s.Equal(http.StatusNoContent, resp.StatusCode)

	check := s.http.get(fmt.Sprintf("/api/datasources/%d", dsID))
	defer check.Body.Close()
	s.Equal(http.StatusNotFound, check.StatusCode)
}

func (s *DataSourceAPISuite) TestDeleteDataSourceDeletionBlockedWhenUsedByBlockTemplate() {
	ctx := context.Background()
	dsID := s.createDataSourceViaRepo(ctx, "modules", datasource.DataSourceTypeLocal)
	infraID := s.createInfraViaSQL(ctx)
	s.createBlockTemplateViaSQL(ctx, infraID, dsID)

	resp := s.http.delete(fmt.Sprintf("/api/datasources/%d", dsID))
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

func (s *DataSourceAPISuite) TestCreateDataSourceTeamBodyValidationAndOldRouteRemoved() {
	missingTeam := s.http.postJSON("/api/datasources", map[string]any{"name": "no-team", "type": "local"})
	defer missingTeam.Body.Close()
	s.Equal(http.StatusUnprocessableEntity, missingTeam.StatusCode)
	s.assertError(missingTeam, "validation")

	zeroTeam := s.http.postJSON("/api/datasources", map[string]any{"name": "no-team", "type": "local", "team": 0})
	defer zeroTeam.Body.Close()
	s.Equal(http.StatusUnprocessableEntity, zeroTeam.StatusCode)
	s.assertError(zeroTeam, "validation")

	oldRoute := s.http.postJSON(
		fmt.Sprintf("/api/teams/%d/datasources", s.teamID),
		dataSourceCreateRequest{Team: s.teamID, Name: "old-route", Type: "local"},
	)
	defer oldRoute.Body.Close()
	s.Equal(http.StatusNotFound, oldRoute.StatusCode)
}

type dataSourceCreateRequest struct {
	Team       int64          `json:"team"`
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
	resp := s.http.get(fmt.Sprintf("/api/datasources/%d", id))
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var got dataSourceResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&got))
	return got
}

func (s *DataSourceAPISuite) fetchDataSourcesPage(page, size int) listResponse[dataSourceResponse] {
	return s.fetchDataSourcesQuery(url.Values{
		"page": {fmt.Sprint(page)},
		"size": {fmt.Sprint(size)},
	})
}

func (s *DataSourceAPISuite) fetchDataSourcesQuery(q url.Values) listResponse[dataSourceResponse] {
	q.Set("team", fmt.Sprint(s.teamID))
	path := fmt.Sprintf("/api/datasources?%s", q.Encode())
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

func (s *DataSourceAPISuite) waitForDataFileCount(
	ctx context.Context,
	dsID int64,
	expected int,
	timeout time.Duration,
) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if s.countDataFiles(ctx, dsID) == expected {
			return
		}
		time.Sleep(250 * time.Millisecond)
	}
	s.Require().Fail("data files did not reach the expected count in time")
}

func (s *DataSourceAPISuite) waitForDataSourceUnlock(ctx context.Context, dsID int64, timeout time.Duration) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		conn, err := s.Pool.Acquire(ctx)
		s.Require().NoError(err)
		uow := db.NewPgUoW(conn)
		source, err := uow.DataSourceRepo().GetByID(ctx, dsID)
		conn.Release()
		s.Require().NoError(err)
		if source.Obj.LockedByJob.IsEmpty() {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	s.Require().Fail("data source remained locked")
}

func (s *DataSourceAPISuite) dataFileContents(ctx context.Context, dsID int64) map[string]string {
	conn, err := s.Pool.Acquire(ctx)
	s.Require().NoError(err)
	defer conn.Release()
	uow := db.NewPgUoW(conn)
	list, err := uow.DataFileRepo().GetList(ctx, repository.WithDataSourceID(dsID))
	s.Require().NoError(err)
	files := map[string]string{}
	for _, item := range list.Items {
		file := item.Obj
		s.Require().NoError(uow.DataFileRepo().FillContents(ctx, &file))
		files[file.Path] = string(file.Data)
	}
	return files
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
	return filepath.Join(os.TempDir(), "ibf_sync_test")
}

func TestDataSourceAPISuite(t *testing.T) {
	suite.Run(t, new(DataSourceAPISuite))
}
