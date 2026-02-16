package data

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

func TestGitSyncService_Sync_HappyPath(t *testing.T) {
	ctx := context.Background()
	setTempWorkingDir(t)

	writeFile(t, "keep.tf", []byte("keep"))
	writeFile(t, "change.tf", []byte("new"))
	writeFile(t, "new.tf", []byte("new"))
	writeFile(t, "exclude.txt", []byte("ignore"))
	writeFile(t, "ignore.txt", []byte("skip"))

	existing := []datasource.DataFile{
		dataFileWithChecksum(1, "keep.tf", []byte("keep")),
		dataFileWithChecksum(2, "change.tf", []byte("old")),
		dataFileWithChecksum(3, "exclude.txt", []byte("ignore")),
		dataFileWithChecksum(4, "missing.tf", []byte("gone")),
	}

	ds := gitGenericDataSource(1, "", []string{"*.tf"})
	dsMeta := meta.NewMeta(ds, time.Time{}, time.Time{})

	var created []datasource.DataFile
	var updated []datasource.DataFile
	var deleted []int64
	createCalls := 0
	updateCalls := 0
	deleteCalls := 0

	dataFileRepo := fakeDataFileRepo{
		getBriefByDataSourceIDFunc: func(ctx context.Context, id int64) ([]meta.WithMeta[datasource.DataFile], error) {
			items := make([]meta.WithMeta[datasource.DataFile], 0, len(existing))
			for _, f := range existing {
				items = append(items, meta.NewMeta(f, time.Time{}, time.Time{}))
			}
			return items, nil
		},
		bulkCreateFunc: func(ctx context.Context, datasourceId int64, datafiles []datasource.DataFile) error {
			createCalls++
			created = append(created, datafiles...)
			return nil
		},
		bulkUpdateFunc: func(ctx context.Context, datafiles []datasource.DataFile) error {
			updateCalls++
			updated = append(updated, datafiles...)
			return nil
		},
		bulkDeleteFunc: func(ctx context.Context, ids []int64) error {
			deleteCalls++
			deleted = append(deleted, ids...)
			return nil
		},
	}

	dataSourceRepo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return dsMeta, nil
		},
	}

	cloner := fakeGitCloner{
		cloneFunc: func(ctx context.Context, ds *datasource.GitDataSource, dir string) error {
			if dir != "." {
				return fmt.Errorf("unexpected clone dir %q", dir)
			}
			return nil
		},
	}

	logger := &fakeLogger{}
	service := newGitSyncService(dataFileRepo, dataSourceRepo, cloner, 2, ".")

	err := service.Sync(ctx, logger, 1)

	require.NoError(t, err)
	assert.Equal(t, 1, createCalls)
	assert.Equal(t, 1, updateCalls)
	assert.Equal(t, 1, deleteCalls)

	require.Len(t, created, 1)
	assert.Equal(t, "new.tf", created[0].Path)
	assert.Equal(t, []byte("new"), created[0].Data)

	require.Len(t, updated, 1)
	assert.Equal(t, "change.tf", updated[0].Path)

	require.Len(t, deleted, 2)
	assert.ElementsMatch(t, []int64{3, 4}, deleted)
	assert.Equal(t, 1, logger.infoCalls)
}

func TestGitSyncService_Sync_ReturnsWithUoWError(t *testing.T) {
	ctx := context.Background()
	expected := errors.New("uow error")
	service := &GitSyncService{
		withUoWTX: func(ctx context.Context, fn func(DataFileUoW) error) error {
			return expected
		},
	}

	err := service.Sync(ctx, &fakeLogger{}, 1)

	assert.ErrorIs(t, err, expected)
}

