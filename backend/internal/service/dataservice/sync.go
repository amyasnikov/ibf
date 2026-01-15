package dataservice

import (
	"context"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

type GitSyncService struct {
	db                 UoW
	TmpDir             string
	CLoner             GitCloner
	BatchSize          int
}

func (s *GitSyncService) Sync(ctx context.Context, ds *datasource.GitDataSource) error {
	dataFileRepo := s.db.DataFileRepo()
	cloneDir := filepath.Join(s.TmpDir, ds.Name)
	if err := s.CLoner.CloneTo(ctx, ds, cloneDir); err != nil {
		return err
	}
	filesWithMeta, err := dataFileRepo.GetBriefByDataSourceID(ctx, ds.ID)
	if err != nil {
		return err
	}
	fileMap := filemap(meta.NoMeta(filesWithMeta), cloneDir)
	newFiles := []string{}
	filesToUpdate := []datasource.DataFile{}
	filesToDelete := []int64{}
	err = filepath.WalkDir(cloneDir, func(path string, d fs.DirEntry, err error) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if d.IsDir() && d.Name() == ".git" {
			return filepath.SkipDir
		}
		if d.IsDir() {
			return nil
		}
		shouldInclude := ds.ShouldInclude(path)
		f, fileExists := fileMap[path]
		delete(fileMap, path)
		if !fileExists && shouldInclude {
			newFiles = append(newFiles, path)
			return nil
		} else if fileExists && !shouldInclude {
			filesToDelete = append(filesToDelete, f.ID)
			return nil
		} else if !fileExists && !shouldInclude {
			return nil
		}
		changed, err := f.HasChanged(cloneDir)
		if err != nil {
			return err
		}
		if changed {
			filesToUpdate = append(filesToUpdate, f)
		}
		return nil
	})
	if err != nil {
		return err
	}
	for _, f := range fileMap {
		filesToDelete = append(filesToDelete, f.ID)
	}
	if err := s.db.Begin(ctx); err != nil {
		return err
	}
	if err := s.updateDB(ctx, cloneDir, newFiles, filesToUpdate, filesToDelete, dataFileRepo); err != nil {
		s.db.Rollback(ctx)
		return err
	}
	if err := s.db.Commit(ctx); err != nil {
		return err
	}
	return nil
}

func (s *GitSyncService) createFiles(ctx context.Context, cloneDir string, newFiles []string, repo DataFileRWRepository) error {
	datafiles := make([]datasource.DataFile, 0, s.BatchSize)
	for _, f := range newFiles {
		df := datasource.DataFile{
			Path: strings.TrimPrefix(f, cloneDir),
		}
		if err := df.ReadFrom(cloneDir); err != nil {
			return err
		}
		datafiles = append(datafiles, df)
		if len(datafiles) >= s.BatchSize {
			if err := repo.BulkCreate(ctx, datafiles); err != nil {
				return err
			}
			datafiles = make([]datasource.DataFile, 0, s.BatchSize)
		}
	}
	if len(datafiles) > 0 {
		return repo.BulkCreate(ctx, datafiles)
	}
	return nil
}

func (s *GitSyncService) updateFiles(ctx context.Context, cloneDir string, filesToUpdate []datasource.DataFile, repo DataFileRWRepository) error {
	for i, f := range filesToUpdate {
		if err := f.ReadFrom(cloneDir); err != nil {
			return err
		}
		if s.BatchSize == 1 || i%s.BatchSize == s.BatchSize-1 {
			if err := repo.BulkUpdate(ctx, filesToUpdate[i-s.BatchSize+1:i+1]); err != nil {
				return err
			}
		}
	}
	leftoverCount := len(filesToUpdate) % s.BatchSize
	if leftoverCount > 0 {
		if err := repo.BulkUpdate(ctx, filesToUpdate[len(filesToUpdate)-leftoverCount:]); err != nil {
			return err
		}
	}
	return nil
}

func (s *GitSyncService) updateDB(ctx context.Context, cloneDir string, newFiles []string, filesToUpdate []datasource.DataFile, filesToDelete []int64, repo DataFileRWRepository) error {
	if err := s.createFiles(ctx, cloneDir, newFiles, repo); err != nil {
		return err
	}
	if err := s.updateFiles(ctx, cloneDir, filesToUpdate, repo); err != nil {
		return err
	}
	if err := repo.BulkDelete(ctx, filesToDelete); err != nil {
		return err
	}
	return nil
}
