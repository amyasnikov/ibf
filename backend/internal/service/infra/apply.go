package infra

import (
	"context"
	"time"

	domainblock "github.com/amyasnikov/iacinator/internal/domain/block"
	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	portsiac "github.com/amyasnikov/iacinator/internal/ports/iac"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type ApplyService struct {
	withUoWTX   WithInfraTenantUoW
	withApplier withIaCApplier
}

func (s *ApplyService) CalcDiff(ctx context.Context, userID, tenantID int64, blockIDs []int64) (err error) {
	var (
		tenant       domaininfra.FullInfraTenant
		lockAcquired bool
	)
	err = s.withUoWTX(ctx, func(uow InfraTenantUoW) error {
		now := time.Now().UTC()
		lock := domaininfra.TenantLock{
			TenantID:       tenantID,
			LockedByUserID: userID,
			Reason:         domaininfra.TenantLockReasonCalcDiff,
			CreatedAt:      now,
			ExpiresAt:      now.Add(domaininfra.DefaultTenantLockTTL),
		}
		if err := uow.InfraTenantRepo().AcquireTenantLock(ctx, lock); err != nil {
			return err
		}
		lockAcquired = true

		var err error
		tenant, err = uow.InfraTenantRepo().GetFullByID(ctx, tenantID)
		return err
	})
	if lockAcquired {
		defer func() {
			if err == nil {
				err = s.releaseTenantLock(ctx, tenantID)
				return
			}
			_ = s.releaseTenantLock(ctx, tenantID)
		}()
	}
	if err != nil {
		return err
	}

	var diff portsiac.Diff
	err = s.withApplier(ctx, portsiac.AdapterType(tenant.Infra.Type), func(applier portsiac.IaCTenantApplier) error {
		var err error
		diff, err = applier.GetDiff(ctx, &tenant, blockIDs)
		return err
	})
	if err != nil {
		return err
	}

	err = s.withUoWTX(ctx, func(uow InfraTenantUoW) error {
		now := time.Now().UTC()
		tenant.LastDiff = diff.Text
		tenant.LastDiffAt = &now
		if err := uow.InfraTenantRepo().Update(
			ctx,
			nil,
			tenant.InfraTenant,
			repository.InfraTenantFieldState,
			repository.InfraTenantFieldLastDiff,
			repository.InfraTenantFieldLastDiffAt,
		); err != nil {
			return err
		}
		return s.markDirtyAppliedBlocksChanged(ctx, uow, tenant, diff.DirtyBlocks)
	})
	return err
}

func (s *ApplyService) releaseTenantLock(ctx context.Context, tenantID int64) error {
	return s.withUoWTX(ctx, func(uow InfraTenantUoW) error {
		return uow.InfraTenantRepo().ReleaseTenantLock(ctx, tenantID)
	})
}

func (s *ApplyService) markDirtyAppliedBlocksChanged(
	ctx context.Context,
	uow InfraTenantUoW,
	tenant domaininfra.FullInfraTenant,
	blockIDs []int64,
) error {
	blocks := make([]domainblock.Block, 0, len(blockIDs))
	for _, blockID := range blockIDs {
		blk, err := tenant.ResolveBlock(blockID)
		if err != nil {
			return err
		}
		if blk.Status != domainblock.BlockStatusApplied {
			continue
		}
		blk.Status = domainblock.BlockStatusChanged
		blocks = append(blocks, blk)
	}
	return uow.BlockRepo().BulkUpdate(ctx, blocks, repository.BlockFieldStatus)
}
