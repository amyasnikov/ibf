package infra

import (
	"bytes"
	"context"
	"errors"
	"slices"

	mapset "github.com/deckarep/golang-set/v2"

	domainblock "github.com/amyasnikov/iacinator/internal/domain/block"
	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	domainjob "github.com/amyasnikov/iacinator/internal/domain/job"
	portsiac "github.com/amyasnikov/iacinator/internal/ports/iac"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service/joblock"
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
			stateBefore := bytes.Clone(scope.State)
			err := s.withAdapter(
				scope.Infra,
				func(adapter portsiac.IaCAdapter) error {
					return adapter.ApplyVerified(ctx, &scope, blockIDs, digest)
				},
			)
			if err != nil {
				if bytes.Equal(stateBefore, scope.State) {
					return err
				}
				return errors.Join(err, s.persistState(ctx, scope))
			}
			_, err = s.refreshDiff(ctx, scope, nil)
			if err != nil {
				// if refreshDiff fails (e.g. due to iac error), we at least try to save the state
				return errors.Join(err, s.persistState(ctx, scope))
			}
			return nil
		},
	)
}

func (s *ApplyService) CalcDiff(ctx context.Context, scopeID int64, blockIDs []int64) (DiffJobOutput, error) {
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
		return DiffJobOutput{}, err
	}
	dirtyBlocks := diff.DirtyBlocks.ToSlice()
	slices.Sort(dirtyBlocks)
	return DiffJobOutput{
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
) (CalcImportJobOutput, error) {
	var output CalcImportJobOutput
	err := s.withOwnedScope(ctx, scopeID, func(scope domaininfra.FullInfraScope) error {
		if err := validateCalcImportBlocks(scope, blockIDs); err != nil {
			return err
		}
		return s.withAdapter(scope.Infra, func(adapter portsiac.IaCAdapter) error {
			diff, err := adapter.GetDiff(ctx, &scope, blockIDs)
			if err != nil {
				return err
			}
			output.Resources = make([]ImportResourceName, len(diff.CreatedResourceNames))
			for i, name := range diff.CreatedResourceNames {
				output.Resources[i] = ImportResourceName{Name: name}
			}
			return nil
		})
	})
	return output, err
}

func (s *ApplyService) DoImport(
	ctx context.Context,
	scopeID int64,
	resources []ImportResource,
) (DoImportJobOutput, error) {
	var output DoImportJobOutput
	err := s.withOwnedScope(ctx, scopeID, func(scope domaininfra.FullInfraScope) error {
		stateBefore := bytes.Clone(scope.State)
		imports := make([]portsiac.ImportResource, len(resources))
		for i, resource := range resources {
			imports[i] = portsiac.ImportResource{Name: resource.Name, ID: resource.ID}
		}
		var results []portsiac.ImportResult
		adapterErr := s.withAdapter(scope.Infra, func(adapter portsiac.IaCAdapter) error {
			var err error
			results, err = adapter.Import(ctx, &scope, imports)
			return err
		})
		output.Results = make([]ImportJobResult, len(results))
		for i, result := range results {
			status := ImportResultStatusCompleted
			if result.Err != nil {
				status = ImportResultStatusFailed
			}
			output.Results[i] = ImportJobResult{
				Resource: result.Resource,
				Status:   status,
				Output:   result.Output,
			}
		}
		if bytes.Equal(stateBefore, scope.State) {
			return adapterErr
		}
		persistCtx := ctx
		if context.Cause(ctx) != nil {
			persistCtx = context.WithoutCancel(ctx)
		}
		return errors.Join(adapterErr, s.persistState(persistCtx, scope))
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
		if err := uow.InfraScopeRepo().Update(
			ctx,
			nil,
			scope.InfraScope,
			repository.InfraScopeFieldState,
		); err != nil {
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
		return uow.InfraScopeRepo().Update(
			ctx,
			nil,
			scope.InfraScope,
			repository.InfraScopeFieldState,
		)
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
