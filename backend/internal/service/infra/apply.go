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
	"github.com/amyasnikov/iacinator/internal/service/joblock"
)

type ApplyService struct {
	withUoWTX   withInfraTenantUoW
	withUoW     withInfraTenantUoW
	withAdapter portsiac.WithIaCAdapter
}

func NewApplyService(
	withUoW withInfraTenantUoW,
	withUoWTX withInfraTenantUoW,
	withAdapter portsiac.WithIaCAdapter,
) *ApplyService {
	return &ApplyService{
		withUoW:     withUoW,
		withUoWTX:   withUoWTX,
		withAdapter: withAdapter,
	}
}

func (s *ApplyService) Apply(ctx context.Context, tenantID int64, blockIDs []int64) error {
	return s.withOwnedTenant(
		ctx,
		tenantID,
		func(tenant domaininfra.FullInfraTenant) error {
			err := s.withAdapter(
				tenant.Infra,
				func(adapter portsiac.IaCAdapter) error {
					return adapter.Apply(ctx, &tenant, blockIDs)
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

func (s *ApplyService) CalcDiff(ctx context.Context, tenantID int64, blockIDs []int64) (err error) {
	return s.withOwnedTenant(
		ctx,
		tenantID,
		func(tenant domaininfra.FullInfraTenant) error {
			var diff portsiac.Diff
			err := s.withAdapter(
				tenant.Infra,
				func(adapter portsiac.IaCAdapter) error {
					var err error
					diff, err = adapter.GetDiff(ctx, &tenant, blockIDs)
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

func (s *ApplyService) withOwnedTenant(
	ctx context.Context,
	tenantID int64,
	fn func(domaininfra.FullInfraTenant) error,
) (err error) {
	jobID := domainjob.JobIDFromContext(ctx)
	if jobID == 0 {
		return joblock.ErrLockNotOwned
	}
	defer func() {
		releaseErr := s.withUoWTX(ctx, func(uow InfraTenantUoW) error {
			return joblock.Release(
				ctx,
				joblock.InfraTenantLocker(uow.InfraTenantRepo()),
				tenantID,
				jobID,
			)
		})
		if err == nil {
			err = releaseErr
		}
	}()

	var tenant domaininfra.FullInfraTenant
	loadErr := s.withUoW(ctx, func(uow InfraTenantUoW) error {
		got, getErr := uow.InfraTenantRepo().GetFullByID(ctx, tenantID)
		if getErr != nil {
			return getErr
		}
		if got.LockedByJob.IsEmpty() {
			return joblock.ErrLockNotOwned
		}
		if assertErr := joblock.AssertOwned(&got.LockedByJob.ID, jobID); assertErr != nil {
			return assertErr
		}
		tenant = got
		return nil
	})
	if loadErr != nil {
		return loadErr
	}
	return fn(tenant)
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
