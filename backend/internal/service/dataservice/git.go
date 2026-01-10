package dataservice

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"

	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/transport/http"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
)

// GoGitCloner is a GitCloner implementation based on go-git.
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
