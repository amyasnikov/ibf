package data

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainaudit "github.com/amyasnikov/ibf/internal/domain/audit"
	"github.com/amyasnikov/ibf/internal/domain/datasource"
	"github.com/amyasnikov/ibf/internal/domain/job"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	portsjobrunner "github.com/amyasnikov/ibf/internal/ports/jobrunner"
	"github.com/amyasnikov/ibf/internal/ports/repository"
	"github.com/amyasnikov/ibf/internal/service/authz"
)

func serviceRESTTypeValues() map[string]any {
	return map[string]any{
		"base_url": "https://api.example.com",
		"headers": []any{
			map[string]any{"name": "Authorization", "value": "Token hunter2", "secret": true},
			map[string]any{"name": "X-Public", "value": "visible"},
		},
		"endpoints": []any{map[string]any{"path": "/devices", "file": "devices.json"}},
	}
}

func serviceRESTSource() datasource.GenericDataSource {
	return datasource.GenericDataSource{
		ID: 21, Name: "rest-source", Type: datasource.DataSourceTypeREST, TypeValues: serviceRESTTypeValues(),
	}
}

func TestDataSourceRequestsUseJSONNumbers(t *testing.T) {
	t.Parallel()
	var create DataSourceCreateRequest
	require.NoError(t, json.Unmarshal([]byte(`{"type_values":{"number":1}}`), &create))
	assert.Equal(t, json.Number("1"), create.TypeValues["number"])

	var update DataSourceUpdateRequest
	require.NoError(t, json.Unmarshal([]byte(`{"type_values":{"number":1}}`), &update))
	assert.Equal(t, json.Number("1"), update.TypeValues["number"])
}

func TestDataSourceServiceRESTRedactsGetAndAudit(t *testing.T) {
	t.Parallel()
	now := time.Now()
	source := serviceRESTSource()
	repo := fakeDataSourceRepo{
		createFunc: func(_ context.Context, _ int64, ds datasource.GenericDataSource) (meta.WithMeta[datasource.GenericDataSource], error) {
			source = ds
			source.ID = 21
			return meta.NewMeta(source, now, now, testTeamField), nil
		},
		getByIDFunc: func(context.Context, int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return meta.NewMeta(source, now, now, testTeamField), nil
		},
	}
	var entries []domainaudit.Entry
	uow := fakeDataSourceUoW{dataSourceRepo: repo, auditRepo: recordingAuditRepo(&entries)}
	service := NewDataSourceService(
		fakeWithDataSourceUoW(uow, nil), fakeWithDataSourceUoW(uow, nil), authz.NewAuthorizer(false),
	)
	_, err := service.Create(context.Background(), superuserCaller, DataSourceCreateRequest{
		TeamID: testTeamID, Name: "rest-source", Type: "rest", TypeValues: serviceRESTTypeValues(),
	})
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, []string{"/data_source/21/type_values/headers/0/value"}, entries[0].Diff.SecretChanges)
	auditJSON, err := json.Marshal(entries[0].Diff.Changes)
	require.NoError(t, err)
	assert.NotContains(t, string(auditJSON), "hunter2")
	assert.Contains(t, string(auditJSON), "visible")

	got, err := service.GetByID(context.Background(), superuserCaller, 21)
	require.NoError(t, err)
	headers := got.TypeValues["headers"].([]any)
	assert.NotContains(t, headers[0], "value")
	assert.Equal(t, true, headers[0].(map[string]any)["secret"])
	assert.Equal(t, "visible", headers[1].(map[string]any)["value"])
	assert.Equal(t, "Token hunter2", source.TypeValues["headers"].([]any)[0].(map[string]any)["value"])
}

