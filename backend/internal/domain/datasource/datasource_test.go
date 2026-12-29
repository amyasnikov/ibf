package datasource

import (
	"encoding/json"
	"testing"

	"github.com/amyasnikov/ibf/internal/domain/meta"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type localDataSourceOption func(*LocalDataSource)

func newValidLocalDataSource(opts ...localDataSourceOption) LocalDataSource {
	ds := LocalDataSource{
		ID:   1,
		Name: "source-1",
	}
	for _, opt := range opts {
		opt(&ds)
	}
	return ds
}

func withLocalName(name string) localDataSourceOption {
	return func(ds *LocalDataSource) {
		ds.Name = name
	}
}

type gitDataSourceOption func(*GitDataSource)

func newValidGitDataSource(opts ...gitDataSourceOption) GitDataSource {
	ds := GitDataSource{
		LocalDataSource: newValidLocalDataSource(),
		URL:             "https://example.com/org/repo.git",
		Branch:          "main",
		Username:        "",
		Password:        "",
		IncludePatterns: []string{"**/*.txt"},
	}
	for _, opt := range opts {
		opt(&ds)
	}
	return ds
}

func withGitName(name string) gitDataSourceOption {
	return func(ds *GitDataSource) {
		ds.Name = name
	}
}

func withGitURL(url string) gitDataSourceOption {
	return func(ds *GitDataSource) {
		ds.URL = url
	}
}

func withGitBranch(branch string) gitDataSourceOption {
	return func(ds *GitDataSource) {
		ds.Branch = branch
	}
}

func withGitPassword(password string) gitDataSourceOption {
	return func(ds *GitDataSource) {
		ds.Password = password
	}
}

func withGitIncludePatterns(patterns []string) gitDataSourceOption {
	return func(ds *GitDataSource) {
		ds.IncludePatterns = patterns
	}
}

func newValidGenericLocalDataSource(opts ...localDataSourceOption) GenericDataSource {
	local := newValidLocalDataSource(opts...)
	return GenericDataSource{
		ID:         local.ID,
		Name:       local.Name,
		Type:       DataSourceTypeLocal,
		TypeValues: local.TypeValues(),
	}
}

func newValidGenericGitDataSource(opts ...gitDataSourceOption) GenericDataSource {
	git := newValidGitDataSource(opts...)
	return GenericDataSource{
		ID:         git.ID,
		Name:       git.Name,
		Type:       DataSourceTypeGit,
		TypeValues: git.TypeValues(),
	}
}

func TestLocalDataSourceValidateName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		value       string
		wantErrText string
	}{
		{
			name:        "empty name",
			value:       "",
			wantErrText: "field is required",
		},
		{
			name:        "dot name",
			value:       ".",
			wantErrText: "must not be '.' or '..'",
		},
		{
			name:        "double dot name",
			value:       "..",
			wantErrText: "must not be '.' or '..'",
		},
		{
			name:        "invalid characters",
			value:       "bad name",
			wantErrText: "invalid characters",
		},
		{
			name:        "valid name",
			value:       "valid_name-1",
			wantErrText: "",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			ds := newValidLocalDataSource(withLocalName(test.value))
			err := ds.Validate()
			if test.wantErrText == "" {
				assert.NoError(t, err)
				return
			}
			meta.AssertValidationErrorContains(t, err, test.wantErrText)
		})
	}
}

func TestGitDataSourceValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		opts        []gitDataSourceOption
		wantErrText string
	}{
		{
			name:        "empty url",
			opts:        []gitDataSourceOption{withGitURL("")},
			wantErrText: "field is required",
		},
		{
			name:        "invalid url scheme",
			opts:        []gitDataSourceOption{withGitURL("git@github.com/org/repo.git")},
			wantErrText: "url must start with http:// or https://",
		},
		{
			name:        "empty branch",
			opts:        []gitDataSourceOption{withGitBranch("")},
			wantErrText: "field is required",
		},
		{
			name:        "invalid branch format",
			opts:        []gitDataSourceOption{withGitBranch("-bad")},
			wantErrText: "field has invalid format",
		},
		{
			name:        "empty name",
			opts:        []gitDataSourceOption{withGitName("")},
			wantErrText: "field is required",
		},
		{
			name:        "password without username",
			opts:        []gitDataSourceOption{withGitPassword("secret")},
			wantErrText: "field is required if password is provided",
		},
		{
			name:        "valid datasource",
			opts:        nil,
			wantErrText: "",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			ds := newValidGitDataSource(test.opts...)
			err := ds.Validate()
			if test.wantErrText == "" {
				assert.NoError(t, err)
				return
			}
			meta.AssertValidationErrorContains(t, err, test.wantErrText)
		})
	}
}

