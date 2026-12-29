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

	"github.com/amyasnikov/ibf/internal/domain/datasource"
	domainjob "github.com/amyasnikov/ibf/internal/domain/job"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/ports/repository"
)

const syncTestJobID int64 = 7

func syncTestContext() context.Context {
	return domainjob.ContextWithJobID(context.Background(), syncTestJobID)
}

func lockedDataSourceMeta(ds datasource.GenericDataSource) meta.WithMeta[datasource.GenericDataSource] {
	ds.LockedByJob = meta.Link{ID: syncTestJobID}
	return meta.NewMeta(ds, time.Time{}, time.Time{})
}

func TestDataSourceSyncService_Sync_HappyPath(t *testing.T) {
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
	dsMeta := lockedDataSourceMeta(ds)

	var created []datasource.DataFile
	var updated []datasource.DataFile
	var deleted []int64
	createCalls := 0
	updateCalls := 0
	deleteCalls := 0

	dataFileRepo := fakeDataFileRepo{
		getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[datasource.DataFile], error) {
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
	service := newDataSourceSyncService(dataFileRepo, dataSourceRepo, cloner, 2, ".")

	err := service.Sync(syncTestContext(), logger, 1)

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

func TestDataSourceSyncService_Sync_ReturnsWithUoWError(t *testing.T) {
	expected := errors.New("uow error")
	service := &DataSourceSyncService{
		withUoWTX: func(ctx context.Context, fn func(DataFileUoW) error) error {
			return expected
		},
	}

	err := service.Sync(syncTestContext(), &fakeLogger{}, 1)

	assert.ErrorIs(t, err, expected)
}

func TestDataSourceSyncService_Sync_RollbackOnError(t *testing.T) {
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
	service := &DataSourceSyncService{
		withUoWTX: func(ctx context.Context, fn func(DataFileUoW) error) error {
			callCount++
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
		},
		fetchers: map[datasource.DataSourceType]fileFetcher{
			datasource.DataSourceTypeGit: gitFileFetcher{cloner: fakeGitCloner{}, tmpDir: "tmp"},
		},
		batchSize: 1,
	}

	err := service.Sync(syncTestContext(), &fakeLogger{}, 1)

	assert.ErrorIs(t, err, expected)
	require.Equal(t, 1, syncBeginCalls)
	require.Equal(t, 0, syncCommitCalls)
	require.Equal(t, 1, syncRollbackCalls)
	require.Equal(t, 1, callCount) // the worker middleware releases the lock
}

func TestDataSourceSyncService_Sync_RejectsLocalDataSource(t *testing.T) {
	ds := datasource.GenericDataSource{
		ID:   1,
		Name: "local-one",
		Type: datasource.DataSourceTypeLocal,
	}
	dataSourceRepo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return lockedDataSourceMeta(ds), nil
		},
		clearLockedByJobIDFunc: func(context.Context, int64, int64) (bool, error) {
			return true, nil
		},
	}
	cloner := fakeGitCloner{
		cloneFunc: func(ctx context.Context, ds *datasource.GitDataSource, dir string) error {
			t.Fatal("clone should not be called for local data source")
			return nil
		},
	}
	service := newDataSourceSyncService(fakeDataFileRepo{}, dataSourceRepo, cloner, 1, "tmp")
	err := service.Sync(syncTestContext(), &fakeLogger{}, 1)

	var validation interface{ ErrorKind() meta.ErrorKind }
	require.ErrorAs(t, err, &validation)
	assert.Equal(t, meta.ErrorKindValidation, validation.ErrorKind())
}

func TestDataSourceSyncService_Sync_ReturnsGetByIDError(t *testing.T) {
	expected := errors.New("get by id error")

	dataSourceRepo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return meta.WithMeta[datasource.GenericDataSource]{}, expected
		},
	}

	service := newDataSourceSyncService(fakeDataFileRepo{}, dataSourceRepo, fakeGitCloner{}, 1, "tmp")
	err := service.Sync(syncTestContext(), &fakeLogger{}, 1)

	assert.ErrorIs(t, err, expected)
}

func TestDataSourceSyncService_Sync_ReturnsCloneError(t *testing.T) {
	expected := errors.New("clone error")
	ds := gitGenericDataSource(1, "repo", []string{"*.tf"})
	dsMeta := lockedDataSourceMeta(ds)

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

	service := newDataSourceSyncService(fakeDataFileRepo{}, dataSourceRepo, cloner, 1, "tmp")
	err := service.Sync(syncTestContext(), &fakeLogger{}, 1)

	assert.ErrorIs(t, err, expected)
}

