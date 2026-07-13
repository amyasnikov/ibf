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

	dir, err := service.WriteDown(ctx, datasource.GenericDataSource{ID: 1, Name: "ds"})

	assert.ErrorIs(t, err, context.Canceled)
	assert.Empty(t, dir)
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

	dir, err := service.WriteDown(ctx, datasource.GenericDataSource{ID: 1, Name: "ds"})

	assert.ErrorIs(t, err, expected)
	assert.Empty(t, dir)
}

func TestWritedownService_WriteDown_UpdatesAndCleans(t *testing.T) {
	ctx := context.Background()
	baseDir := t.TempDir()
	ds := datasource.GenericDataSource{ID: 1, Name: "ds"}
	dsDir := filepath.Join(baseDir, "1_ds")
	require.NoError(t, os.MkdirAll(dsDir, 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(dsDir, "empty", "nested"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(dsDir, "obsolete", "nested"), 0o755))

	writeFileAt(t, filepath.Join(dsDir, "keep.txt"), []byte("keep"))
	writeFileAt(t, filepath.Join(dsDir, "change.txt"), []byte("disk"))
	writeFileAt(t, filepath.Join(dsDir, "obsolete", "nested", "extra.txt"), []byte("remove"))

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

	dir, err := service.WriteDown(ctx, ds)

	require.NoError(t, err)
	assert.Equal(t, dsDir, dir)
	assert.Equal(t, 1, fillCalls)
	assert.DirExists(t, dsDir)
	assert.Equal(t, []byte("keep"), readFile(t, filepath.Join(dsDir, "keep.txt")))
	assert.Equal(t, []byte("repo"), readFile(t, filepath.Join(dsDir, "change.txt")))
	assert.NoDirExists(t, filepath.Join(dsDir, "empty"))
	assert.NoDirExists(t, filepath.Join(dsDir, "obsolete"))
}

func TestWritedownService_WriteDown_CreatesNestedFilesWhenDirMissing(t *testing.T) {
	ctx := context.Background()
	baseDir := t.TempDir()
	ds := datasource.GenericDataSource{ID: 7, Name: "nested-ds"}
	dsDir := filepath.Join(baseDir, "7_nested-ds")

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

	dir, err := service.WriteDown(ctx, ds)

	require.NoError(t, err)
	assert.Equal(t, dsDir, dir)
	assert.Equal(t, []byte("repo"), readFile(t, filepath.Join(dsDir, "nested", "sub", "file.txt")))
}

func TestWritedownService_WriteDownPartial_SyncsSelectedFolder(t *testing.T) {
	ctx := context.Background()
	baseDir := t.TempDir()
	ds := datasource.GenericDataSource{ID: 11, Name: "ds"}
	dsDir := filepath.Join(baseDir, "11_ds")
	selectedRel := filepath.Join("modules", "network")
	selectedDir := filepath.Join(dsDir, selectedRel)
	siblingDir := filepath.Join(dsDir, "modules", "storage")

	require.NoError(t, os.MkdirAll(filepath.Join(selectedDir, "empty", "nested"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(selectedDir, "obsolete", "nested"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(siblingDir, "empty", "nested"), 0o755))
	writeFileAt(t, filepath.Join(selectedDir, "keep.txt"), []byte("keep"))
	writeFileAt(t, filepath.Join(selectedDir, "change.txt"), []byte("disk"))
	writeFileAt(t, filepath.Join(selectedDir, "obsolete", "nested", "extra.txt"), []byte("remove"))
	writeFileAt(t, filepath.Join(siblingDir, "untouched.txt"), []byte("untouched"))

	existing := []datasource.DataFile{
		dataFileWithChecksum(1, filepath.Join(selectedRel, "keep.txt"), []byte("keep")),
		dataFileWithChecksum(2, filepath.Join(selectedRel, "change.txt"), []byte("repo-change")),
		dataFileWithChecksum(3, filepath.Join(selectedRel, "new", "nested.txt"), []byte("repo-new")),
	}
	repoContents := map[int64][]byte{
		2: []byte("repo-change"),
		3: []byte("repo-new"),
	}
	var filled []string
	dataFileRepo := fakeDataFileRepo{
		getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[datasource.DataFile], error) {
			spec := repository.NewQuerySpec(opts...)
			assert.Equal(t, []repository.Filter{
				{Field: "data_source_id", Op: repository.OpEq, Value: ds.ID},
				{Field: "path", Op: repository.OpPrefix, Value: selectedRel + string(filepath.Separator)},
			}, spec.Filters)

			items := make([]meta.WithMeta[datasource.DataFile], 0, len(existing))
			for _, file := range existing {
				items = append(items, meta.NewMeta(file, time.Time{}, time.Time{}))
			}
			return items, nil
		},
		fillContentsFunc: func(ctx context.Context, df *datasource.DataFile) error {
			filled = append(filled, df.Path)
			df.Data = repoContents[df.ID]
			return nil
		},
	}
	service := WritedownService{DataFileRepository: dataFileRepo, FileDir: baseDir}
	separator := string(filepath.Separator)
	folder := "." + separator + "modules" + separator + "temp" + separator + ".." + separator + "network" + separator

	dir, err := service.WriteDownPartial(ctx, ds, folder)

	require.NoError(t, err)
	assert.Equal(t, selectedDir, dir)
	assert.ElementsMatch(t, []string{
		filepath.Join(selectedRel, "change.txt"),
		filepath.Join(selectedRel, "new", "nested.txt"),
	}, filled)
	assert.DirExists(t, selectedDir)
	assert.Equal(t, []byte("keep"), readFile(t, filepath.Join(selectedDir, "keep.txt")))
	assert.Equal(t, []byte("repo-change"), readFile(t, filepath.Join(selectedDir, "change.txt")))
	assert.Equal(t, []byte("repo-new"), readFile(t, filepath.Join(selectedDir, "new", "nested.txt")))
	assert.NoDirExists(t, filepath.Join(selectedDir, "empty"))
	assert.NoDirExists(t, filepath.Join(selectedDir, "obsolete"))
	assert.Equal(t, []byte("untouched"), readFile(t, filepath.Join(siblingDir, "untouched.txt")))
	assert.DirExists(t, filepath.Join(siblingDir, "empty", "nested"))
}

func TestWritedownService_WriteDownPartial_NormalizesFolderAndKeepsSyncRoot(t *testing.T) {
	separator := string(filepath.Separator)
	tests := []struct {
		name   string
		folder string
		clean  string
	}{
		{name: "empty", folder: "", clean: "."},
		{name: "current directory", folder: ".", clean: "."},
		{name: "normalized root", folder: "a" + separator + "..", clean: "."},
		{
			name:   "normalized nested folder",
			folder: "." + separator + "empty" + separator + "temp" + separator + ".." + separator + "nested" + separator,
			clean:  filepath.Join("empty", "nested"),
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			baseDir := t.TempDir()
			ds := datasource.GenericDataSource{ID: 12, Name: "ds"}
			dataFileRepo := fakeDataFileRepo{
				getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[datasource.DataFile], error) {
					spec := repository.NewQuerySpec(opts...)
					wantFilters := []repository.Filter{
						{Field: "data_source_id", Op: repository.OpEq, Value: ds.ID},
					}
					if test.clean != "." {
						wantFilters = append(wantFilters, repository.Filter{
							Field: "path",
							Op:    repository.OpPrefix,
							Value: test.clean + separator,
						})
					}
					assert.Equal(t, wantFilters, spec.Filters)
					return nil, nil
				},
			}
			service := WritedownService{DataFileRepository: dataFileRepo, FileDir: baseDir}

			dir, err := service.WriteDownPartial(context.Background(), ds, test.folder)

			require.NoError(t, err)
			expectedDir := filepath.Join(baseDir, "12_ds", test.clean)
			assert.Equal(t, expectedDir, dir)
			assert.DirExists(t, expectedDir)
		})
	}
}

