package provider

import (
	"context"

	domainjob "github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/service/joblock"
)

func (s *ProviderTypeSchemaSyncService) releaseProviderTypeLock(
	ctx context.Context,
	providerTypeID int64,
) {
	jobID := domainjob.JobIDFromContext(ctx)
	if jobID == nil {
		return
	}
	_ = s.withUoWTX(ctx, func(uow ProviderTypeUoW) error {
		return joblock.Release(ctx, uow.ProviderTypeRepo(), providerTypeID, *jobID)
	})
}

func (s *ProviderTypeSchemaSyncService) assertProviderTypeJobLock(
	ctx context.Context,
	uow ProviderTypeUoW,
	providerTypeID int64,
) error {
	jobID := domainjob.JobIDFromContext(ctx)
	if jobID == nil {
		return nil
	}
	item, err := uow.ProviderTypeRepo().GetByID(ctx, providerTypeID)
	if err != nil {
		return err
	}
	return joblock.AssertOwned(joblock.LockedByJobIDPtr(item.GetLink("LockedBy")), *jobID)
}