func TestDataSourceSyncService_Sync_ReturnsGetBriefError(t *testing.T) {
	setTempWorkingDir(t)
	mkDir(t, "tmp/repo")
	expected := errors.New("get brief error")
	ds := gitGenericDataSource(1, "repo", []string{"*.tf"})
	dsMeta := lockedDataSourceMeta(ds)

	dataSourceRepo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return dsMeta, nil
		},
	}

	dataFileRepo := fakeDataFileRepo{
		getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[datasource.DataFile], error) {
			return nil, expected
		},
	}

	service := newDataSourceSyncService(dataFileRepo, dataSourceRepo, fakeGitCloner{}, 1, "tmp")
	err := service.Sync(syncTestContext(), &fakeLogger{}, 1)

	assert.ErrorIs(t, err, expected)
}

func TestDataSourceSyncService_Sync_ReturnsBulkCreateError(t *testing.T) {
	setTempWorkingDir(t)

	writeFile(t, "new.tf", []byte("new"))
	ds := gitGenericDataSource(1, "", []string{"*.tf"})
	dsMeta := lockedDataSourceMeta(ds)
	expected := errors.New("bulk create error")

	dataSourceRepo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return dsMeta, nil
		},
	}

	dataFileRepo := fakeDataFileRepo{
		getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[datasource.DataFile], error) {
			return nil, nil
		},
		bulkCreateFunc: func(ctx context.Context, datasourceId int64, datafiles []datasource.DataFile) error {
			return expected
		},
	}

	service := newDataSourceSyncService(dataFileRepo, dataSourceRepo, fakeGitCloner{}, 1, ".")
	err := service.Sync(syncTestContext(), &fakeLogger{}, 1)

	assert.ErrorIs(t, err, expected)
}

func TestDataSourceSyncService_Sync_ReturnsBulkUpdateError(t *testing.T) {
	setTempWorkingDir(t)

	writeFile(t, "change.tf", []byte("new"))
	ds := gitGenericDataSource(1, "", []string{"*.tf"})
	dsMeta := lockedDataSourceMeta(ds)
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
		getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[datasource.DataFile], error) {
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

	service := newDataSourceSyncService(dataFileRepo, dataSourceRepo, fakeGitCloner{}, 1, ".")
	err := service.Sync(syncTestContext(), &fakeLogger{}, 1)

	assert.ErrorIs(t, err, expected)
}

func TestDataSourceSyncService_Sync_ReturnsBulkDeleteError(t *testing.T) {
	setTempWorkingDir(t)

	ds := gitGenericDataSource(1, "", []string{"*.tf"})
	dsMeta := lockedDataSourceMeta(ds)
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
		getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[datasource.DataFile], error) {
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

	service := newDataSourceSyncService(dataFileRepo, dataSourceRepo, fakeGitCloner{}, 1, ".")
	err := service.Sync(syncTestContext(), &fakeLogger{}, 1)

	assert.ErrorIs(t, err, expected)
}

func TestDataSourceSyncService_Sync_UpdateReadsNewContent(t *testing.T) {
	setTempWorkingDir(t)
	mkDir(t, "repo")

	writeFile(t, "repo/a.tf", []byte("updated-content-a"))
	writeFile(t, "repo/b.tf", []byte("updated-content-b"))

	existing := []datasource.DataFile{
		dataFileWithChecksum(1, "a.tf", []byte("old-a")),
		dataFileWithChecksum(2, "b.tf", []byte("old-b")),
	}

	ds := gitGenericDataSource(1, "repo", []string{"*.tf"})
	dsMeta := lockedDataSourceMeta(ds)

	var updated []datasource.DataFile

	dataFileRepo := fakeDataFileRepo{
		getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[datasource.DataFile], error) {
			items := make([]meta.WithMeta[datasource.DataFile], 0, len(existing))
			for _, f := range existing {
				items = append(items, meta.NewMeta(f, time.Time{}, time.Time{}))
			}
			return items, nil
		},
		bulkCreateFunc: func(ctx context.Context, datasourceId int64, datafiles []datasource.DataFile) error {
			return nil
		},
		bulkUpdateFunc: func(ctx context.Context, datafiles []datasource.DataFile) error {
			updated = append(updated, datafiles...)
			return nil
		},
		bulkDeleteFunc: func(ctx context.Context, ids []int64) error {
			return nil
		},
	}

	dataSourceRepo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return dsMeta, nil
		},
	}

	service := newDataSourceSyncService(dataFileRepo, dataSourceRepo, fakeGitCloner{}, 10, ".")
	err := service.Sync(syncTestContext(), &fakeLogger{}, 1)

	require.NoError(t, err)
	require.Len(t, updated, 2)

	updatedByPath := make(map[string]datasource.DataFile)
	for _, u := range updated {
		updatedByPath[u.Path] = u
	}

	a := updatedByPath["a.tf"]
	assert.Equal(t, []byte("updated-content-a"), a.Data)
	assert.NotEmpty(t, a.Checksum)

	b := updatedByPath["b.tf"]
	assert.Equal(t, []byte("updated-content-b"), b.Data)
	assert.NotEmpty(t, b.Checksum)
}

