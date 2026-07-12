package datasource

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/amyasnikov/iacinator/internal/domain/meta"

	"github.com/stretchr/testify/assert"
)

type dataFileOption func(*DataFile)

func newValidDataFile(opts ...dataFileOption) DataFile {
	df := DataFile{
		Path: "dir/file.txt",
		Data: []byte("sample data"),
	}
	for _, opt := range opts {
		opt(&df)
	}
	return df
}

func withPath(path string) dataFileOption {
	return func(df *DataFile) {
		df.Path = path
	}
}

func withData(data []byte) dataFileOption {
	return func(df *DataFile) {
		df.Data = data
	}
}

func TestDataFileValidatePath(t *testing.T) {
	t.Parallel()

	separator := string(filepath.Separator)
	tests := []struct {
		name        string
		path        string
		wantPath    string
		wantErrText string
	}{
		{
			name:        "empty path",
			path:        "",
			wantPath:    "",
			wantErrText: "path cannot be the current directory",
		},
		{
			name:        "current directory",
			path:        ".",
			wantPath:    ".",
			wantErrText: "path cannot be the current directory",
		},
		{
			name:        "absolute path",
			path:        "/tmp/file.txt",
			wantPath:    "/tmp/file.txt",
			wantErrText: "path must be relative",
		},
		{
			name:        "escaping path",
			path:        ".." + separator + "file.txt",
			wantPath:    ".." + separator + "file.txt",
			wantErrText: "stay within the data source",
		},
		{
			name:     "path requiring cleanup",
			path:     "dir" + separator + separator + "." + separator + "nested" + separator + ".." + separator + "file.txt" + separator,
			wantPath: filepath.Join("dir", "file.txt"),
		},
		{
			name:     "valid relative path",
			path:     filepath.Join("dir", "file.txt"),
			wantPath: filepath.Join("dir", "file.txt"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			df := newValidDataFile(withPath(test.path))
			err := df.Validate()
			assert.Equal(t, test.wantPath, df.Path)
			if test.wantErrText == "" {
				assert.NoError(t, err)
				return
			}
			meta.AssertValidationErrorContains(t, err, test.wantErrText)
		})
	}
}

func TestDataFileValidateRequiresData(t *testing.T) {
	t.Parallel()

	df := newValidDataFile(withData(nil))
	err := df.Validate()
	meta.AssertValidationErrorContains(t, err, "data is required")
}

func TestDataFileChecksum(t *testing.T) {
	t.Parallel()

	df := newValidDataFile(withData([]byte("hello")))
	err := df.CalculateChecksum()
	assert.NoError(t, err)
	assert.Equal(t, "5d41402abc4b2a76b9719d911017c592", df.Checksum)

	df.Checksum = ""
	checksum, err := df.GetChecksum()
	assert.NoError(t, err)
	assert.Equal(t, "5d41402abc4b2a76b9719d911017c592", checksum)

	empty := newValidDataFile(withData(nil))
	_, err = empty.GetChecksum()
	assert.ErrorContains(t, err, "data is required")
}

func TestDataFileWriteDownAndReadFrom(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	data := []byte("config data")
	relPath := filepath.Join("nested", "file.txt")

	df := newValidDataFile(
		withPath(relPath),
		withData(data),
	)

	err := df.WriteDown(dir)
	assert.NoError(t, err)

	filePath := filepath.Join(dir, relPath)
	written, err := os.ReadFile(filePath)
	assert.NoError(t, err)
	assert.Equal(t, data, written)

	separator := string(filepath.Separator)
	uncleanRelPath := "nested" + separator + "child" + separator + ".." + separator + "." + separator + "file.txt"
	readBack := newValidDataFile(withPath(uncleanRelPath))
	readBack.Data = nil
	err = readBack.ReadFrom(dir)
	assert.NoError(t, err)
	assert.Equal(t, relPath, readBack.Path)
	assert.Equal(t, data, readBack.Data)
	err = df.CalculateChecksum()
	assert.NoError(t, err)
	assert.Equal(t, df.Checksum, readBack.Checksum)

	missing := DataFile{Path: "missing.txt"}
	err = missing.ReadFrom(dir)
	assert.ErrorContains(t, err, "file does not exist")
}

func TestDataFileHasChanged(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	relPath := "file.txt"
	data := []byte("content")

	df := newValidDataFile(
		withPath(relPath),
		withData(data),
	)

	err := df.WriteDown(dir)
	assert.NoError(t, err)

	changed, err := df.HasChanged(dir)
	assert.NoError(t, err)
	assert.False(t, changed)

	err = os.WriteFile(filepath.Join(dir, relPath), []byte("other"), 0o644)
	assert.NoError(t, err)

	changed, err = df.HasChanged(dir)
	assert.NoError(t, err)
	assert.True(t, changed)

	missing := newValidDataFile(
		withPath("missing.txt"),
		withData(data),
	)
	changed, err = missing.HasChanged(dir)
	assert.NoError(t, err)
	assert.True(t, changed)
}
