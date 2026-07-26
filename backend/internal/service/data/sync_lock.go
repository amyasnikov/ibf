package data

import (
	"context"

	domainjob "github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/service/joblock"
)

func (s *GitSyncService) releaseDataSourceLock(ctx context.Context, dataSourceID int64) {
	jobID := domainjob.JobIDFromContext(ctx)
	if jobID == nil {
		return
	}
	_ = s.withUoWTX(ctx, func(db DataFileUoW) error {
		return joblock.Release(ctx, db.DataSourceRepo(), dataSourceID, *jobID)
	})
}

func (s *GitSyncService) assertDataSourceJobLock(
	ctx context.Context,
	uow DataFileUoW,
	dataSourceID int64,
) error {
	jobID := domainjob.JobIDFromContext(ctx)
	if jobID == nil {
		return nil
	}
	ds, err := uow.DataSourceRepo().GetByID(ctx, dataSourceID)
	if err != nil {
		return err
	}
	return joblock.AssertOwned(joblock.LockedByJobIDPtr(ds.GetLink("LockedBy")), *jobID)
}