func TestDataSourceSyncService_Sync_UpdateBatchingWithLeftover(t *testing.T) {
	setTempWorkingDir(t)
	mkDir(t, "repo")

	writeFile(t, "repo/a.tf", []byte("new-a"))
	writeFile(t, "repo/b.tf", []byte("new-b"))
	writeFile(t, "repo/c.tf", []byte("new-c"))

	existing := []datasource.DataFile{
		dataFileWithChecksum(1, "a.tf", []byte("old-a")),
		dataFileWithChecksum(2, "b.tf", []byte("old-b")),
		dataFileWithChecksum(3, "c.tf", []byte("old-c")),
	}

	ds := gitGenericDataSource(1, "repo", []string{"*.tf"})
	dsMeta := lockedDataSourceMeta(ds)

	updateCalls := 0
	var updateBatchSizes []int

	dataFileRepo := fakeDataFileRepo{
		getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[datasource.DataFile], error) {
			items := make([]meta.WithMeta[datasource.DataFile], 0, len(existing))
			for _, f := range existing {
				items = append(items, meta.NewMeta(f, time.Time{}, time.Time{}))
			}
			return items, nil
		},
		bulkCreateFunc: func(ctx context.Context, datasourceId int64, datafiles []datasource.DataFile) error {
			return nil
		},
		bulkUpdateFunc: func(ctx context.Context, datafiles []datasource.DataFile) error {
			updateCalls++
			updateBatchSizes = append(updateBatchSizes, len(datafiles))
			return nil
		},
		bulkDeleteFunc: func(ctx context.Context, ids []int64) error {
			return nil
		},
	}

	dataSourceRepo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return dsMeta, nil
		},
	}

	service := newDataSourceSyncService(dataFileRepo, dataSourceRepo, fakeGitCloner{}, 2, ".")
	err := service.Sync(syncTestContext(), &fakeLogger{}, 1)

	require.NoError(t, err)
	assert.Equal(t, 2, updateCalls)
	assert.Equal(t, []int{2, 1}, updateBatchSizes)
}

func TestDataSourceSyncService_Sync_SkipsUnchangedFiles(t *testing.T) {
	setTempWorkingDir(t)
	mkDir(t, "repo")

	writeFile(t, "repo/unchanged.tf", []byte("same-content"))
	writeFile(t, "repo/changed.tf", []byte("new-content"))

	existing := []datasource.DataFile{
		dataFileWithChecksum(1, "changed.tf", []byte("old-content")),
		dataFileWithChecksum(2, "unchanged.tf", []byte("same-content")),
	}

	ds := gitGenericDataSource(1, "repo", []string{"*.tf"})
	dsMeta := lockedDataSourceMeta(ds)

	var updated []datasource.DataFile

	dataFileRepo := fakeDataFileRepo{
		getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[datasource.DataFile], error) {
			items := make([]meta.WithMeta[datasource.DataFile], 0, len(existing))
			for _, f := range existing {
				items = append(items, meta.NewMeta(f, time.Time{}, time.Time{}))
			}
			return items, nil
		},
		bulkCreateFunc: func(ctx context.Context, datasourceId int64, datafiles []datasource.DataFile) error {
			return nil
		},
		bulkUpdateFunc: func(ctx context.Context, datafiles []datasource.DataFile) error {
			updated = append(updated, datafiles...)
			return nil
		},
		bulkDeleteFunc: func(ctx context.Context, ids []int64) error {
			return nil
		},
	}

	dataSourceRepo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return dsMeta, nil
		},
	}

	service := newDataSourceSyncService(dataFileRepo, dataSourceRepo, fakeGitCloner{}, 10, ".")
	err := service.Sync(syncTestContext(), &fakeLogger{}, 1)

	require.NoError(t, err)
	require.Len(t, updated, 1)
	assert.Equal(t, "changed.tf", updated[0].Path)
	assert.Equal(t, int64(1), updated[0].ID)
}