func TestGitDataSourceShouldInclude(t *testing.T) {
	t.Parallel()

	ds := newValidGitDataSource(withGitIncludePatterns([]string{"*.txt", "configs/*.yml"}))
	assert.True(t, ds.ShouldInclude("readme.txt"))
	assert.True(t, ds.ShouldInclude("configs/app.yml"))
	assert.False(t, ds.ShouldInclude("configs/app.yaml"))

	ds = newValidGitDataSource(withGitIncludePatterns([]string{"[invalid"}))
	assert.False(t, ds.ShouldInclude("readme.txt"))
}

func TestGenericDataSourceIsSyncable(t *testing.T) {
	t.Parallel()

	local := newValidGenericLocalDataSource()
	assert.False(t, local.IsSyncable(), "local data source is never syncable")

	jobID := int64(1)
	local.LockedByJob = meta.Link{ID: jobID}
	assert.False(t, local.IsSyncable(), "local data source is never syncable even when locked")

	git := newValidGenericGitDataSource()
	assert.True(t, git.IsSyncable(), "git data source is syncable when not locked")

	git.LockedByJob = meta.Link{ID: jobID}
	assert.False(t, git.IsSyncable(), "git data source is not syncable when locked by a job")
}

func TestGenericDataSourceCheckIfSyncable(t *testing.T) {
	t.Parallel()

	local := newValidGenericLocalDataSource()
	err := local.CheckIfSyncable()
	var localErr meta.EntityValidationError
	require.ErrorAs(t, err, &localErr)
	assert.Equal(t, []string{"local data sources cannot be synced"}, localErr.GeneralErrors)

	git := newValidGenericGitDataSource()
	assert.NoError(t, git.CheckIfSyncable())

	git.LockedByJob = meta.Link{ID: 1}
	err = git.CheckIfSyncable()
	var lockedErr meta.EntityLockedError
	require.ErrorAs(t, err, &lockedErr)
	assert.Equal(t, meta.EntityTypeDataSource, lockedErr.Entity)
	assert.Equal(t, int64(1), lockedErr.JobID)
}

func TestGenericDataSourceValidateLocal(t *testing.T) {
	t.Parallel()

	ds := newValidGenericLocalDataSource()
	err := ds.Validate()
	assert.NoError(t, err)
	assert.NotNil(t, ds.TypeValues)
	assert.Len(t, ds.TypeValues, 0)
}

func TestGenericDataSourceValidateLocalRejectsTypeValues(t *testing.T) {
	t.Parallel()

	ds := newValidGenericLocalDataSource()
	ds.TypeValues = map[string]any{
		"url": "https://example.com/repo.git",
	}
	err := ds.Validate()
	meta.AssertValidationErrorContains(t, err, "type_values")
}

func TestGenericDataSourceValidateGit(t *testing.T) {
	t.Parallel()

	ds := newValidGenericGitDataSource()
	err := ds.Validate()
	assert.NoError(t, err)
	assert.Equal(t, "https://example.com/org/repo.git", ds.TypeValues["url"])
	assert.Equal(t, "main", ds.TypeValues["branch"])
}

func TestGenericDataSourceUpdateTypeValuesGit(t *testing.T) {
	t.Parallel()
	ds := newValidGenericGitDataSource()
	ds.TypeValues["username"] = "bot"
	ds.TypeValues["password"] = "secret"

	changed, err := ds.UpdateTypeValues(map[string]any{
		"branch":  "develop",
		"unknown": "ignored",
	})
	require.NoError(t, err)
	assert.True(t, changed)
	assert.Equal(t, "develop", ds.TypeValues["branch"])
	assert.Equal(t, "secret", ds.TypeValues["password"])
	assert.Equal(t, "https://example.com/org/repo.git", ds.TypeValues["url"])
	assert.NotContains(t, ds.TypeValues, "unknown")
}

