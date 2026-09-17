package data

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type WritedownService struct {
	DataFileRepository repository.DataFileRepository
	FileDir            string
}

// write down the data source to the file system
// already present files are not overwritten
func (s *WritedownService) WriteDown(ctx context.Context, ds datasource.GenericDataSource) (string, error) {
	return s.writeDown(ctx, ds, ".")
}

func (s *WritedownService) WriteDownPartial(
	ctx context.Context,
	ds datasource.GenericDataSource,
	folder string,
) (string, error) {
	return s.writeDown(ctx, ds, folder)
}

func (s *WritedownService) writeDown(
	ctx context.Context,
	ds datasource.GenericDataSource,
	folder string,
) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	folder = filepath.Clean(folder)
	if !filepath.IsLocal(folder) {
		return "", fmt.Errorf("folder %q must stay within the data source", folder)
	}

	opts := []repository.QueryOption{repository.WithDataSourceID(ds.ID)}
	prefix := ""
	if folder != "." {
		prefix = folder + string(filepath.Separator)
		opts = append(opts, repository.WithFilePrefix(prefix))
	}
	list, err := s.DataFileRepository.GetList(ctx, opts...)
	if err != nil {
		return "", err
	}
	files := meta.NoMeta(list.Items)
	dir, err := s.dataSourceDir(ds)
	if err != nil {
		return "", err
	}
	walkDir := filepath.Join(dir, folder)
	if err := os.MkdirAll(walkDir, 0o755); err != nil {
		return "", err
	}
	fileMap := filemap(files, dir)
	dirs, err := s.reconcileExistingFiles(ctx, fileMap, dir, walkDir)
	if err != nil {
		return "", err
	}
	if err := s.writeMissingFiles(ctx, fileMap, dir); err != nil {
		return "", err
	}
	if err := removeEmptyDirs(ctx, dirs); err != nil {
		return "", err
	}
	return walkDir, nil
}

func (s *WritedownService) reconcileExistingFiles(
	ctx context.Context,
	fileMap map[string]datasource.DataFile,
	dir string,
	walkDir string,
) ([]string, error) {
	var dirs []string
	err := filepath.WalkDir(walkDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if d.IsDir() {
			if path != walkDir {
				dirs = append(dirs, path)
			}
			return nil
		}
		file, ok := fileMap[path]
		if !ok {
			return os.Remove(path)
		}
		delete(fileMap, path)
		hasChanged, err := file.HasChanged(dir)
		if err != nil || !hasChanged {
			return err
		}
		if err := s.DataFileRepository.FillContents(ctx, &file); err != nil {
			return err
		}
		return file.WriteDown(dir)
	})
	return dirs, err
}

func (s *WritedownService) writeMissingFiles(
	ctx context.Context,
	fileMap map[string]datasource.DataFile,
	dir string,
) error {
	for _, file := range fileMap {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := s.DataFileRepository.FillContents(ctx, &file); err != nil {
			return err
		}
		if err := file.WriteDown(dir); err != nil {
			return err
		}
	}
	return nil
}

func removeEmptyDirs(ctx context.Context, dirs []string) error {
	for _, dir := range slices.Backward(dirs) {
		if err := ctx.Err(); err != nil {
			return err
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		if len(entries) == 0 {
			if err := os.Remove(dir); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *WritedownService) Delete(ds datasource.GenericDataSource) error {
	dir, err := s.dataSourceDir(ds)
	if err != nil {
		return err
	}
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	return nil
}

func (s *WritedownService) dataSourceDir(ds datasource.GenericDataSource) (string, error) {
	baseDir, err := filepath.Abs(s.FileDir)
	if err != nil {
		return "", err
	}
	return filepath.Join(baseDir, fmt.Sprintf("%d_%s", ds.ID, ds.Name)), nil
}