func TestDataSourceSyncService_Sync_DeletesFilesNotOnDisk(t *testing.T) {
	setTempWorkingDir(t)
	mkDir(t, "repo")

	writeFile(t, "repo/present.tf", []byte("here"))

	existing := []datasource.DataFile{
		dataFileWithChecksum(1, "present.tf", []byte("here")),
		dataFileWithChecksum(2, "gone.tf", []byte("was-here")),
		dataFileWithChecksum(3, "also_gone.tf", []byte("was-also-here")),
	}

	ds := gitGenericDataSource(1, "repo", []string{"*.tf"})
	dsMeta := lockedDataSourceMeta(ds)

	var deleted []int64

	dataFileRepo := fakeDataFileRepo{
		getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[datasource.DataFile], error) {
			items := make([]meta.WithMeta[datasource.DataFile], 0, len(existing))
			for _, f := range existing {
				items = append(items, meta.NewMeta(f, time.Time{}, time.Time{}))
			}
			return items, nil
		},
		bulkCreateFunc: func(ctx context.Context, datasourceId int64, datafiles []datasource.DataFile) error {
			return nil
		},
		bulkUpdateFunc: func(ctx context.Context, datafiles []datasource.DataFile) error {
			return nil
		},
		bulkDeleteFunc: func(ctx context.Context, ids []int64) error {
			deleted = append(deleted, ids...)
			return nil
		},
	}

	dataSourceRepo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return dsMeta, nil
		},
	}

	service := newDataSourceSyncService(dataFileRepo, dataSourceRepo, fakeGitCloner{}, 10, ".")
	err := service.Sync(syncTestContext(), &fakeLogger{}, 1)

	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{2, 3}, deleted)
}

func TestDataSourceSyncService_Sync_DeletesExcludedExistingFiles(t *testing.T) {
	setTempWorkingDir(t)
	mkDir(t, "repo")

	writeFile(t, "repo/keep.tf", []byte("keep"))
	writeFile(t, "repo/exclude.yaml", []byte("excluded"))
	writeFile(t, "repo/exclude.json", []byte("excluded"))

	existing := []datasource.DataFile{
		dataFileWithChecksum(1, "keep.tf", []byte("keep")),
		dataFileWithChecksum(2, "exclude.yaml", []byte("excluded")),
		dataFileWithChecksum(3, "exclude.json", []byte("excluded")),
	}

	ds := gitGenericDataSource(1, "repo", []string{"*.tf"})
	dsMeta := lockedDataSourceMeta(ds)

	var deleted []int64

	dataFileRepo := fakeDataFileRepo{
		getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[datasource.DataFile], error) {
			items := make([]meta.WithMeta[datasource.DataFile], 0, len(existing))
			for _, f := range existing {
				items = append(items, meta.NewMeta(f, time.Time{}, time.Time{}))
			}
			return items, nil
		},
		bulkCreateFunc: func(ctx context.Context, datasourceId int64, datafiles []datasource.DataFile) error {
			return nil
		},
		bulkUpdateFunc: func(ctx context.Context, datafiles []datasource.DataFile) error {
			return nil
		},
		bulkDeleteFunc: func(ctx context.Context, ids []int64) error {
			deleted = append(deleted, ids...)
			return nil
		},
	}

	dataSourceRepo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return dsMeta, nil
		},
	}

	service := newDataSourceSyncService(dataFileRepo, dataSourceRepo, fakeGitCloner{}, 10, ".")
	err := service.Sync(syncTestContext(), &fakeLogger{}, 1)

	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{2, 3}, deleted)
}