func TestWritedownService_WriteDownPartial_RejectsFoldersOutsideDataSource(t *testing.T) {
	absFolder := t.TempDir()
	separator := string(filepath.Separator)
	for _, folder := range []string{
		absFolder,
		"..",
		".." + separator + "outside",
		"inside" + separator + ".." + separator + ".." + separator + "outside",
	} {
		t.Run(folder, func(t *testing.T) {
			baseDir := t.TempDir()
			ds := datasource.GenericDataSource{ID: 13, Name: "ds"}
			called := false
			service := WritedownService{
				DataFileRepository: fakeDataFileRepo{
					getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[datasource.DataFile], error) {
						called = true
						return nil, errors.New("unexpected call")
					},
				},
				FileDir: baseDir,
			}

			dir, err := service.WriteDownPartial(context.Background(), ds, folder)

			assert.Error(t, err)
			assert.Empty(t, dir)
			assert.False(t, called)
			assert.NoDirExists(t, filepath.Join(baseDir, "13_ds"))
		})
	}
}

func TestWritedownService_Delete(t *testing.T) {
	baseDir := t.TempDir()
	ds := datasource.GenericDataSource{ID: 14, Name: "ds"}
	dsDir := filepath.Join(baseDir, "14_ds")
	siblingDir := filepath.Join(baseDir, "15_ds")
	require.NoError(t, os.MkdirAll(dsDir, 0o755))
	require.NoError(t, os.MkdirAll(siblingDir, 0o755))
	writeFileAt(t, filepath.Join(dsDir, "file.txt"), []byte("data"))
	writeFileAt(t, filepath.Join(siblingDir, "file.txt"), []byte("other data"))

	service := WritedownService{FileDir: baseDir}

	err := service.Delete(ds)

	require.NoError(t, err)
	assert.NoDirExists(t, dsDir)
	assert.DirExists(t, siblingDir)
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