func TestGitSyncService_Sync_RollbackOnError(t *testing.T) {
	ctx := context.Background()
	expected := errors.New("get by id error")
	syncBeginCalls := 0
	syncCommitCalls := 0
	syncRollbackCalls := 0

	dataSourceRepo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return meta.WithMeta[datasource.GenericDataSource]{}, expected
		},
	}

	uow := fakeDataFileUoW{
		dataFileRepo:   fakeDataFileRepo{},
		dataSourceRepo: dataSourceRepo,
	}

	callCount := 0
	service := &GitSyncService{
		withUoWTX: func(ctx context.Context, fn func(DataFileUoW) error) error {
			callCount++
			if callCount == 1 {
				// First call: the sync transaction
				uow.beginFunc = func(ctx context.Context) error { syncBeginCalls++; return nil }
				uow.commitFunc = func(ctx context.Context) error { syncCommitCalls++; return nil }
				uow.rollbackFunc = func(ctx context.Context) error { syncRollbackCalls++; return nil }
				if err := uow.Begin(ctx); err != nil {
					return err
				}
				if err := fn(uow); err != nil {
					_ = uow.Rollback(ctx)
					return err
				}
				return uow.Commit(ctx)
			}
			// Second call: the setSyncing cleanup
			return fn(uow)
		},
		tmpDir:    "tmp",
		batchSize: 1,
		cloner:    fakeGitCloner{},
	}

	err := service.Sync(ctx, &fakeLogger{}, 1)

	assert.ErrorIs(t, err, expected)
	require.Equal(t, 1, syncBeginCalls)
	require.Equal(t, 0, syncCommitCalls)
	require.Equal(t, 1, syncRollbackCalls)
	require.Equal(t, 2, callCount) // sync + setSyncing
}

func TestGitSyncService_Sync_ReturnsGetByIDError(t *testing.T) {
	ctx := context.Background()
	expected := errors.New("get by id error")

	dataSourceRepo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return meta.WithMeta[datasource.GenericDataSource]{}, expected
		},
	}

	service := newGitSyncService(fakeDataFileRepo{}, dataSourceRepo, fakeGitCloner{}, 1, "tmp")
	err := service.Sync(ctx, &fakeLogger{}, 1)

	assert.ErrorIs(t, err, expected)
}

func TestGitSyncService_Sync_ReturnsCloneError(t *testing.T) {
	ctx := context.Background()
	expected := errors.New("clone error")
	ds := gitGenericDataSource(1, "repo", []string{"*.tf"})
	dsMeta := meta.NewMeta(ds, time.Time{}, time.Time{})

	dataSourceRepo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return dsMeta, nil
		},
	}

	cloner := fakeGitCloner{
		cloneFunc: func(ctx context.Context, ds *datasource.GitDataSource, dir string) error {
			return expected
		},
	}

	service := newGitSyncService(fakeDataFileRepo{}, dataSourceRepo, cloner, 1, "tmp")
	err := service.Sync(ctx, &fakeLogger{}, 1)

	assert.ErrorIs(t, err, expected)
}

func TestGitSyncService_Sync_ReturnsGetBriefError(t *testing.T) {
	ctx := context.Background()
	expected := errors.New("get brief error")
	ds := gitGenericDataSource(1, "repo", []string{"*.tf"})
	dsMeta := meta.NewMeta(ds, time.Time{}, time.Time{})

	dataSourceRepo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return dsMeta, nil
		},
	}

	dataFileRepo := fakeDataFileRepo{
		getBriefByDataSourceIDFunc: func(ctx context.Context, id int64) ([]meta.WithMeta[datasource.DataFile], error) {
			return nil, expected
		},
	}

	service := newGitSyncService(dataFileRepo, dataSourceRepo, fakeGitCloner{}, 1, "tmp")
	err := service.Sync(ctx, &fakeLogger{}, 1)

	assert.ErrorIs(t, err, expected)
}