func TestDataSourceSyncService_Sync_NoDeletesWhenAllFilesMatch(t *testing.T) {
	setTempWorkingDir(t)
	mkDir(t, "repo")

	writeFile(t, "repo/a.tf", []byte("content-a"))
	writeFile(t, "repo/b.tf", []byte("content-b"))

	existing := []datasource.DataFile{
		dataFileWithChecksum(1, "a.tf", []byte("content-a")),
		dataFileWithChecksum(2, "b.tf", []byte("content-b")),
	}

	ds := gitGenericDataSource(1, "repo", []string{"*.tf"})
	dsMeta := lockedDataSourceMeta(ds)

	deleteCalls := 0
	var deleted []int64

	dataFileRepo := fakeDataFileRepo{
		getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[datasource.DataFile], error) {
			items := make([]meta.WithMeta[datasource.DataFile], 0, len(existing))
			for _, f := range existing {
				items = append(items, meta.NewMeta(f, time.Time{}, time.Time{}))
			}
			return items, nil
		},
		bulkCreateFunc: func(ctx context.Context, datasourceId int64, datafiles []datasource.DataFile) error {
			return nil
		},
		bulkUpdateFunc: func(ctx context.Context, datafiles []datasource.DataFile) error {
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

	service := newDataSourceSyncService(dataFileRepo, dataSourceRepo, fakeGitCloner{}, 10, ".")
	err := service.Sync(syncTestContext(), &fakeLogger{}, 1)

	require.NoError(t, err)
	assert.Equal(t, 1, deleteCalls)
	assert.Empty(t, deleted)
}

func TestDataSourceSyncServiceUpdateDBLoadsOnlyCreatedAndUpdatedFiles(t *testing.T) {
	existing := []datasource.DataFile{
		dataFileWithChecksum(1, "same.tf", []byte("same")),
		dataFileWithChecksum(2, "change.tf", []byte("old")),
		dataFileWithChecksum(3, "gone.tf", []byte("gone")),
	}
	loaded := []string{}
	remoteFile := func(file datasource.DataFile) fetchedFile {
		return fetchedFile{
			path:     file.Path,
			checksum: file.Checksum,
			load: func(context.Context) (datasource.DataFile, error) {
				loaded = append(loaded, file.Path)
				return file, nil
			},
		}
	}
	fetched := []fetchedFile{
		remoteFile(dataFileWithChecksum(0, "same.tf", []byte("same"))),
		remoteFile(dataFileWithChecksum(0, "change.tf", []byte("new"))),
		remoteFile(dataFileWithChecksum(0, "new.tf", []byte("new"))),
	}
	created, updated, deleted := reconcileFiles(existing, fetched)
	var createdFiles, updatedFiles []datasource.DataFile
	repo := fakeDataFileRepo{
		bulkCreateFunc: func(_ context.Context, _ int64, files []datasource.DataFile) error {
			createdFiles = append(createdFiles, files...)
			return nil
		},
		bulkUpdateFunc: func(_ context.Context, files []datasource.DataFile) error {
			updatedFiles = append(updatedFiles, files...)
			return nil
		},
		bulkDeleteFunc: func(_ context.Context, ids []int64) error {
			assert.Equal(t, []int64{3}, ids)
			return nil
		},
	}
	service := DataSourceSyncService{batchSize: 2}

	require.NoError(t, service.updateDB(context.Background(), 1, created, updated, deleted, repo))
	assert.Equal(t, []string{"new.tf", "change.tf"}, loaded)
	require.Len(t, createdFiles, 1)
	assert.Zero(t, createdFiles[0].ID)
	require.Len(t, updatedFiles, 1)
	assert.Equal(t, int64(2), updatedFiles[0].ID)
}

func newDataSourceSyncService(
	dataFileRepo repository.DataFileRepository,
	dataSourceRepo repository.DataSourceRepository,
	cloner gitCloner,
	batchSize int,
	tmpDir string,
) *DataSourceSyncService {
	uow := fakeDataFileUoW{
		dataFileRepo:   dataFileRepo,
		dataSourceRepo: dataSourceRepo,
	}
	return &DataSourceSyncService{
		withUoWTX: func(ctx context.Context, fn func(DataFileUoW) error) error {
			return fn(uow)
		},
		fetchers: map[datasource.DataSourceType]fileFetcher{
			datasource.DataSourceTypeGit: gitFileFetcher{cloner: cloner, tmpDir: tmpDir},
		},
		batchSize: batchSize,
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

func mkDir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
}

func writeFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write file %s: %v", path, err)
	}
}
