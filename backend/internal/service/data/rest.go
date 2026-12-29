package data

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"

	"github.com/itchyny/gojq"

	"github.com/amyasnikov/ibf/internal/domain/datasource"
)

const maxRESTPages = 1000

type restFileFetcher struct {
	fetcher restFetcher
}

func (f restFileFetcher) Fetch(
	ctx context.Context,
	source datasource.GenericDataSource,
) ([]fetchedFile, error) {
	restSource, err := source.AsRESTDataSource()
	if err != nil {
		return nil, err
	}
	files, err := f.fetcher.Fetch(ctx, &restSource)
	if err != nil {
		return nil, err
	}
	fetched := make([]fetchedFile, len(files))
	for i, file := range files {
		fetched[i] = newRESTFetchedFile(file)
	}
	return fetched, nil
}

func newRESTFetchedFile(file datasource.DataFile) fetchedFile {
	return fetchedFile{
		path:     file.Path,
		checksum: file.Checksum,
		load: func(ctx context.Context) (datasource.DataFile, error) {
			if err := ctx.Err(); err != nil {
				return datasource.DataFile{}, err
			}
			return file, nil
		},
	}
}

type HTTPRESTFetcher struct {
	Client *http.Client
}

func (f HTTPRESTFetcher) Fetch(
	ctx context.Context,
	ds *datasource.RESTDataSource,
) ([]datasource.DataFile, error) {
	if len(ds.Endpoints) == 0 {
		return []datasource.DataFile{}, nil
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	files := make([]datasource.DataFile, len(ds.Endpoints))
	jobs := make(chan int)
	var workers sync.WaitGroup
	var firstErr error
	var errOnce sync.Once
	maxParallel := ds.MaxParallel
	if maxParallel == 0 {
		maxParallel = datasource.DefaultRESTMaxParallel
	}
	for range min(max(maxParallel, 1), len(ds.Endpoints)) {
		workers.Go(func() {
			for {
				select {
				case <-ctx.Done():
					return
				case index, ok := <-jobs:
					if !ok {
						return
					}
					file, err := f.fetchEndpoint(ctx, ds, ds.Endpoints[index])
					if err != nil {
						errOnce.Do(func() {
							firstErr = fmt.Errorf("REST endpoint %q: %w", ds.Endpoints[index].Path, err)
							cancel()
						})
						return
					}
					files[index] = file
				}
			}
		})
	}
sendJobs:
	for i := range ds.Endpoints {
		select {
		case jobs <- i:
		case <-ctx.Done():
			break sendJobs
		}
	}
	close(jobs)
	workers.Wait()
	if firstErr != nil {
		return nil, firstErr
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return files, nil
}

func (f HTTPRESTFetcher) fetchEndpoint(
	ctx context.Context,
	ds *datasource.RESTDataSource,
	endpoint datasource.RESTEndpoint,
) (datasource.DataFile, error) {
	var query *gojq.Query
	var err error
	if endpoint.JQ != "" {
		query, err = gojq.Parse(endpoint.JQ)
		if err != nil {
			return datasource.DataFile{}, fmt.Errorf("invalid JQ expression: %w", err)
		}
	}
	var value any
	if endpoint.Pagination == nil {
		value, err = f.fetchValue(ctx, ds, endpoint, query, nil)
	} else {
		value, err = f.fetchPages(ctx, ds, endpoint, query)
	}
	if err != nil {
		return datasource.DataFile{}, err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return datasource.DataFile{}, fmt.Errorf("encode JSON result: %w", err)
	}
	file := datasource.DataFile{Path: endpoint.File, Data: data}
	if err := file.CalculateChecksum(); err != nil {
		return datasource.DataFile{}, err
	}
	return file, nil
}

func (f HTTPRESTFetcher) fetchPages(
	ctx context.Context,
	ds *datasource.RESTDataSource,
	endpoint datasource.RESTEndpoint,
	query *gojq.Query,
) ([]any, error) {
	pagination := endpoint.Pagination
	pageValue := pagination.StartFrom
	combined := []any{}
	for page := 1; page <= maxRESTPages; page++ {
		value, err := f.fetchValue(ctx, ds, endpoint, query, &pageValue)
		if err != nil {
			return nil, fmt.Errorf("page %d: %w", page, err)
		}
		items, ok := value.([]any)
		if !ok {
			return nil, fmt.Errorf("page %d: filtered result must be a JSON array", page)
		}
		if len(items) == 0 {
			return combined, nil
		}
		combined = append(combined, items...)
		if page == maxRESTPages {
			return nil, fmt.Errorf("endpoint exceeded the %d-page limit", maxRESTPages)
		}
		pageValue += pagination.IncrementBy
	}
	return combined, nil
}

func (f HTTPRESTFetcher) fetchValue(
	ctx context.Context,
	ds *datasource.RESTDataSource,
	endpoint datasource.RESTEndpoint,
	query *gojq.Query,
	pageValue *int,
) (any, error) {
	requestURL, err := endpoint.URL(ds.BaseURL, pageValue)
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	for _, header := range ds.Headers {
		request.Header.Set(header.Name, header.Value)
	}
	if _, supplied := request.Header[http.CanonicalHeaderKey("Accept")]; !supplied {
		request.Header.Set("Accept", "application/json")
	}
	client := f.Client
	if client == nil {
		client = http.DefaultClient
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", requestURL, err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("GET %s returned %s", requestURL, response.Status)
	}
	value, err := decodeRESTJSON(response.Body)
	if err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	if query != nil {
		value, err = runRESTJQ(query, value)
		if err != nil {
			return nil, err
		}
	}
	return value, nil
}

func decodeRESTJSON(reader io.Reader) (any, error) {
	decoder := json.NewDecoder(reader)
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return nil, errors.New("response contains multiple JSON values")
		}
		return nil, err
	}
	return value, nil
}

func runRESTJQ(query *gojq.Query, input any) (any, error) {
	iterator := query.Run(input)
	value, ok := iterator.Next()
	if !ok {
		return nil, errors.New("JQ expression produced zero results")
	}
	if err, ok := value.(error); ok {
		return nil, fmt.Errorf("JQ execution failed: %w", err)
	}
	if extra, ok := iterator.Next(); ok {
		if err, isError := extra.(error); isError {
			return nil, fmt.Errorf("JQ execution failed: %w", err)
		}
		return nil, errors.New("JQ expression produced multiple results")
	}
	return value, nil
}
