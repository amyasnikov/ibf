package data

import (
	"context"
	"fmt"

	"github.com/amyasnikov/ibf/internal/domain/datasource"
	domainjob "github.com/amyasnikov/ibf/internal/domain/job"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	portslogger "github.com/amyasnikov/ibf/internal/ports/logger"
	"github.com/amyasnikov/ibf/internal/ports/repository"
	"github.com/amyasnikov/ibf/internal/service/joblock"
)

type DataSourceSyncService struct {
	withUoWTX withDataFileUoW
	fetchers  map[datasource.DataSourceType]fileFetcher
	batchSize int
}

func NewDataSourceSyncService(withUoWTX withDataFileUoW, tmpDir string, batchSize int) *DataSourceSyncService {
	if batchSize <= 0 {
		batchSize = 1
	}
	return &DataSourceSyncService{
		withUoWTX: withUoWTX,
		fetchers: map[datasource.DataSourceType]fileFetcher{
			datasource.DataSourceTypeGit: gitFileFetcher{
				cloner: GoGitCloner{},
				tmpDir: tmpDir,
			},
			datasource.DataSourceTypeREST: restFileFetcher{fetcher: HTTPRESTFetcher{}},
		},
		batchSize: batchSize,
	}
}

func (s *DataSourceSyncService) Sync(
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
		source := dsMeta.Obj
		if source.IsLocal() {
			return meta.NewEntityValErrorGeneral("Data Source", "local data sources cannot be synced")
		}
		if err := joblock.AssertOwned(source.LockedByJob, jobID); err != nil {
			return err
		}
		fetcher, exists := s.fetchers[source.Type]
		if !exists {
			return fmt.Errorf("unsupported syncable data source type %q", source.Type)
		}
		return s.syncFiles(ctx, logger, source, fetcher, db)
	})
}

func (s *DataSourceSyncService) syncFiles(
	ctx context.Context,
	logger portslogger.Logger,
	source datasource.GenericDataSource,
	fetcher fileFetcher,
	db DataFileUoW,
) error {
	fetched, err := fetcher.Fetch(ctx, source)
	if err != nil {
		return err
	}
	repo := db.DataFileRepo()
	list, err := repo.GetList(ctx, repository.WithDataSourceID(source.ID))
	if err != nil {
		return err
	}
	created, updated, deleted := reconcileFiles(meta.NoMeta(list.Items), fetched)
	if err := s.updateDB(ctx, source.ID, created, updated, deleted, repo); err != nil {
		return err
	}
	logger.LogInfo(
		"Sync completed",
		"new_files", len(created),
		"updated_files", len(updated),
		"deleted_files", len(deleted),
	)
	return nil
}

type fetchedFile struct {
	id       int64
	path     string
	checksum string
	load     func(context.Context) (datasource.DataFile, error)
}

func reconcileFiles(
	existing []datasource.DataFile,
	fetched []fetchedFile,
) (created, updated []fetchedFile, deleted []int64) {
	existingByPath := make(map[string]datasource.DataFile, len(existing))
	for _, file := range existing {
		existingByPath[file.Path] = file
	}
	fetchedPaths := make(map[string]struct{}, len(fetched))
	for _, file := range fetched {
		fetchedPaths[file.path] = struct{}{}
		current, exists := existingByPath[file.path]
		if !exists {
			created = append(created, file)
			continue
		}
		if current.Checksum != file.checksum {
			file.id = current.ID
			updated = append(updated, file)
		}
	}
	for _, file := range existing {
		if _, exists := fetchedPaths[file.Path]; !exists {
			deleted = append(deleted, file.ID)
		}
	}
	return created, updated, deleted
}

func (s *DataSourceSyncService) updateDB(
	ctx context.Context,
	datasourceId int64,
	created []fetchedFile,
	updated []fetchedFile,
	deleted []int64,
	repo repository.DataFileRepository,
) error {
	if err := s.writeFiles(ctx, created, func(ctx context.Context, files []datasource.DataFile) error {
		return repo.BulkCreate(ctx, datasourceId, files)
	}); err != nil {
		return err
	}
	if err := s.writeFiles(ctx, updated, repo.BulkUpdate); err != nil {
		return err
	}
	return repo.BulkDelete(ctx, deleted)
}

func (s *DataSourceSyncService) writeFiles(
	ctx context.Context,
	fetched []fetchedFile,
	write func(context.Context, []datasource.DataFile) error,
) error {
	for start := 0; start < len(fetched); start += s.batchSize {
		end := min(start+s.batchSize, len(fetched))
		files := make([]datasource.DataFile, 0, end-start)
		for _, fetchedFile := range fetched[start:end] {
			if err := ctx.Err(); err != nil {
				return err
			}
			file, err := fetchedFile.load(ctx)
			if err != nil {
				return err
			}
			file.ID = fetchedFile.id
			files = append(files, file)
		}
		if err := write(ctx, files); err != nil {
			return err
		}
	}
	return nil
}