func TestDataSourceServiceUpdateRESTHeaders(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name          string
		headers       []any
		wantSecret    string
		wantErr       string
		secretChanged bool
	}{
		{
			name: "retain existing secret",
			headers: []any{
				map[string]any{"name": "authorization", "secret": true},
				map[string]any{"name": "X-Public", "value": "updated"},
			},
			wantSecret: "Token hunter2",
		},
		{
			name: "explicit empty secret",
			headers: []any{
				map[string]any{"name": "Authorization", "value": "", "secret": true},
			},
			wantSecret: "", secretChanged: true,
		},
		{
			name:    "new secret without value",
			headers: []any{map[string]any{"name": "X-New", "secret": true}},
			wantErr: "headers[0].value",
		},
		{
			name:    "non-secret without value",
			headers: []any{map[string]any{"name": "X-New"}},
			wantErr: "headers[0].value",
		},
		{
			name:    "existing non-secret cannot omit after becoming secret",
			headers: []any{map[string]any{"name": "X-Public", "secret": true}},
			wantErr: "headers[0].value",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			now := time.Now()
			source := serviceRESTSource()
			require.NoError(t, source.Validate())
			var updated datasource.GenericDataSource
			repo := fakeDataSourceRepo{
				getByIDFunc: func(context.Context, int64) (meta.WithMeta[datasource.GenericDataSource], error) {
					return meta.NewMeta(source, now, now, testTeamField), nil
				},
				updateFunc: func(_ context.Context, ds datasource.GenericDataSource, _ ...repository.DataSourceField) error {
					updated = ds
					return nil
				},
			}
			var entries []domainaudit.Entry
			uow := fakeDataSourceUoW{dataSourceRepo: repo, auditRepo: recordingAuditRepo(&entries)}
			service := NewDataSourceService(
				fakeWithDataSourceUoW(uow, nil), fakeWithDataSourceUoW(uow, nil), authz.NewAuthorizer(false),
			)
			err := service.Update(context.Background(), superuserCaller, source.ID, DataSourceUpdateRequest{
				TypeValues: map[string]any{"headers": test.headers},
			})
			if test.wantErr != "" {
				meta.AssertValidationErrorContains(t, err, test.wantErr)
				return
			}
			require.NoError(t, err)
			headers := updated.TypeValues["headers"].([]any)
			assert.Equal(t, test.wantSecret, headers[0].(map[string]any)["value"])
			require.Len(t, entries, 1)
			if test.secretChanged {
				assert.Equal(t, []string{"/data_source/21/type_values/headers/0/value"}, entries[0].Diff.SecretChanges)
			}
		})
	}
}

func TestDataSourceServiceUpdateRESTPreservesOmittedListsAndReplacesEndpoints(t *testing.T) {
	t.Parallel()
	now := time.Now()
	source := serviceRESTSource()
	require.NoError(t, source.Validate())
	originalHeaders := source.TypeValues["headers"]
	var updated datasource.GenericDataSource
	repo := fakeDataSourceRepo{
		getByIDFunc: func(context.Context, int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return meta.NewMeta(source, now, now, testTeamField), nil
		},
		updateFunc: func(_ context.Context, ds datasource.GenericDataSource, _ ...repository.DataSourceField) error {
			updated = ds
			return nil
		},
	}
	uow := fakeDataSourceUoW{dataSourceRepo: repo}
	service := NewDataSourceService(
		fakeWithDataSourceUoW(uow, nil), fakeWithDataSourceUoW(uow, nil), authz.NewAuthorizer(false),
	)
	err := service.Update(context.Background(), superuserCaller, source.ID, DataSourceUpdateRequest{
		TypeValues: map[string]any{"base_url": "https://new.example.com"},
	})
	require.NoError(t, err)
	assert.Equal(t, originalHeaders, updated.TypeValues["headers"])
	assert.Equal(t, source.TypeValues["endpoints"], updated.TypeValues["endpoints"])

	err = service.Update(context.Background(), superuserCaller, source.ID, DataSourceUpdateRequest{
		TypeValues: map[string]any{"endpoints": []any{}},
	})
	require.NoError(t, err)
	assert.Empty(t, updated.TypeValues["endpoints"])
	assert.Equal(t, originalHeaders, updated.TypeValues["headers"])
}

func TestDataSourceServiceScheduleRESTSync(t *testing.T) {
	t.Parallel()
	source := serviceRESTSource()
	var scheduled bool
	repo := fakeDataSourceRepo{
		getByIDFunc: func(context.Context, int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return meta.NewMeta(source, time.Now(), time.Now(), testTeamField), nil
		},
	}
	runner := fakeJobRunner{runJobWithMetaFunc: func(
		_ context.Context, _ meta.Link, _ []int64, args portsjobrunner.JobArgs,
	) (job.Job, error) {
		scheduled = true
		assert.Equal(t, int64(21), args.(*SyncArgs).DataSourceID)
		return job.Job{ID: 99, Workflow: job.WorkflowDSSync, Status: job.JobStatusPending}, nil
	}}
	uow := fakeDataSourceUoW{dataSourceRepo: repo, jobRunner: runner}
	service := NewDataSourceService(
		fakeWithDataSourceUoW(uow, nil), fakeWithDataSourceUoW(uow, nil), authz.NewAuthorizer(false),
	)
	result, err := service.ScheduleSync(context.Background(), superuserCaller, source.ID)
	require.NoError(t, err)
	assert.True(t, scheduled)
	assert.Equal(t, int64(99), result.ID)
}