func TestGitSyncService_Sync_ReturnsBulkCreateError(t *testing.T) {
	ctx := context.Background()
	setTempWorkingDir(t)

	writeFile(t, "new.tf", []byte("new"))
	ds := gitGenericDataSource(1, "", []string{"*.tf"})
	dsMeta := meta.NewMeta(ds, time.Time{}, time.Time{})
	expected := errors.New("bulk create error")

	dataSourceRepo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return dsMeta, nil
		},
	}

	dataFileRepo := fakeDataFileRepo{
		getBriefByDataSourceIDFunc: func(ctx context.Context, id int64) ([]meta.WithMeta[datasource.DataFile], error) {
			return nil, nil
		},
		bulkCreateFunc: func(ctx context.Context, datasourceId int64, datafiles []datasource.DataFile) error {
			return expected
		},
	}

	service := newGitSyncService(dataFileRepo, dataSourceRepo, fakeGitCloner{}, 1, ".")
	err := service.Sync(ctx, &fakeLogger{}, 1)

	assert.ErrorIs(t, err, expected)
}

func TestGitSyncService_Sync_ReturnsBulkUpdateError(t *testing.T) {
	ctx := context.Background()
	setTempWorkingDir(t)

	writeFile(t, "change.tf", []byte("new"))
	ds := gitGenericDataSource(1, "", []string{"*.tf"})
	dsMeta := meta.NewMeta(ds, time.Time{}, time.Time{})
	expected := errors.New("bulk update error")

	existing := []datasource.DataFile{
		dataFileWithChecksum(1, "change.tf", []byte("old")),
	}

	dataSourceRepo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return dsMeta, nil
		},
	}

	dataFileRepo := fakeDataFileRepo{
		getBriefByDataSourceIDFunc: func(ctx context.Context, id int64) ([]meta.WithMeta[datasource.DataFile], error) {
			items := make([]meta.WithMeta[datasource.DataFile], 0, len(existing))
			for _, f := range existing {
				items = append(items, meta.NewMeta(f, time.Time{}, time.Time{}))
			}
			return items, nil
		},
		bulkUpdateFunc: func(ctx context.Context, datafiles []datasource.DataFile) error {
			return expected
		},
	}

	service := newGitSyncService(dataFileRepo, dataSourceRepo, fakeGitCloner{}, 1, ".")
	err := service.Sync(ctx, &fakeLogger{}, 1)

	assert.ErrorIs(t, err, expected)
}

func TestGitSyncService_Sync_ReturnsBulkDeleteError(t *testing.T) {
	ctx := context.Background()
	setTempWorkingDir(t)

	ds := gitGenericDataSource(1, "", []string{"*.tf"})
	dsMeta := meta.NewMeta(ds, time.Time{}, time.Time{})
	expected := errors.New("bulk delete error")

	existing := []datasource.DataFile{
		dataFileWithChecksum(1, "missing.tf", []byte("gone")),
	}

	dataSourceRepo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return dsMeta, nil
		},
	}

	dataFileRepo := fakeDataFileRepo{
		getBriefByDataSourceIDFunc: func(ctx context.Context, id int64) ([]meta.WithMeta[datasource.DataFile], error) {
			items := make([]meta.WithMeta[datasource.DataFile], 0, len(existing))
			for _, f := range existing {
				items = append(items, meta.NewMeta(f, time.Time{}, time.Time{}))
			}
			return items, nil
		},
		bulkDeleteFunc: func(ctx context.Context, ids []int64) error {
			return expected
		},
	}

	service := newGitSyncService(dataFileRepo, dataSourceRepo, fakeGitCloner{}, 1, ".")
	err := service.Sync(ctx, &fakeLogger{}, 1)

	assert.ErrorIs(t, err, expected)
}

