package data

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amyasnikov/ibf/internal/domain/datasource"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/ports/repository"
)

func TestHTTPRESTFetcherPagination(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		param      string
		start      int
		increment  int
		pageValues []string
	}{
		{name: "offset", param: "offset", start: 0, increment: 100, pageValues: []string{"0", "100", "200"}},
		{name: "page number", param: "page", start: 1, increment: 1, pageValues: []string{"1", "2", "3"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			var calls atomic.Int64
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodGet, r.Method)
				assert.Equal(t, "/api/items", r.URL.Path)
				assert.Equal(t, "100", r.URL.Query().Get("limit"))
				assert.Equal(t, "Token secret", r.Header.Get("Authorization"))
				assert.Equal(t, "application/json", r.Header.Get("Accept"))
				call := int(calls.Add(1)) - 1
				if !assert.Less(t, call, len(test.pageValues)) {
					return
				}
				assert.Equal(t, test.pageValues[call], r.URL.Query().Get(test.param))
				w.Header().Set("Content-Type", "application/json")
				if call == 2 {
					fmt.Fprint(w, `{"results":[]}`)
					return
				}
				if call == 0 {
					fmt.Fprint(w, `{"results":[{"id":9007199254740993}]}`)
					return
				}
				fmt.Fprint(w, `{"results":[{"id":2}]}`)
			}))
			defer server.Close()

			ds := restFetcherSource(server.URL, datasource.RESTEndpoint{
				Path: "/api/items?limit=100&" + test.param + "=999",
				File: "items.json",
				JQ:   ".results",
				Pagination: &datasource.RESTPagination{
					QueryParam: test.param, StartFrom: test.start, IncrementBy: test.increment,
				},
			})
			ds.Headers = []datasource.RESTHeader{{Name: "Authorization", Value: "Token secret", Secret: true}}
			files, err := (HTTPRESTFetcher{}).Fetch(context.Background(), &ds)
			require.NoError(t, err)
			require.Len(t, files, 1)
			assert.Equal(t, "items.json", files[0].Path)
			assert.JSONEq(t, `[{"id":9007199254740993},{"id":2}]`, string(files[0].Data))
			assert.Contains(t, string(files[0].Data), "9007199254740993")
			assert.Equal(t, int64(3), calls.Load())
			assert.NotEmpty(t, files[0].Checksum)
		})
	}
}

func TestHTTPRESTFetcherNonPaginatedJSONAndCustomAccept(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "application/vnd.example+json", r.Header.Get("Accept"))
		fmt.Fprint(w, " {\n  \"name\": \"site\", \"value\": 12345678901234567890 } ")
	}))
	defer server.Close()
	ds := restFetcherSource(server.URL, datasource.RESTEndpoint{Path: "/api/site", File: "site.json"})
	ds.Headers = []datasource.RESTHeader{{Name: "Accept", Value: "application/vnd.example+json"}}
	files, err := (HTTPRESTFetcher{}).Fetch(context.Background(), &ds)
	require.NoError(t, err)
	require.Len(t, files, 1)
	assert.Equal(t, `{"name":"site","value":12345678901234567890}`, string(files[0].Data))
}

