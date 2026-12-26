package data

import (
	"context"
	"fmt"
	"io/fs"
	"path/filepath"

	"github.com/amyasnikov/ibf/internal/domain/datasource"
	domainjob "github.com/amyasnikov/ibf/internal/domain/job"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	portslogger "github.com/amyasnikov/ibf/internal/ports/logger"
	"github.com/amyasnikov/ibf/internal/ports/repository"
	"github.com/amyasnikov/ibf/internal/service/joblock"
)

type SyncService struct {
	withUoWTX withDataFileUoW
	tmpDir    string
	cloner    gitCloner
	rest      *RESTSyncService
	batchSize int
}

type GitSyncService = SyncService

func NewSyncService(withUoWTX withDataFileUoW, tmpDir string, batchSize int) *SyncService {
	return &SyncService{
		withUoWTX: withUoWTX,
		tmpDir:    tmpDir,
		batchSize: batchSize,
		cloner:    GoGitCloner{},
		rest:      NewRESTSyncService(batchSize),
	}
}

func NewGitSyncService(withUoWTX withDataFileUoW, tmpDir string, batchSize int) *SyncService {
	return NewSyncService(withUoWTX, tmpDir, batchSize)
}

func (s *SyncService) Sync(
	ctx context.Context,
	logger portslogger.Logger,
	datasourceId int64,
) error {
	jobID := domainjob.JobIDFromContext(ctx)
	if jobID == 0 {
		return joblock.ErrLockNotOwned
	}
	return s.withUoWTX(ctx, func(db DataFileUoW) error {
		dsMeta, err := db.DataSourceRepo().GetByID(ctx, datasourceId)
		if err != nil {
			return err
		}
		lockedByJob := dsMeta.Obj.LockedByJob
		if dsMeta.Obj.IsLocal() {
			return meta.NewEntityValErrorGeneral("Data Source", "local data sources cannot be synced")
		}
		if err := joblock.AssertOwned(lockedByJob, jobID); err != nil {
			return err
		}
		switch dsMeta.Obj.Type {
		case datasource.DataSourceTypeGit:
			return s.syncGit(ctx, logger, dsMeta.Obj, db)
		case datasource.DataSourceTypeREST:
			return s.rest.sync(ctx, logger, dsMeta.Obj, db)
		default:
			return fmt.Errorf("unsupported syncable data source type %q", dsMeta.Obj.Type)
		}
	})
}

func (s *SyncService) syncGit(
	ctx context.Context,
	logger portslogger.Logger,
	ds datasource.GenericDataSource,
	db DataFileUoW,
) error {
	gitDS, err := ds.AsGitDataSource()
	if err != nil {
		return err
	}
	dataFileRepo := db.DataFileRepo()
	cloneDir := filepath.Join(s.tmpDir, gitDS.Name)
	if err := s.cloner.CloneTo(ctx, &gitDS, cloneDir); err != nil {
		return err
	}
	list, err := dataFileRepo.GetList(ctx, repository.WithDataSourceID(gitDS.ID))
	if err != nil {
		return err
	}
	fileMap := filemap(meta.NoMeta(list.Items), "")
	newFiles := []string{}
	filesToUpdate := []datasource.DataFile{}
	filesToDelete := []int64{}
	err = filepath.WalkDir(cloneDir, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if d.IsDir() && d.Name() == ".git" {
			return filepath.SkipDir
		}
		if d.IsDir() {
			return nil
		}
		relPath, err := filepath.Rel(cloneDir, path)
		if err != nil {
			return err
		}
		shouldInclude := gitDS.ShouldInclude(relPath)
		f, fileExists := fileMap[relPath]
		delete(fileMap, relPath)
		if !fileExists && shouldInclude {
			newFiles = append(newFiles, relPath)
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
		return fmt.Errorf("failed to walk clone dir: %w", err)
	}
	for _, f := range fileMap {
		filesToDelete = append(filesToDelete, f.ID)
	}
	if err := s.updateDB(
		ctx,
		gitDS.ID,
		cloneDir,
		newFiles,
		filesToUpdate,
		filesToDelete,
		dataFileRepo,
	); err != nil {
		return err
	}
	logger.LogInfo(
		"Sync completed",
		"new_files", len(newFiles),
		"updated_files", len(filesToUpdate),
		"deleted_files", len(filesToDelete),
	)
	return nil
}

func (s *SyncService) createFiles(
	ctx context.Context,
	datasourceId int64,
	cloneDir string,
	newFiles []string,
	repo repository.DataFileRepository,
) error {
	datafiles := make([]datasource.DataFile, 0, s.batchSize)
	for _, f := range newFiles {
		df := datasource.DataFile{
			Path: f,
		}
		if err := df.ReadFrom(cloneDir); err != nil {
			return err
		}
		datafiles = append(datafiles, df)
		if len(datafiles) >= s.batchSize {
			if err := repo.BulkCreate(ctx, datasourceId, datafiles); err != nil {
				return err
			}
			datafiles = make([]datasource.DataFile, 0, s.batchSize)
		}
	}
	if len(datafiles) > 0 {
		return repo.BulkCreate(ctx, datasourceId, datafiles)
	}
	return nil
}

func (s *SyncService) updateFiles(
	ctx context.Context,
	cloneDir string,
	filesToUpdate []datasource.DataFile,
	repo repository.DataFileRepository,
) error {
	for i := range filesToUpdate {
		if err := filesToUpdate[i].ReadFrom(cloneDir); err != nil {
			return err
		}
		if s.batchSize == 1 || i%s.batchSize == s.batchSize-1 {
			if err := repo.BulkUpdate(ctx, filesToUpdate[i-s.batchSize+1:i+1]); err != nil {
				return err
			}
		}
	}
	leftoverCount := len(filesToUpdate) % s.batchSize
	if leftoverCount > 0 {
		if err := repo.BulkUpdate(
			ctx,
			filesToUpdate[len(filesToUpdate)-leftoverCount:],
		); err != nil {
			return err
		}
	}
	return nil
}

func (s *SyncService) updateDB(
	ctx context.Context,
	datasourceId int64,
	cloneDir string,
	newFiles []string,
	filesToUpdate []datasource.DataFile,
	filesToDelete []int64,
	repo repository.DataFileRepository,
) error {
	if err := s.createFiles(ctx, datasourceId, cloneDir, newFiles, repo); err != nil {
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
