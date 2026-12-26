package data

import (
	"context"

	"github.com/amyasnikov/ibf/internal/domain/datasource"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	portslogger "github.com/amyasnikov/ibf/internal/ports/logger"
	"github.com/amyasnikov/ibf/internal/ports/repository"
)

type RESTSyncService struct {
	fetcher   restFetcher
	batchSize int
}

func NewRESTSyncService(batchSize int) *RESTSyncService {
	if batchSize <= 0 {
		batchSize = 1
	}
	return &RESTSyncService{fetcher: HTTPRESTFetcher{}, batchSize: batchSize}
}

func (s *RESTSyncService) sync(
	ctx context.Context,
	logger portslogger.Logger,
	source datasource.GenericDataSource,
	db DataFileUoW,
) error {
	restSource, err := source.AsRESTDataSource()
	if err != nil {
		return err
	}
	files, err := s.fetcher.Fetch(ctx, &restSource)
	if err != nil {
		return err
	}
	repo := db.DataFileRepo()
	list, err := repo.GetList(ctx, repository.WithDataSourceID(source.ID))
	if err != nil {
		return err
	}
	created, updated, deleted := reconcileRESTFiles(meta.NoMeta(list.Items), files)
	if err := s.createRESTFiles(ctx, repo, source.ID, created); err != nil {
		return err
	}
	if err := s.updateRESTFiles(ctx, repo, updated); err != nil {
		return err
	}
	if err := repo.BulkDelete(ctx, deleted); err != nil {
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

func reconcileRESTFiles(
	existing []datasource.DataFile,
	fetched []datasource.DataFile,
) (created, updated []datasource.DataFile, deleted []int64) {
	existingByPath := make(map[string]datasource.DataFile, len(existing))
	for _, file := range existing {
		existingByPath[file.Path] = file
	}
	fetchedPaths := make(map[string]struct{}, len(fetched))
	for _, file := range fetched {
		fetchedPaths[file.Path] = struct{}{}
		current, exists := existingByPath[file.Path]
		if !exists {
			created = append(created, file)
			continue
		}
		if current.Checksum != file.Checksum {
			file.ID = current.ID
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

func (s *RESTSyncService) createRESTFiles(
	ctx context.Context,
	repo repository.DataFileRepository,
	dataSourceID int64,
	files []datasource.DataFile,
) error {
	for start := 0; start < len(files); start += s.batchSize {
		end := min(start+s.batchSize, len(files))
		if err := repo.BulkCreate(ctx, dataSourceID, files[start:end]); err != nil {
			return err
		}
	}
	return nil
}

func (s *RESTSyncService) updateRESTFiles(
	ctx context.Context,
	repo repository.DataFileRepository,
	files []datasource.DataFile,
) error {
	for start := 0; start < len(files); start += s.batchSize {
		end := min(start+s.batchSize, len(files))
		if err := repo.BulkUpdate(ctx, files[start:end]); err != nil {
			return err
		}
	}
	return nil
}