func TestHTTPRESTFetcherMaxParallel(t *testing.T) {
	t.Parallel()
	const (
		maxParallel   = 2
		endpointCount = 6
	)
	var calls atomic.Int64
	started := make(chan string, endpointCount)
	release := make(chan struct{})
	released := false
	defer func() {
		if !released {
			close(release)
		}
	}()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		started <- r.URL.Path
		<-release
		fmt.Fprintf(w, `{"path":%q}`, r.URL.Path)
	}))
	defer server.Close()
	endpoints := make([]datasource.RESTEndpoint, endpointCount)
	for i := range endpoints {
		endpoints[i] = datasource.RESTEndpoint{
			Path: fmt.Sprintf("/items/%d", i),
			File: fmt.Sprintf("items/%d.json", i),
		}
	}
	ds := restFetcherSource(server.URL, endpoints...)
	ds.MaxParallel = maxParallel
	type fetchResult struct {
		files []datasource.DataFile
		err   error
	}
	done := make(chan fetchResult, 1)
	go func() {
		files, err := (HTTPRESTFetcher{}).Fetch(context.Background(), &ds)
		done <- fetchResult{files: files, err: err}
	}()
	for range maxParallel {
		select {
		case <-started:
		case <-time.After(2 * time.Second):
			t.Fatal("endpoints were not fetched in parallel")
		}
	}
	select {
	case path := <-started:
		t.Fatalf("endpoint %s exceeded max_parallel", path)
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	released = true
	var result fetchResult
	select {
	case result = <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("fetch did not finish")
	}
	require.NoError(t, result.err)
	require.Len(t, result.files, endpointCount)
	assert.Equal(t, int64(endpointCount), calls.Load())
	for i, file := range result.files {
		assert.Equal(t, fmt.Sprintf("items/%d.json", i), file.Path)
		assert.JSONEq(t, fmt.Sprintf(`{"path":"/items/%d"}`, i), string(file.Data))
	}
}

