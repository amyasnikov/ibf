package data

import (
	"context"
	"io/fs"

	"os"
	"path/filepath"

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
func (s *WritedownService) WriteDown(ctx context.Context, ds *datasource.LocalDataSource) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	filesWithMeta, err := s.DataFileRepository.GetList(ctx, repository.WithDataSourceID(ds.ID))
	if err != nil {
		return err
	}
	dir := filepath.Join(s.FileDir, ds.Name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	fileMap := filemap(meta.NoMeta(filesWithMeta), dir)
	ds.LocalPath = dir
	if err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if file, ok := fileMap[path]; ok {
			delete(fileMap, path)
			if hasChanged, err := file.HasChanged(dir); err != nil {
				return err
			} else if hasChanged {
				if err := s.DataFileRepository.FillContents(ctx, &file); err != nil {
					return err
				}
				return file.WriteDown(dir)
			}
		} else {
			return os.Remove(path)
		}
		return nil
	}); err != nil {
		return err
	}
	for _, file := range fileMap {
		if err := s.DataFileRepository.FillContents(ctx, &file); err != nil {
			return err
		}
		if err := file.WriteDown(dir); err != nil {
			return err
		}
	}
	return nil
}

func (s *WritedownService) Delete(datasourceName string) error {
	dir := filepath.Join(s.FileDir, datasourceName)
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	return nil
}