func TestGitSyncService_Sync_ClearsIsSyncingOnSuccess(t *testing.T) {
	ctx := context.Background()
	setTempWorkingDir(t)

	ds := gitGenericDataSource(1, "", []string{"*.tf"})
	dsMeta := meta.NewMeta(ds, time.Time{}, time.Time{})

	var updatedFields []repository.Field
	dataSourceRepo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return dsMeta, nil
		},
		updateFieldsFunc: func(ctx context.Context, id int64, fields ...repository.Field) error {
			updatedFields = append(updatedFields, fields...)
			return nil
		},
	}

	dataFileRepo := fakeDataFileRepo{
		getBriefByDataSourceIDFunc: func(ctx context.Context, id int64) ([]meta.WithMeta[datasource.DataFile], error) {
			return nil, nil
		},
		bulkCreateFunc: func(ctx context.Context, datasourceId int64, datafiles []datasource.DataFile) error {
			return nil
		},
		bulkDeleteFunc: func(ctx context.Context, ids []int64) error {
			return nil
		},
	}

	service := newGitSyncService(dataFileRepo, dataSourceRepo, fakeGitCloner{}, 1, ".")
	before := time.Now()
	err := service.Sync(ctx, &fakeLogger{}, 1)

	require.NoError(t, err)
	require.Len(t, updatedFields, 2)
	assert.Equal(t, "is_syncing", updatedFields[0].Name)
	assert.Equal(t, false, updatedFields[0].Value)
	assert.Equal(t, "last_synced", updatedFields[1].Name)
	lastSynced, ok := updatedFields[1].Value.(time.Time)
	require.True(t, ok)
	assert.False(t, lastSynced.Before(before))
}

func TestGitSyncService_Sync_ClearsIsSyncingOnFailure(t *testing.T) {
	ctx := context.Background()
	expected := errors.New("get by id error")

	var updatedFields []repository.Field
	dataSourceRepo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return meta.WithMeta[datasource.GenericDataSource]{}, expected
		},
		updateFieldsFunc: func(ctx context.Context, id int64, fields ...repository.Field) error {
			updatedFields = append(updatedFields, fields...)
			return nil
		},
	}

	service := newGitSyncService(fakeDataFileRepo{}, dataSourceRepo, fakeGitCloner{}, 1, "tmp")
	err := service.Sync(ctx, &fakeLogger{}, 1)

	assert.ErrorIs(t, err, expected)
	require.Len(t, updatedFields, 1)
	assert.Equal(t, "is_syncing", updatedFields[0].Name)
	assert.Equal(t, false, updatedFields[0].Value)
}

func newGitSyncService(
	dataFileRepo repository.DataFileRepository,
	dataSourceRepo repository.DataSourceRepository,
	cloner GitCloner,
	batchSize int,
	tmpDir string,
) *GitSyncService {
	uow := fakeDataFileUoW{
		dataFileRepo:   dataFileRepo,
		dataSourceRepo: dataSourceRepo,
	}
	return &GitSyncService{
		withUoWTX: func(ctx context.Context, fn func(DataFileUoW) error) error {
			return fn(uow)
		},
		tmpDir:    tmpDir,
		batchSize: batchSize,
		cloner:    cloner,
	}
}

func gitGenericDataSource(id int64, name string, includePatterns []string) datasource.GenericDataSource {
	return datasource.GenericDataSource{
		ID:   id,
		Name: name,
		Type: datasource.DataSourceTypeGit,
		TypeValues: map[string]any{
			"url":              "https://example.com/repo.git",
			"branch":           "main",
			"include_patterns": includePatterns,
		},
		Syncable: true,
	}
}

func dataFileWithChecksum(id int64, path string, data []byte) datasource.DataFile {
	file := datasource.DataFile{
		ID:   id,
		Path: path,
		Data: data,
	}
	_ = file.CalculateChecksum()
	return file
}

func setTempWorkingDir(t *testing.T) {
	t.Helper()
	tmp := t.TempDir()
	old, err := os.Getwd()
	if err != nil {
		t.Fatalf("get working dir: %v", err)
	}
	if err := os.Chdir(tmp); err != nil {
		t.Fatalf("chdir to temp: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(old)
	})
}

func writeFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write file %s: %v", path, err)
	}
}
