package data

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/transport/http"

	"github.com/amyasnikov/ibf/internal/domain/datasource"
)

type gitFileFetcher struct {
	cloner gitCloner
	tmpDir string
}

func (f gitFileFetcher) Fetch(
	ctx context.Context,
	source datasource.GenericDataSource,
) ([]fetchedFile, error) {
	gitDS, err := source.AsGitDataSource()
	if err != nil {
		return nil, err
	}
	cloneDir := filepath.Join(f.tmpDir, gitDS.Name)
	if err := f.cloner.CloneTo(ctx, &gitDS, cloneDir); err != nil {
		return nil, err
	}
	return gitFetchedFiles(ctx, gitDS, cloneDir)
}

func gitFetchedFiles(
	ctx context.Context,
	gitDS datasource.GitDataSource,
	cloneDir string,
) ([]fetchedFile, error) {
	files := []fetchedFile{}
	err := filepath.WalkDir(cloneDir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if entry.IsDir() && entry.Name() == ".git" {
			return filepath.SkipDir
		}
		if entry.IsDir() {
			return nil
		}
		relPath, err := filepath.Rel(cloneDir, path)
		if err != nil {
			return err
		}
		if !gitDS.ShouldInclude(relPath) {
			return nil
		}
		file := datasource.DataFile{Path: relPath}
		if err := file.CalculateChecksumFrom(cloneDir); err != nil {
			return err
		}
		files = append(files, newGitFetchedFile(cloneDir, file))
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to walk clone dir: %w", err)
	}
	return files, nil
}

func newGitFetchedFile(cloneDir string, file datasource.DataFile) fetchedFile {
	path := file.Path
	return fetchedFile{
		path:     path,
		checksum: file.Checksum,
		load: func(ctx context.Context) (datasource.DataFile, error) {
			if err := ctx.Err(); err != nil {
				return datasource.DataFile{}, err
			}
			file := datasource.DataFile{Path: path}
			if err := file.ReadFrom(cloneDir); err != nil {
				return datasource.DataFile{}, err
			}
			return file, nil
		},
	}
}

// GoGitCloner is a gitCloner implementation based on go-git.
// It performs a shallow clone (depth=1) of a single branch into the provided directory.
type GoGitCloner struct{}

func (c GoGitCloner) CloneTo(ctx context.Context, ds *datasource.GitDataSource, dir string) error {
	cleanDir := filepath.Clean(dir)
	if cleanDir == "" || cleanDir == "." || cleanDir == string(filepath.Separator) {
		return errors.New("invalid clone directory")
	}

	// Ensure we always clone into a clean project folder.
	// This matches the expectation that `dir` is the destination (e.g. -o output folder + datasource name).
	if err := os.RemoveAll(cleanDir); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(cleanDir), 0o755); err != nil {
		return err
	}

	opts := &git.CloneOptions{
		URL:           ds.URL,
		Depth:         1, // shallow clone
		SingleBranch:  true,
		ReferenceName: plumbing.NewBranchReferenceName(ds.Branch),
		Tags:          git.NoTags,
		Progress:      io.Discard,
	}
	if ds.Username != "" {
		opts.Auth = &http.BasicAuth{
			Username: ds.Username,
			Password: ds.Password,
		}
	}

	_, err := git.PlainCloneContext(ctx, cleanDir, false, opts)
	return err
}
