package infra

import (
	"context"
	"errors"
	"slices"

	mapset "github.com/deckarep/golang-set/v2"

	domainblock "github.com/amyasnikov/infrabuf/internal/domain/block"
	domaininfra "github.com/amyasnikov/infrabuf/internal/domain/infra"
	domainjob "github.com/amyasnikov/infrabuf/internal/domain/job"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	portsiac "github.com/amyasnikov/infrabuf/internal/ports/iac"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/internal/service/joblock"
	"github.com/amyasnikov/infrabuf/internal/utils"
)

type ApplyService struct {
	withUoWTX   withInfraScopeUoW
	withUoW     withInfraScopeUoW
	withAdapter portsiac.WithIaCAdapter
}

func NewApplyService(
	withUoW withInfraScopeUoW,
	withUoWTX withInfraScopeUoW,
	withAdapter portsiac.WithIaCAdapter,
) *ApplyService {
	return &ApplyService{
		withUoW:     withUoW,
		withUoWTX:   withUoWTX,
		withAdapter: withAdapter,
	}
}

func (s *ApplyService) ApplyPlanned(
	ctx context.Context,
	scopeID int64,
	blockIDs []int64,
	digest []byte,
) error {
	return s.withOwnedScope(
		ctx,
		scopeID,
		func(scope domaininfra.FullInfraScope) error {
			if err := s.reserveStateProviders(ctx, &scope); err != nil {
				return err
			}
			var outputs portsiac.BlockOutputs
			err := s.withAdapter(
				scope.Infra,
				func(adapter portsiac.IaCAdapter) (e error) {
					outputs, e = adapter.ApplyVerified(ctx, &scope, blockIDs, digest)
					return e
				},
			)
			if err != nil {
				// persisted even when the state is unchanged, to release the reserved providers
				return errors.Join(err, s.persistState(ctx, scope))
			}
			if err := s.persistApplied(ctx, scope, outputs); err != nil {
				return err
			}
			_, err = s.refreshDiff(ctx, scope, nil)
			return err
		},
	)
}

func (s *ApplyService) CalcDiff(ctx context.Context, scopeID int64, blockIDs []int64) (DiffResult, error) {
	var diff portsiac.Diff
	err := s.withOwnedScope(
		ctx,
		scopeID,
		func(scope domaininfra.FullInfraScope) (e error) {
			diff, e = s.refreshDiff(ctx, scope, blockIDs)
			return e
		},
	)
	if err != nil {
		return DiffResult{}, err
	}
	dirtyBlocks := diff.DirtyBlocks.ToSlice()
	slices.Sort(dirtyBlocks)
	return DiffResult{
		Format:        diff.Format,
		HasDiff:       diff.HasDiff,
		Text:          diff.Text,
		Digest:        diff.Digest,
		DirtyBlockIDs: dirtyBlocks,
	}, nil
}

func (s *ApplyService) CalcImport(
	ctx context.Context,
	scopeID int64,
	blockIDs []int64,
) (CalcImportResult, error) {
	var output CalcImportResult
	err := s.withOwnedScope(ctx, scopeID, func(scope domaininfra.FullInfraScope) error {
		if err := validateCalcImportBlocks(scope, blockIDs); err != nil {
			return err
		}
		return s.withAdapter(scope.Infra, func(adapter portsiac.IaCAdapter) error {
			resources, err := adapter.GetImportResources(ctx, &scope, blockIDs)
			if err != nil {
				return err
			}
			output.Resources = resources
			return nil
		})
	})
	return output, err
}

func (s *ApplyService) DoImport(
	ctx context.Context,
	scopeID int64,
	resources []ImportResource,
) (DoImportResult, error) {
	var output DoImportResult
	err := s.withOwnedScope(ctx, scopeID, func(scope domaininfra.FullInfraScope) error {
		if err := s.reserveStateProviders(ctx, &scope); err != nil {
			return err
		}
		imports := utils.ConvertSlice(resources, func(r ImportResource) (portsiac.ImportResource, bool) {
			return portsiac.ImportResource{Name: r.Name, ID: r.ID}, true
		})
		var results []portsiac.ImportResult
		adapterErr := s.withAdapter(scope.Infra, func(adapter portsiac.IaCAdapter) error {
			var err error
			results, err = adapter.Import(ctx, &scope, imports)
			return err
		})
		output.Results = make([]ImportResult, len(results))
		for i, result := range results {
			status := ImportResultStatusCompleted
			if result.Err != nil {
				status = ImportResultStatusFailed
			}
			output.Results[i] = ImportResult{
				Resource: result.Resource,
				Status:   status,
				Output:   result.Output,
			}
		}
		return errors.Join(adapterErr, s.persistState(ctx, scope))
	})
	return output, err
}

func (s *ApplyService) refreshDiff(
	ctx context.Context,
	scope domaininfra.FullInfraScope,
	blockIDs []int64,
) (portsiac.Diff, error) {
	var diff portsiac.Diff
	if err := s.withAdapter(scope.Infra, func(adapter portsiac.IaCAdapter) error {
		var err error
		diff, err = adapter.GetDiff(ctx, &scope, blockIDs)
		return err
	}); err != nil {
		return portsiac.Diff{}, err
	}

	err := s.withUoWTX(ctx, func(uow InfraScopeUoW) error {
		if err := saveState(ctx, uow, scope); err != nil {
			return err
		}
		if err := s.updateBlockStatusesFromDiff(ctx, uow, scope, diff.DirtyBlocks, blockIDs); err != nil {
			return err
		}
		return nil
	})
	return diff, err
}