func TestGenericDataSourceUpdateTypeValuesGitChangeDetection(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		updates map[string]any
		want    bool
	}{
		{name: "same branch", updates: map[string]any{"branch": "main"}, want: false},
		{
			name:    "same include patterns from JSON",
			updates: map[string]any{"include_patterns": []any{"**/*.txt"}},
			want:    false,
		},
		{name: "explicit same password", updates: map[string]any{"password": "secret"}, want: true},
		{name: "unknown field", updates: map[string]any{"unknown": "value"}, want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			ds := newValidGenericGitDataSource()
			ds.TypeValues["username"] = "bot"
			ds.TypeValues["password"] = "secret"
			changed, err := ds.UpdateTypeValues(test.updates)
			require.NoError(t, err)
			assert.Equal(t, test.want, changed)
		})
	}
}

func TestGenericDataSourceInvalidType(t *testing.T) {
	t.Parallel()

	ds := newValidGenericLocalDataSource()
	ds.Type = "invalid"
	err := ds.Validate()
	assert.ErrorContains(t, err, "invalid datasource type")
}

func TestGenericDataSourceAsGitDataSourceTypeMismatch(t *testing.T) {
	t.Parallel()

	ds := newValidGenericLocalDataSource()
	_, err := ds.AsGitDataSource()
	assert.ErrorContains(t, err, "data source type is local")
}

func TestGenericDataSourceAsLocalDataSourceTypeMismatch(t *testing.T) {
	t.Parallel()

	ds := newValidGenericGitDataSource()
	_, err := ds.AsLocalDataSource()
	assert.ErrorContains(t, err, "data source type is git")
}

func TestGenericDataSourceAsGitDataSourceMissingFields(t *testing.T) {
	t.Parallel()

	ds := newValidGenericGitDataSource()
	ds.TypeValues = map[string]any{}
	_, err := ds.AsGitDataSource()
	meta.AssertValidationErrorContains(t, err, "type_values.url: is required")
}

func TestGenericDataSourceAsGitDataSourceRejectsUnknownTypeValue(t *testing.T) {
	t.Parallel()

	ds := newValidGenericGitDataSource()
	ds.TypeValues["unknown"] = "value"
	_, err := ds.AsGitDataSource()
	meta.AssertValidationErrorContains(t, err, "type_values.unknown")
}

func TestGenericDataSourceAsGitDataSourceRejectsInvalidTypeValue(t *testing.T) {
	t.Parallel()

	ds := newValidGenericGitDataSource()
	ds.TypeValues["url"] = 123
	_, err := ds.AsGitDataSource()
	meta.AssertValidationErrorContains(t, err, "type_values.url")
}

func TestGenericDataSourceSnapshotOmitsSecrets(t *testing.T) {
	ds := GenericDataSource{
		ID:   1,
		Name: "repo",
		Type: DataSourceTypeGit,
		TypeValues: map[string]any{
			"url":              "https://example.com/repo.git",
			"branch":           "main",
			"username":         "",
			"password":         "hunter2",
			"include_patterns": []any{},
		},
	}
	snapshot, err := ds.Snapshot()
	require.NoError(t, err)
	data, err := json.Marshal(snapshot)
	require.NoError(t, err)
	require.JSONEq(t, `{
		"name": "repo",
		"type": "git",
		"type_values": {
			"url": "https://example.com/repo.git",
			"branch": "main",
			"username": "",
			"include_patterns": []
		}
	}`, string(data))
	require.Equal(t, "hunter2", ds.TypeValues["password"])
	secrets, err := ds.SecretValues()
	require.NoError(t, err)
	require.Equal(t, map[string]any{"/type_values/password": "hunter2"}, secrets)
}

func TestGenericDataSourceSnapshotLocal(t *testing.T) {
	ds := GenericDataSource{ID: 1, Name: "local", Type: DataSourceTypeLocal}
	snapshot, err := ds.Snapshot()
	require.NoError(t, err)
	data, err := json.Marshal(snapshot)
	require.NoError(t, err)
	require.JSONEq(t, `{"name":"local","type":"local","type_values":{}}`, string(data))
	secrets, err := ds.SecretValues()
	require.NoError(t, err)
	require.Empty(t, secrets)
}

func TestGenericDataSourceSecretValuesSkipsEmpty(t *testing.T) {
	ds := GenericDataSource{Type: DataSourceTypeGit, TypeValues: map[string]any{
		"url": "https://example.com/repo.git", "branch": "main", "password": "",
	}}
	secrets, err := ds.SecretValues()
	require.NoError(t, err)
	require.Empty(t, secrets)
}