func TestHTTPRESTFetcherEmptyFirstPage(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[]`)
	}))
	defer server.Close()
	ds := restFetcherSource(server.URL, datasource.RESTEndpoint{
		Path: "/items", File: "items.json",
		Pagination: &datasource.RESTPagination{QueryParam: "page", StartFrom: 1, IncrementBy: 1},
	})
	files, err := (HTTPRESTFetcher{}).Fetch(context.Background(), &ds)
	require.NoError(t, err)
	require.Len(t, files, 1)
	assert.Equal(t, `[]`, string(files[0].Data))
}

func TestHTTPRESTFetcherFailures(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		response   string
		status     int
		jq         string
		pagination *datasource.RESTPagination
		want       string
	}{
		{name: "HTTP status", response: `failed`, status: http.StatusBadGateway, want: "502 Bad Gateway"},
		{name: "malformed JSON", response: `{"results":`, want: "decode response"},
		{name: "multiple JSON values", response: `{} {}`, want: "multiple JSON values"},
		{name: "zero JQ results", response: `{"results":[]}`, jq: ".results[]", want: "zero results"},
		{name: "multiple JQ results", response: `{"results":[1,2]}`, jq: ".results[]", want: "multiple results"},
		{name: "JQ execution", response: `{"results":[1]}`, jq: ".results[].id", want: "JQ execution failed"},
		{name: "non-array page", response: `{"results":{}}`, jq: ".results", pagination: &datasource.RESTPagination{
			QueryParam: "page", StartFrom: 1, IncrementBy: 1,
		}, want: "must be a JSON array"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if test.status != 0 {
					w.WriteHeader(test.status)
				}
				fmt.Fprint(w, test.response)
			}))
			defer server.Close()
			ds := restFetcherSource(server.URL, datasource.RESTEndpoint{
				Path: "/failing", File: "failure.json", JQ: test.jq, Pagination: test.pagination,
			})
			_, err := (HTTPRESTFetcher{}).Fetch(context.Background(), &ds)
			require.Error(t, err)
			assert.ErrorContains(t, err, `REST endpoint "/failing"`)
			assert.ErrorContains(t, err, test.want)
		})
	}
}

func TestHTTPRESTFetcherRequestError(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	ds := restFetcherSource(server.URL, datasource.RESTEndpoint{Path: "/items", File: "items.json"})
	server.Close()
	_, err := (HTTPRESTFetcher{}).Fetch(context.Background(), &ds)
	require.Error(t, err)
	assert.ErrorContains(t, err, `REST endpoint "/items"`)
	assert.ErrorContains(t, err, "GET")
}

func TestHTTPRESTFetcherPageLimit(t *testing.T) {
	t.Parallel()
	var calls atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		fmt.Fprint(w, `[1]`)
	}))
	defer server.Close()
	ds := restFetcherSource(server.URL, datasource.RESTEndpoint{
		Path: "/endless", File: "endless.json",
		Pagination: &datasource.RESTPagination{QueryParam: "page", StartFrom: 1, IncrementBy: 1},
	})
	_, err := (HTTPRESTFetcher{}).Fetch(context.Background(), &ds)
	require.Error(t, err)
	assert.ErrorContains(t, err, `REST endpoint "/endless"`)
	assert.ErrorContains(t, err, "1000-page limit")
	assert.Equal(t, int64(1000), calls.Load())
}

func TestRESTSyncReconcilesFiles(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/same":
			fmt.Fprint(w, `{"same":1}`)
		case "/change":
			fmt.Fprint(w, `[2]`)
		case "/new":
			fmt.Fprint(w, `[3]`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	existing := []datasource.DataFile{
		dataFileWithChecksum(1, "same.json", []byte(`{"same":1}`)),
		dataFileWithChecksum(2, "change.json", []byte(`[1]`)),
		dataFileWithChecksum(3, "old.json", []byte(`old`)),
	}
	var created, updated []datasource.DataFile
	var deleted []int64
	var createBatches, updateBatches []int
	repo := fakeDataFileRepo{
		getListFunc: restExistingFiles(existing),
		bulkCreateFunc: func(_ context.Context, id int64, files []datasource.DataFile) error {
			assert.Equal(t, int64(1), id)
			createBatches = append(createBatches, len(files))
			created = append(created, files...)
			return nil
		},
		bulkUpdateFunc: func(_ context.Context, files []datasource.DataFile) error {
			updateBatches = append(updateBatches, len(files))
			updated = append(updated, files...)
			return nil
		},
		bulkDeleteFunc: func(_ context.Context, ids []int64) error {
			deleted = append(deleted, ids...)
			return nil
		},
	}
	source := genericRESTSource(t, server.URL, []any{
		map[string]any{"path": "/same", "file": "same.json"},
		map[string]any{"path": "/change", "file": "change.json"},
		map[string]any{"path": "/new", "file": "new.json"},
	})
	service := newRESTSyncTestService(repo, fakeDataSourceRepo{getByIDFunc: restSourceByID(source)}, 2)
	logger := &fakeLogger{}
	require.NoError(t, service.Sync(syncTestContext(), logger, 1))
	require.Len(t, created, 1)
	assert.Equal(t, "new.json", created[0].Path)
	assert.Equal(t, `[3]`, string(created[0].Data))
	require.Len(t, updated, 1)
	assert.Equal(t, int64(2), updated[0].ID)
	assert.Equal(t, `[2]`, string(updated[0].Data))
	assert.Equal(t, []int64{3}, deleted)
	assert.Equal(t, []int{1}, createBatches)
	assert.Equal(t, []int{1}, updateBatches)
	assert.Equal(t, 1, logger.infoCalls)
}

func TestRESTSyncEmptyEndpointsDeletesFiles(t *testing.T) {
	t.Parallel()
	existing := []datasource.DataFile{dataFileWithChecksum(8, "old.json", []byte(`old`))}
	var deleted []int64
	repo := fakeDataFileRepo{
		getListFunc: restExistingFiles(existing),
		bulkDeleteFunc: func(_ context.Context, ids []int64) error {
			deleted = ids
			return nil
		},
	}
	source := genericRESTSource(t, "https://unused.invalid", []any{})
	service := newRESTSyncTestService(repo, fakeDataSourceRepo{getByIDFunc: restSourceByID(source)}, 1)
	require.NoError(t, service.Sync(syncTestContext(), &fakeLogger{}, 1))
	assert.Equal(t, []int64{8}, deleted)
}

func TestRESTSyncFailureDoesNotModifyFiles(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		bad  func(http.ResponseWriter, *http.Request)
	}{
		{
			name: "fetch",
			bad:  func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusInternalServerError) },
		},
		{name: "transform", bad: func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, `{"results":[1,2]}`) }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/bad" {
					test.bad(w, r)
					return
				}
				fmt.Fprint(w, `{"ok":true}`)
			}))
			defer server.Close()
			var readFiles bool
			repo := fakeDataFileRepo{
				getListFunc: func(context.Context, ...repository.QueryOption) ([]meta.WithMeta[datasource.DataFile], error) {
					readFiles = true
					return nil, nil
				},
				bulkCreateFunc: func(context.Context, int64, []datasource.DataFile) error {
					t.Fatal("files must not be created after a fetch failure")
					return nil
				},
				bulkUpdateFunc: func(context.Context, []datasource.DataFile) error {
					t.Fatal("files must not be updated after a fetch failure")
					return nil
				},
				bulkDeleteFunc: func(context.Context, []int64) error {
					t.Fatal("files must not be deleted after a fetch failure")
					return nil
				},
			}
			badEndpoint := map[string]any{"path": "/bad", "file": "bad.json"}
			if test.name == "transform" {
				badEndpoint["jq"] = ".results[]"
			}
			source := genericRESTSource(t, server.URL, []any{
				map[string]any{"path": "/ok", "file": "ok.json"}, badEndpoint,
			})
			service := newRESTSyncTestService(repo, fakeDataSourceRepo{getByIDFunc: restSourceByID(source)}, 1)
			err := service.Sync(syncTestContext(), &fakeLogger{}, 1)
			require.Error(t, err)
			assert.ErrorContains(t, err, `REST endpoint "/bad"`)
			assert.False(t, readFiles)
		})
	}
}

func restFetcherSource(baseURL string, endpoints ...datasource.RESTEndpoint) datasource.RESTDataSource {
	return datasource.RESTDataSource{
		LocalDataSource: datasource.LocalDataSource{ID: 1, Name: "rest"},
		BaseURL:         baseURL,
		MaxParallel:     datasource.DefaultRESTMaxParallel,
		Headers:         []datasource.RESTHeader{},
		Endpoints:       endpoints,
	}
}

func genericRESTSource(t *testing.T, baseURL string, endpoints []any) datasource.GenericDataSource {
	t.Helper()
	source := datasource.GenericDataSource{
		ID: 1, Name: "rest", Type: datasource.DataSourceTypeREST,
		TypeValues: map[string]any{"base_url": baseURL, "headers": []any{}, "endpoints": endpoints},
	}
	require.NoError(t, source.Validate())
	source.LockedByJob = meta.Link{ID: syncTestJobID}
	return source
}

func restSourceByID(
	source datasource.GenericDataSource,
) func(context.Context, int64) (meta.WithMeta[datasource.GenericDataSource], error) {
	return func(context.Context, int64) (meta.WithMeta[datasource.GenericDataSource], error) {
		return meta.NewMeta(source, time.Time{}, time.Time{}), nil
	}
}

func restExistingFiles(
	files []datasource.DataFile,
) func(context.Context, ...repository.QueryOption) ([]meta.WithMeta[datasource.DataFile], error) {
	return func(context.Context, ...repository.QueryOption) ([]meta.WithMeta[datasource.DataFile], error) {
		items := make([]meta.WithMeta[datasource.DataFile], len(files))
		for i, file := range files {
			items[i] = meta.NewMeta(file, time.Time{}, time.Time{})
		}
		return items, nil
	}
}

func newRESTSyncTestService(
	files repository.DataFileRepository,
	sources repository.DataSourceRepository,
	batchSize int,
) *DataSourceSyncService {
	uow := fakeDataFileUoW{dataFileRepo: files, dataSourceRepo: sources}
	return &DataSourceSyncService{
		withUoWTX: fakeWithDataFileUoW(uow, nil),
		fetchers: map[datasource.DataSourceType]fileFetcher{
			datasource.DataSourceTypeREST: restFileFetcher{fetcher: HTTPRESTFetcher{}},
		},
		batchSize: batchSize,
	}
}
