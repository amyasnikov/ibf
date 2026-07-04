package infra

import (
	"context"
	"time"

	mapset "github.com/deckarep/golang-set/v2"

	domainblock "github.com/amyasnikov/iacinator/internal/domain/block"
	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	domainjob "github.com/amyasnikov/iacinator/internal/domain/job"
	portsiac "github.com/amyasnikov/iacinator/internal/ports/iac"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type ApplyService struct {
	withUoWTX   WithInfraTenantUoW
	withApplier WithIaCApplier
}

func NewApplyService(withUoWTX WithInfraTenantUoW, withApplier WithIaCApplier) *ApplyService {
	return &ApplyService{
		withUoWTX:   withUoWTX,
		withApplier: withApplier,
	}
}

func (s *ApplyService) Apply(ctx context.Context, tenantID, userID int64, blockIDs []int64) error {
	return s.withLockedTenant(
		ctx,
		tenantID,
		userID,
		domaininfra.TenantLockReasonApply,
		func(tenant domaininfra.FullInfraTenant) error {
			err := s.withApplier(
				ctx,
				tenant.Infra,
				func(applier portsiac.IaCTenantApplier) error {
					return applier.Apply(ctx, &tenant, blockIDs)
				},
			)
			if err != nil {
				return err
			}

			return s.withUoWTX(ctx, func(uow InfraTenantUoW) error {
				if err := uow.InfraTenantRepo().Update(
					ctx,
					nil,
					tenant.InfraTenant,
					repository.InfraTenantFieldState,
				); err != nil {
					return err
				}
				return s.updateBlockStatusesFromApply(ctx, uow, tenant, blockIDs)
			})
		},
	)
}

func (s *ApplyService) CalcDiff(ctx context.Context, tenantID, userID int64, blockIDs []int64) (err error) {
	return s.withLockedTenant(
		ctx,
		tenantID,
		userID,
		domaininfra.TenantLockReasonCalcDiff,
		func(tenant domaininfra.FullInfraTenant) error {
			var diff portsiac.Diff
			err := s.withApplier(
				ctx,
				tenant.Infra,
				func(applier portsiac.IaCTenantApplier) error {
					var err error
					diff, err = applier.GetDiff(ctx, &tenant, blockIDs)
					return err
				},
			)
			if err != nil {
				return err
			}

			return s.withUoWTX(ctx, func(uow InfraTenantUoW) error {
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
				return s.updateBlockStatusesFromDiff(ctx, uow, tenant, diff.DirtyBlocks, blockIDs)
			})
		},
	)
}

func (s *ApplyService) withLockedTenant(
	ctx context.Context,
	tenantID int64,
	userID int64,
	reason domaininfra.TenantLockReason,
	fn func(domaininfra.FullInfraTenant) error,
) (err error) {
	var (
		tenant       domaininfra.FullInfraTenant
		lockAcquired bool
	)
	err = s.withUoWTX(ctx, func(uow InfraTenantUoW) error {
		var jobIDPtr *int64
		if jobID, ok := domainjob.JobIDFromContext(ctx); ok {
			jobIDPtr = &jobID
		}
		lock := domaininfra.NewTenantLock(tenantID, userID, jobIDPtr, reason)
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
	return fn(tenant)
}

func (s *ApplyService) releaseTenantLock(ctx context.Context, tenantID int64) error {
	return s.withUoWTX(ctx, func(uow InfraTenantUoW) error {
		return uow.InfraTenantRepo().ReleaseTenantLock(ctx, tenantID)
	})
}

func (s *ApplyService) updateBlockStatusesFromDiff(
	ctx context.Context,
	uow InfraTenantUoW,
	tenant domaininfra.FullInfraTenant,
	dirtyBlocks mapset.Set[int64],
	blockIDs []int64,
) error {
	if dirtyBlocks == nil {
		dirtyBlocks = mapset.NewSet[int64]()
	}
	scopedBlocks, err := scopedTenantBlocks(tenant, blockIDs)
	if err != nil {
		return err
	}
	blocksToUpdate := []domainblock.Block{}
	for i := range scopedBlocks {
		block := scopedBlocks[i]
		dirty := dirtyBlocks.ContainsOne(scopedBlocks[i].ID)
		switch {
		case block.Status == domainblock.BlockStatusApplied && dirty:
			block.Status = domainblock.BlockStatusChanged
		case block.Status == domainblock.BlockStatusChanged && !dirty:
			block.Status = domainblock.BlockStatusApplied
		default:
			continue
		}
		blocksToUpdate = append(blocksToUpdate, block)
	}
	return uow.BlockRepo().BulkUpdate(ctx, blocksToUpdate, repository.BlockFieldStatus)
}

func (s *ApplyService) updateBlockStatusesFromApply(
	ctx context.Context,
	uow InfraTenantUoW,
	tenant domaininfra.FullInfraTenant,
	blockIDs []int64,
) error {
	scopedBlocks, err := scopedTenantBlocks(tenant, blockIDs)
	if err != nil {
		return err
	}
	blocksToUpdate := []domainblock.Block{}
	for i := range scopedBlocks {
		block := scopedBlocks[i]
		if block.Status == domainblock.BlockStatusApplied {
			continue
		}
		block.Status = domainblock.BlockStatusApplied
		blocksToUpdate = append(blocksToUpdate, block)
	}
	return uow.BlockRepo().BulkUpdate(ctx, blocksToUpdate, repository.BlockFieldStatus)
}

func scopedTenantBlocks(tenant domaininfra.FullInfraTenant, blockIDs []int64) ([]domainblock.Block, error) {
	if blockIDs == nil {
		blocks := []domainblock.Block{}
		for block := range tenant.GetBlocks() {
			blocks = append(blocks, block)
		}
		return blocks, nil
	}
	seen := mapset.NewSet[int64]()
	blocks := make([]domainblock.Block, 0, len(blockIDs))
	for _, blockID := range blockIDs {
		if !seen.Add(blockID) {
			continue
		}
		block, err := tenant.ResolveBlock(blockID)
		if err != nil {
			return nil, err
		}
		blocks = append(blocks, block)
	}
	return blocks, nil
}
