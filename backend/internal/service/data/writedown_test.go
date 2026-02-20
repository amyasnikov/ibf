package data

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

func TestWritedownService_WriteDown_ContextError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	service := WritedownService{
		DataFileRepository: fakeDataFileRepo{
			getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[datasource.DataFile], error) {
				return nil, errors.New("unexpected call")
			},
		},
		FileDir: t.TempDir(),
	}

	err := service.WriteDown(ctx, &datasource.LocalDataSource{ID: 1, Name: "ds"})

	assert.ErrorIs(t, err, context.Canceled)
}

func TestWritedownService_WriteDown_RepoError(t *testing.T) {
	ctx := context.Background()
	expected := errors.New("repo error")

	service := WritedownService{
		DataFileRepository: fakeDataFileRepo{
			getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[datasource.DataFile], error) {
				return nil, expected
			},
		},
		FileDir: t.TempDir(),
	}

	err := service.WriteDown(ctx, &datasource.LocalDataSource{ID: 1, Name: "ds"})

	assert.ErrorIs(t, err, expected)
}

func TestWritedownService_WriteDown_UpdatesAndCleans(t *testing.T) {
	ctx := context.Background()
	baseDir := t.TempDir()
	ds := &datasource.LocalDataSource{ID: 1, Name: "ds"}
	dsDir := filepath.Join(baseDir, ds.Name)
	require.NoError(t, os.MkdirAll(dsDir, 0o755))

	writeFileAt(t, filepath.Join(dsDir, "keep.txt"), []byte("keep"))
	writeFileAt(t, filepath.Join(dsDir, "change.txt"), []byte("disk"))
	writeFileAt(t, filepath.Join(dsDir, "extra.txt"), []byte("remove"))

	existing := []datasource.DataFile{
		dataFileWithChecksum(1, "keep.txt", []byte("keep")),
		dataFileWithChecksum(2, "change.txt", []byte("old")),
	}

	fillCalls := 0
	dataFileRepo := fakeDataFileRepo{
		getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[datasource.DataFile], error) {
			items := make([]meta.WithMeta[datasource.DataFile], 0, len(existing))
			for _, f := range existing {
				items = append(items, meta.NewMeta(f, time.Time{}, time.Time{}))
			}
			return items, nil
		},
		fillContentsFunc: func(ctx context.Context, df *datasource.DataFile) error {
			fillCalls++
			df.Data = []byte("repo")
			return df.CalculateChecksum()
		},
	}

	service := WritedownService{
		DataFileRepository: dataFileRepo,
		FileDir:            baseDir,
	}

	err := service.WriteDown(ctx, ds)

	require.NoError(t, err)
	require.Equal(t, dsDir, ds.LocalPath)
	assert.Equal(t, 1, fillCalls)
	assert.Equal(t, []byte("keep"), readFile(t, filepath.Join(dsDir, "keep.txt")))
	assert.Equal(t, []byte("repo"), readFile(t, filepath.Join(dsDir, "change.txt")))
	assert.NoFileExists(t, filepath.Join(dsDir, "extra.txt"))
}

func TestWritedownService_WriteDown_CreatesNestedFilesWhenDirMissing(t *testing.T) {
	ctx := context.Background()
	baseDir := t.TempDir()
	ds := &datasource.LocalDataSource{ID: 7, Name: "nested-ds"}
	dsDir := filepath.Join(baseDir, ds.Name)

	existing := []datasource.DataFile{
		dataFileWithChecksum(1, filepath.Join("nested", "sub", "file.txt"), []byte("old")),
	}

	dataFileRepo := fakeDataFileRepo{
		getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[datasource.DataFile], error) {
			items := make([]meta.WithMeta[datasource.DataFile], 0, len(existing))
			for _, f := range existing {
				items = append(items, meta.NewMeta(f, time.Time{}, time.Time{}))
			}
			return items, nil
		},
		fillContentsFunc: func(ctx context.Context, df *datasource.DataFile) error {
			df.Data = []byte("repo")
			return df.CalculateChecksum()
		},
	}

	service := WritedownService{
		DataFileRepository: dataFileRepo,
		FileDir:            baseDir,
	}

	err := service.WriteDown(ctx, ds)

	require.NoError(t, err)
	require.Equal(t, dsDir, ds.LocalPath)
	assert.Equal(t, []byte("repo"), readFile(t, filepath.Join(dsDir, "nested", "sub", "file.txt")))
}

func TestWritedownService_Delete(t *testing.T) {
	baseDir := t.TempDir()
	dsName := "ds"
	dsDir := filepath.Join(baseDir, dsName)
	require.NoError(t, os.MkdirAll(dsDir, 0o755))
	writeFileAt(t, filepath.Join(dsDir, "file.txt"), []byte("data"))

	service := WritedownService{FileDir: baseDir}

	err := service.Delete(dsName)

	require.NoError(t, err)
	assert.NoDirExists(t, dsDir)
}

func writeFileAt(t *testing.T, path string, data []byte) {
	t.Helper()
	require.NoError(t, os.WriteFile(path, data, 0o644))
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	return data
}