func (s *ApplyService) persistState(ctx context.Context, scope domaininfra.FullInfraScope) error {
	return s.withUoWTX(ctx, func(uow InfraScopeUoW) error {
		return saveState(ctx, uow, scope)
	})
}

// reserveStateProviders records the providers a run may add to the state before the run starts, so they cannot be
// deleted while terraform creates resources with them. A provider deleted before the reservation fails the run.
func (s *ApplyService) reserveStateProviders(ctx context.Context, scope *domaininfra.FullInfraScope) error {
	ids := append(slices.Clone(scope.StateProviderIDs), scope.ConfigProviderIDs()...)
	slices.Sort(ids)
	scope.StateProviderIDs = slices.Compact(ids)
	return s.withUoWTX(ctx, func(uow InfraScopeUoW) error {
		return uow.InfraScopeRepo().SetStateProviders(ctx, scope.ID, scope.StateProviderIDs)
	})
}

// saveState persists the scope state together with the providers recorded in it.
func saveState(ctx context.Context, uow InfraScopeUoW, scope domaininfra.FullInfraScope) error {
	if err := uow.InfraScopeRepo().Update(ctx, scope.InfraScope, repository.InfraScopeFieldState); err != nil {
		return err
	}
	return uow.InfraScopeRepo().SetStateProviders(ctx, scope.ID, scope.StateProviderIDs)
}

// persistApplied saves the state and the applied blocks' outputs together.
func (s *ApplyService) persistApplied(
	ctx context.Context,
	scope domaininfra.FullInfraScope,
	outputs portsiac.BlockOutputs,
) error {
	blocks := make([]domainblock.Block, 0, len(outputs))
	for blockID, blockOutputs := range outputs {
		block, err := scope.ResolveBlock(blockID)
		if err != nil {
			return err
		}
		block.Outputs = blockOutputs
		blocks = append(blocks, block)
	}
	return s.withUoWTX(ctx, func(uow InfraScopeUoW) error {
		if err := saveState(ctx, uow, scope); err != nil {
			return err
		}
		return uow.BlockRepo().BulkUpdate(ctx, blocks, repository.BlockFieldOutputs)
	})
}

func (s *ApplyService) withOwnedScope(
	ctx context.Context,
	scopeID int64,
	fn func(domaininfra.FullInfraScope) error,
) (err error) {
	jobID := domainjob.JobIDFromContext(ctx)
	if jobID == 0 {
		return joblock.ErrLockNotOwned
	}
	defer func() {
		releaseErr := s.withUoWTX(ctx, func(uow InfraScopeUoW) error {
			return joblock.Release(
				ctx,
				joblock.InfraScopeLocker(uow.InfraScopeRepo()),
				scopeID,
				jobID,
			)
		})
		if err == nil {
			err = releaseErr
		}
	}()

	var scope domaininfra.FullInfraScope
	loadErr := s.withUoW(ctx, func(uow InfraScopeUoW) error {
		got, getErr := uow.InfraScopeRepo().GetFullByID(ctx, scopeID)
		if getErr != nil {
			return getErr
		}
		if assertErr := joblock.AssertOwned(got.LockedByJob, jobID); assertErr != nil {
			return assertErr
		}
		scope = got
		return nil
	})
	if loadErr != nil {
		return loadErr
	}
	return fn(scope)
}

func (s *ApplyService) updateBlockStatusesFromDiff(
	ctx context.Context,
	uow InfraScopeUoW,
	scope domaininfra.FullInfraScope,
	dirtyBlocks mapset.Set[int64],
	blockIDs []int64,
) error {
	if dirtyBlocks == nil {
		dirtyBlocks = mapset.NewSet[int64]()
	}
	scopedBlocks, err := scopedScopeBlocks(scope, blockIDs)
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
		case (block.Status == domainblock.BlockStatusNew || block.Status == domainblock.BlockStatusChanged) && !dirty:
			block.Status = domainblock.BlockStatusApplied
		default:
			continue
		}
		blocksToUpdate = append(blocksToUpdate, block)
	}
	return uow.BlockRepo().BulkUpdate(ctx, blocksToUpdate, repository.BlockFieldStatus)
}

func scopedScopeBlocks(scope domaininfra.FullInfraScope, blockIDs []int64) ([]domainblock.Block, error) {
	if blockIDs == nil {
		blocks := []domainblock.Block{}
		for block := range scope.GetBlocks() {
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
		block, err := scope.ResolveBlock(blockID)
		if err != nil {
			return nil, err
		}
		blocks = append(blocks, block)
	}
	return blocks, nil
}

func validateCalcImportBlocks(scope domaininfra.FullInfraScope, blockIDs []int64) error {
	if len(blockIDs) == 0 {
		return meta.NewEntityValErrorField("InfraScope", "block_ids", "must contain at least one block")
	}
	for _, blockID := range blockIDs {
		block, err := scope.ResolveBlock(blockID)
		if err != nil {
			return meta.NewEntityValErrorField("InfraScope", "block_ids", "must reference blocks in this scope")
		}
		if block.Status != domainblock.BlockStatusNew {
			return meta.NewEntityValErrorField("InfraScope", "block_ids", "must reference only new blocks")
		}
	}
	return nil
}
