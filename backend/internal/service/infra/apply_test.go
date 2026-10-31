package infra

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"

	mapset "github.com/deckarep/golang-set/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainblock "github.com/amyasnikov/infrabuf/internal/domain/block"
	domaininfra "github.com/amyasnikov/infrabuf/internal/domain/infra"
	domainjob "github.com/amyasnikov/infrabuf/internal/domain/job"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	domainprovider "github.com/amyasnikov/infrabuf/internal/domain/provider"
	portsiac "github.com/amyasnikov/infrabuf/internal/ports/iac"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
)

const applyTestJobID int64 = 88

func applyTestContext() context.Context {
	return domainjob.ContextWithJobID(context.Background(), applyTestJobID)
}

func TestApplyServiceCalcDiffSavesDiffAndUpdatesBlockStatuses(t *testing.T) {
	t.Parallel()

	ctx := applyTestContext()
	scopeID := int64(30)
	fullScope := testFullInfraScope(scopeID, []domainblock.Block{
		{ID: 1, Status: domainblock.BlockStatusApplied},
		{ID: 2, Status: domainblock.BlockStatusNew},
		{ID: 3, Status: domainblock.BlockStatusChanged},
		{ID: 4, Status: domainblock.BlockStatusChanged},
		{ID: 5, Status: domainblock.BlockStatusApplied},
	})
	diff := portsiac.Diff{
		Format:      portsiac.DiffFormatTFPlan,
		HasDiff:     true,
		Text:        "plan: 1 to change",
		Digest:      []byte("digest"),
		DirtyBlocks: mapset.NewSet[int64](1, 2, 3),
	}
	var (
		clearedScope  int64
		clearedJobID  int64
		savedScope    domaininfra.InfraScope
		savedFields   []repository.InfraScopeField
		updatedBlocks []domainblock.Block
		updatedFields []repository.BlockField
		gotInfraType  domaininfra.InfraType
	)
	uow := fakeInfraScopeUoW{
		scopeRepo: fakeInfraScopeRepo{
			getFullByIDFunc: func(ctx context.Context, id int64) (domaininfra.FullInfraScope, error) {
				assert.Equal(t, scopeID, id)
				return fullScope, nil
			},
			updateFunc: func(
				ctx context.Context,
				scope domaininfra.InfraScope,
				fields ...repository.InfraScopeField,
			) error {
				savedScope = scope
				savedFields = fields
				return nil
			},
			clearLockedByJobIDFunc: func(ctx context.Context, id, jobID int64) (bool, error) {
				clearedScope = id
				clearedJobID = jobID
				return true, nil
			},
		},
		blockRepo: fakeScopeBlockRepo{
			bulkUpdateFunc: func(ctx context.Context, blocks []domainblock.Block, fields ...repository.BlockField) error {
				updatedBlocks = blocks
				updatedFields = fields
				return nil
			},
		},
	}
	svc := ApplyService{
		withUoW:   fakeWithInfraScopeUoW(uow, nil),
		withUoWTX: fakeWithInfraScopeUoW(uow, nil),
		withAdapter: func(infra domaininfra.Infra, fn func(portsiac.IaCAdapter) error) error {
			gotInfraType = infra.Type
			return fn(fakeIaCAdapter{diff: diff, state: json.RawMessage(`{"terraform_version":"1.0.0"}`)})
		},
	}

	output, err := svc.CalcDiff(ctx, scopeID, nil)

	require.NoError(t, err)
	assert.Equal(t, scopeID, clearedScope)
	assert.Equal(t, applyTestJobID, clearedJobID)
	assert.Equal(t, domaininfra.InfraTypeTerraform, gotInfraType)
	assert.JSONEq(t, `{"terraform_version":"1.0.0"}`, string(savedScope.State))
	assert.Equal(t, []repository.InfraScopeField{
		repository.InfraScopeFieldState,
	}, savedFields)
	require.Len(t, updatedBlocks, 2)
	gotStatuses := map[int64]domainblock.BlockStatus{}
	for _, block := range updatedBlocks {
		gotStatuses[block.ID] = block.Status
	}
	assert.Equal(t, map[int64]domainblock.BlockStatus{
		1: domainblock.BlockStatusChanged,
		4: domainblock.BlockStatusApplied,
	}, gotStatuses)
	assert.Equal(t, []repository.BlockField{repository.BlockFieldStatus}, updatedFields)
	assert.True(t, output.HasDiff)
	assert.Equal(t, portsiac.DiffFormatTFPlan, output.Format)
	assert.Equal(t, diff.Text, output.Text)
	assert.Equal(t, diff.Digest, output.Digest)
	assert.Equal(t, []int64{1, 2, 3}, output.DirtyBlockIDs)
	outputJSON, err := json.Marshal(output)
	require.NoError(t, err)
	assert.Contains(t, string(outputJSON), `"has_diff":true`)
	assert.Contains(t, string(outputJSON), `"format":"tf-plan"`)
}

func TestApplyServiceCalcDiffUpdatesOnlyTargetedBlockStatuses(t *testing.T) {
	t.Parallel()

	ctx := applyTestContext()
	scopeID := int64(30)
	fullScope := testFullInfraScope(scopeID, []domainblock.Block{
		{ID: 1, Status: domainblock.BlockStatusChanged},
		{ID: 2, Status: domainblock.BlockStatusChanged},
	})
	diff := portsiac.Diff{
		Text:        "No changes",
		DirtyBlocks: mapset.NewSet[int64](),
	}
	var updatedBlocks []domainblock.Block
	uow := fakeInfraScopeUoW{
		scopeRepo: fakeInfraScopeRepo{
			getFullByIDFunc: func(ctx context.Context, id int64) (domaininfra.FullInfraScope, error) {
				return fullScope, nil
			},
			updateFunc: func(
				ctx context.Context,
				scope domaininfra.InfraScope,
				fields ...repository.InfraScopeField,
			) error {
				return nil
			},
		},
		blockRepo: fakeScopeBlockRepo{
			bulkUpdateFunc: func(ctx context.Context, blocks []domainblock.Block, fields ...repository.BlockField) error {
				updatedBlocks = blocks
				return nil
			},
		},
	}
	svc := ApplyService{
		withUoW:   fakeWithInfraScopeUoW(uow, nil),
		withUoWTX: fakeWithInfraScopeUoW(uow, nil),
		withAdapter: func(_ domaininfra.Infra, fn func(portsiac.IaCAdapter) error) error {
			return fn(fakeIaCAdapter{diff: diff})
		},
	}

	_, err := svc.CalcDiff(ctx, scopeID, []int64{1})

	require.NoError(t, err)
	require.Len(t, updatedBlocks, 1)
	assert.Equal(t, int64(1), updatedBlocks[0].ID)
	assert.Equal(t, domainblock.BlockStatusApplied, updatedBlocks[0].Status)
}

func TestApplyServiceDoImportPersistsPartialStateAndMapsResults(t *testing.T) {
	t.Parallel()

	ctx := applyTestContext()
	scopeID := int64(30)
	fullScope := testFullInfraScope(scopeID, nil)
	fullScope.State = json.RawMessage(`{"serial":1}`)
	var savedState json.RawMessage
	uow := fakeInfraScopeUoW{
		scopeRepo: fakeInfraScopeRepo{
			getFullByIDFunc: func(context.Context, int64) (domaininfra.FullInfraScope, error) {
				return fullScope, nil
			},
			updateFunc: func(
				_ context.Context,
				scope domaininfra.InfraScope,
				_ ...repository.InfraScopeField,
			) error {
				savedState = scope.State
				return nil
			},
			clearLockedByJobIDFunc: func(context.Context, int64, int64) (bool, error) {
				return true, nil
			},
		},
	}
	failed := errors.New("not found")
	svc := ApplyService{
		withUoW:   fakeWithInfraScopeUoW(uow, nil),
		withUoWTX: fakeWithInfraScopeUoW(uow, nil),
		withAdapter: func(_ domaininfra.Infra, fn func(portsiac.IaCAdapter) error) error {
			return fn(fakeIaCAdapter{
				state: json.RawMessage(`{"serial":2}`),
				importResults: []portsiac.ImportResult{
					{Resource: "module.app.test_item.first", Output: "imported"},
					{Resource: "module.app.test_item.second", Output: "missing", Err: failed},
				},
			})
		},
	}

	output, err := svc.DoImport(ctx, scopeID, []ImportResource{
		{Name: "module.app.test_item.first", ID: "first"},
		{Name: "module.app.test_item.second", ID: "second"},
	})

	require.NoError(t, err)
	assert.JSONEq(t, `{"serial":2}`, string(savedState))
	assert.Equal(t, DoImportResult{Results: []ImportResult{
		{Resource: "module.app.test_item.first", Status: ImportResultStatusCompleted, Output: "imported"},
		{Resource: "module.app.test_item.second", Status: ImportResultStatusFailed, Output: "missing"},
	}}, output)
}

func TestApplyServiceCalcDiffReleasesLockOnAdapterError(t *testing.T) {
	t.Parallel()

	ctx := applyTestContext()
	scopeID := int64(30)
	adapterErr := errors.New("plan failed")
	var clearedScope int64
	uow := fakeInfraScopeUoW{
		scopeRepo: fakeInfraScopeRepo{
			getFullByIDFunc: func(ctx context.Context, id int64) (domaininfra.FullInfraScope, error) {
				return testFullInfraScope(scopeID, nil), nil
			},
			updateFunc: func(
				ctx context.Context,
				scope domaininfra.InfraScope,
				fields ...repository.InfraScopeField,
			) error {
				t.Fatal("scope update should not run after adapter error")
				return nil
			},
			clearLockedByJobIDFunc: func(ctx context.Context, id, jobID int64) (bool, error) {
				clearedScope = id
				return true, nil
			},
		},
	}
	svc := ApplyService{
		withUoW:   fakeWithInfraScopeUoW(uow, nil),
		withUoWTX: fakeWithInfraScopeUoW(uow, nil),
		withAdapter: func(_ domaininfra.Infra, fn func(portsiac.IaCAdapter) error) error {
			return fn(fakeIaCAdapter{err: adapterErr})
		},
	}

	_, err := svc.CalcDiff(ctx, scopeID, nil)

	require.ErrorIs(t, err, adapterErr)
	assert.Equal(t, scopeID, clearedScope)
}

func TestApplyServiceApplyPlannedRefreshesDiffAndUpdatesBlockStatuses(t *testing.T) {
	t.Parallel()

	ctx := applyTestContext()
	scopeID := int64(30)
	fullScope := testFullInfraScope(scopeID, []domainblock.Block{
		{ID: 1, Status: domainblock.BlockStatusApplied},
		{ID: 2, Status: domainblock.BlockStatusNew},
		{ID: 3, Status: domainblock.BlockStatusChanged},
	})
	diff := portsiac.Diff{
		Text:        "plan: 1 to change",
		DirtyBlocks: mapset.NewSet[int64](1),
	}
	var (
		clearedScope  int64
		clearedJobID  int64
		savedScope    domaininfra.InfraScope
		savedFields   []repository.InfraScopeField
		updatedBlocks []domainblock.Block
		updatedFields []repository.BlockField
		gotInfraType  domaininfra.InfraType
	)
	uow := fakeInfraScopeUoW{
		scopeRepo: fakeInfraScopeRepo{
			getFullByIDFunc: func(ctx context.Context, id int64) (domaininfra.FullInfraScope, error) {
				assert.Equal(t, scopeID, id)
				return fullScope, nil
			},
			updateFunc: func(
				ctx context.Context,
				scope domaininfra.InfraScope,
				fields ...repository.InfraScopeField,
			) error {
				savedScope = scope
				savedFields = fields
				return nil
			},
			clearLockedByJobIDFunc: func(ctx context.Context, id, jobID int64) (bool, error) {
				clearedScope = id
				clearedJobID = jobID
				return true, nil
			},
		},
		blockRepo: fakeScopeBlockRepo{
			bulkUpdateFunc: func(ctx context.Context, blocks []domainblock.Block, fields ...repository.BlockField) error {
				updatedBlocks = blocks
				updatedFields = fields
				return nil
			},
		},
	}
	svc := ApplyService{
		withUoW:   fakeWithInfraScopeUoW(uow, nil),
		withUoWTX: fakeWithInfraScopeUoW(uow, nil),
		withAdapter: func(infra domaininfra.Infra, fn func(portsiac.IaCAdapter) error) error {
			gotInfraType = infra.Type
			return fn(fakeIaCAdapter{diff: diff, state: json.RawMessage(`{"terraform_version":"1.0.0"}`)})
		},
	}

	err := svc.ApplyPlanned(ctx, scopeID, nil, []byte("digest"))

	require.NoError(t, err)
	assert.Equal(t, scopeID, clearedScope)
	assert.Equal(t, applyTestJobID, clearedJobID)
	assert.Equal(t, domaininfra.InfraTypeTerraform, gotInfraType)
	assert.JSONEq(t, `{"terraform_version":"1.0.0"}`, string(savedScope.State))
	assert.Equal(t, []repository.InfraScopeField{
		repository.InfraScopeFieldState,
	}, savedFields)
	require.Len(t, updatedBlocks, 3)
	gotStatuses := map[int64]domainblock.BlockStatus{}
	for _, block := range updatedBlocks {
		gotStatuses[block.ID] = block.Status
	}
	assert.Equal(t, map[int64]domainblock.BlockStatus{
		1: domainblock.BlockStatusChanged,
		2: domainblock.BlockStatusApplied,
		3: domainblock.BlockStatusApplied,
	}, gotStatuses)
	assert.Equal(t, []repository.BlockField{repository.BlockFieldStatus}, updatedFields)
}

func TestApplyServiceApplyPlannedReconcilesAllBlockStatuses(t *testing.T) {
	t.Parallel()

	ctx := applyTestContext()
	scopeID := int64(30)
	fullScope := testFullInfraScope(scopeID, []domainblock.Block{
		{ID: 1, Status: domainblock.BlockStatusChanged},
		{ID: 2, Status: domainblock.BlockStatusChanged},
	})
	var updatedBlocks []domainblock.Block
	uow := fakeInfraScopeUoW{
		scopeRepo: fakeInfraScopeRepo{
			getFullByIDFunc: func(ctx context.Context, id int64) (domaininfra.FullInfraScope, error) {
				return fullScope, nil
			},
			updateFunc: func(
				ctx context.Context,
				scope domaininfra.InfraScope,
				fields ...repository.InfraScopeField,
			) error {
				return nil
			},
		},
		blockRepo: fakeScopeBlockRepo{
			bulkUpdateFunc: func(ctx context.Context, blocks []domainblock.Block, fields ...repository.BlockField) error {
				updatedBlocks = blocks
				return nil
			},
		},
	}
	svc := ApplyService{
		withUoW:   fakeWithInfraScopeUoW(uow, nil),
		withUoWTX: fakeWithInfraScopeUoW(uow, nil),
		withAdapter: func(_ domaininfra.Infra, fn func(portsiac.IaCAdapter) error) error {
			return fn(fakeIaCAdapter{})
		},
	}

	err := svc.ApplyPlanned(ctx, scopeID, []int64{1}, []byte("digest"))

	require.NoError(t, err)
	require.Len(t, updatedBlocks, 2)
	for _, block := range updatedBlocks {
		assert.Equal(t, domainblock.BlockStatusApplied, block.Status)
	}
}

func TestApplyServiceApplyPlannedReleasesLockOnAdapterError(t *testing.T) {
	t.Parallel()

	ctx := applyTestContext()
	scopeID := int64(30)
	adapterErr := errors.New("apply failed")
	var clearedScope int64
	uow := fakeInfraScopeUoW{
		scopeRepo: fakeInfraScopeRepo{
			getFullByIDFunc: func(ctx context.Context, id int64) (domaininfra.FullInfraScope, error) {
				return testFullInfraScope(scopeID, nil), nil
			},
			// the state is persisted after a failed apply to release the reserved providers
			updateFunc: func(context.Context, domaininfra.InfraScope, ...repository.InfraScopeField) error {
				return nil
			},
			clearLockedByJobIDFunc: func(ctx context.Context, id, jobID int64) (bool, error) {
				clearedScope = id
				return true, nil
			},
		},
		blockRepo: fakeScopeBlockRepo{
			bulkUpdateFunc: func(ctx context.Context, blocks []domainblock.Block, fields ...repository.BlockField) error {
				t.Fatal("block update should not run after adapter error")
				return nil
			},
		},
	}
	svc := ApplyService{
		withUoW:   fakeWithInfraScopeUoW(uow, nil),
		withUoWTX: fakeWithInfraScopeUoW(uow, nil),
		withAdapter: func(_ domaininfra.Infra, fn func(portsiac.IaCAdapter) error) error {
			return fn(fakeIaCAdapter{err: adapterErr})
		},
	}

	err := svc.ApplyPlanned(ctx, scopeID, nil, []byte("digest"))

	require.ErrorIs(t, err, adapterErr)
	assert.Equal(t, scopeID, clearedScope)
}

func TestApplyServiceApplyPlannedReturnsPlanDigestMismatch(t *testing.T) {
	t.Parallel()

	ctx := applyTestContext()
	scopeID := int64(30)
	uow := fakeInfraScopeUoW{
		scopeRepo: fakeInfraScopeRepo{
			getFullByIDFunc: func(context.Context, int64) (domaininfra.FullInfraScope, error) {
				return testFullInfraScope(scopeID, nil), nil
			},
			updateFunc: func(context.Context, domaininfra.InfraScope, ...repository.InfraScopeField) error {
				return nil
			},
		},
	}
	svc := ApplyService{
		withUoW:   fakeWithInfraScopeUoW(uow, nil),
		withUoWTX: fakeWithInfraScopeUoW(uow, nil),
		withAdapter: func(_ domaininfra.Infra, fn func(portsiac.IaCAdapter) error) error {
			return fn(fakeIaCAdapter{applyVerifiedErr: portsiac.ErrPlanDigestMismatch})
		},
	}

	err := svc.ApplyPlanned(ctx, scopeID, nil, []byte("digest"))

	require.ErrorIs(t, err, portsiac.ErrPlanDigestMismatch)
	var expected interface{ ErrorKind() meta.ErrorKind }
	require.ErrorAs(t, err, &expected)
	assert.Equal(t, meta.ErrorKindValidation, expected.ErrorKind())
	assert.ErrorContains(t, err, "calculate a new diff")
}

func TestApplyServiceApplyPlannedPersistsStateAfterPartialFailure(t *testing.T) {
	t.Parallel()

	ctx := applyTestContext()
	scopeID := int64(30)
	applyErr := errors.New("apply failed after changes")
	var (
		savedScope    domaininfra.InfraScope
		updatedBlocks bool
	)
	uow := fakeInfraScopeUoW{
		scopeRepo: fakeInfraScopeRepo{
			getFullByIDFunc: func(context.Context, int64) (domaininfra.FullInfraScope, error) {
				return testFullInfraScope(scopeID, nil), nil
			},
			updateFunc: func(
				_ context.Context,
				scope domaininfra.InfraScope,
				fields ...repository.InfraScopeField,
			) error {
				assert.Equal(t, []repository.InfraScopeField{repository.InfraScopeFieldState}, fields)
				savedScope = scope
				return nil
			},
		},
		blockRepo: fakeScopeBlockRepo{
			bulkUpdateFunc: func(context.Context, []domainblock.Block, ...repository.BlockField) error {
				updatedBlocks = true
				return nil
			},
		},
	}
	svc := ApplyService{
		withUoW:   fakeWithInfraScopeUoW(uow, nil),
		withUoWTX: fakeWithInfraScopeUoW(uow, nil),
		withAdapter: func(_ domaininfra.Infra, fn func(portsiac.IaCAdapter) error) error {
			return fn(fakeIaCAdapter{
				applyVerifiedErr:   applyErr,
				applyVerifiedState: json.RawMessage(`{"terraform_version":"1.0.0"}`),
			})
		},
	}

	err := svc.ApplyPlanned(ctx, scopeID, nil, []byte("digest"))

	require.ErrorIs(t, err, applyErr)
	assert.JSONEq(t, `{"terraform_version":"1.0.0"}`, string(savedScope.State))
	assert.False(t, updatedBlocks)
}

func TestApplyServiceApplyPlannedPersistsStateAfterRefreshFailure(t *testing.T) {
	t.Parallel()

	ctx := applyTestContext()
	scopeID := int64(30)
	refreshErr := errors.New("refresh failed")
	var (
		savedScope    domaininfra.InfraScope
		updatedBlocks bool
		adapterCalls  int
	)
	uow := fakeInfraScopeUoW{
		scopeRepo: fakeInfraScopeRepo{
			getFullByIDFunc: func(context.Context, int64) (domaininfra.FullInfraScope, error) {
				return testFullInfraScope(scopeID, nil), nil
			},
			updateFunc: func(
				_ context.Context,
				scope domaininfra.InfraScope,
				fields ...repository.InfraScopeField,
			) error {
				assert.Equal(t, []repository.InfraScopeField{repository.InfraScopeFieldState}, fields)
				savedScope = scope
				return nil
			},
		},
		blockRepo: fakeScopeBlockRepo{
			bulkUpdateFunc: func(_ context.Context, blocks []domainblock.Block, _ ...repository.BlockField) error {
				updatedBlocks = updatedBlocks || len(blocks) > 0
				return nil
			},
		},
	}
	svc := ApplyService{
		withUoW:   fakeWithInfraScopeUoW(uow, nil),
		withUoWTX: fakeWithInfraScopeUoW(uow, nil),
		withAdapter: func(_ domaininfra.Infra, fn func(portsiac.IaCAdapter) error) error {
			adapterCalls++
			if adapterCalls == 1 {
				return fn(fakeIaCAdapter{state: json.RawMessage(`{"terraform_version":"1.0.0"}`)})
			}
			return fn(fakeIaCAdapter{err: refreshErr})
		},
	}

	err := svc.ApplyPlanned(ctx, scopeID, nil, []byte("digest"))

	require.ErrorIs(t, err, refreshErr)
	assert.JSONEq(t, `{"terraform_version":"1.0.0"}`, string(savedScope.State))
	assert.False(t, updatedBlocks)
}

func TestApplyServiceApplyPlannedPersistsOutputsWithState(t *testing.T) {
	t.Parallel()

	ctx := applyTestContext()
	scopeID := int64(30)
	fullScope := testFullInfraScope(scopeID, []domainblock.Block{
		{ID: 1, Name: "first", Status: domainblock.BlockStatusApplied},
		{ID: 2, Name: "second", Status: domainblock.BlockStatusApplied},
	})
	type bulkUpdate struct {
		blocks []domainblock.Block
		fields []repository.BlockField
	}
	var (
		savedState json.RawMessage
		updates    []bulkUpdate
	)
	uow := fakeInfraScopeUoW{
		scopeRepo: fakeInfraScopeRepo{
			getFullByIDFunc: func(context.Context, int64) (domaininfra.FullInfraScope, error) {
				return fullScope, nil
			},
			updateFunc: func(_ context.Context, scope domaininfra.InfraScope, _ ...repository.InfraScopeField) error {
				if savedState == nil {
					savedState = scope.State
				}
				return nil
			},
		},
		blockRepo: fakeScopeBlockRepo{
			bulkUpdateFunc: func(_ context.Context, blocks []domainblock.Block, fields ...repository.BlockField) error {
				updates = append(updates, bulkUpdate{blocks: blocks, fields: fields})
				return nil
			},
		},
	}
	svc := ApplyService{
		withUoW:   fakeWithInfraScopeUoW(uow, nil),
		withUoWTX: fakeWithInfraScopeUoW(uow, nil),
		withAdapter: func(_ domaininfra.Infra, fn func(portsiac.IaCAdapter) error) error {
			return fn(fakeIaCAdapter{
				state:        json.RawMessage(`{"terraform_version":"1.0.0"}`),
				applyOutputs: portsiac.BlockOutputs{1: {"id": "abc"}},
			})
		},
	}

	err := svc.ApplyPlanned(ctx, scopeID, []int64{1}, []byte("digest"))

	require.NoError(t, err)
	assert.JSONEq(t, `{"terraform_version":"1.0.0"}`, string(savedState))
	require.NotEmpty(t, updates)
	assert.Equal(t, []repository.BlockField{repository.BlockFieldOutputs}, updates[0].fields)
	require.Len(t, updates[0].blocks, 1)
	assert.Equal(t, int64(1), updates[0].blocks[0].ID)
	assert.Equal(t, "first", updates[0].blocks[0].Name)
	assert.Equal(t, map[string]any{"id": "abc"}, updates[0].blocks[0].Outputs)
}

func TestApplyServiceApplyPlannedReservesAndPersistsStateProviders(t *testing.T) {
	t.Parallel()

	ctx := applyTestContext()
	scopeID := int64(30)
	fullScope := testFullInfraScope(scopeID, nil)
	fullScope.DefaultProvider = &domainprovider.Provider{ID: 7}
	fullScope.StateProviderIDs = mapset.NewSet[int64](9)
	var saved [][]int64
	var adapterSawReservation bool
	uow := fakeInfraScopeUoW{
		scopeRepo: fakeInfraScopeRepo{
			getFullByIDFunc: func(context.Context, int64) (domaininfra.FullInfraScope, error) {
				return fullScope, nil
			},
			updateFunc: func(context.Context, domaininfra.InfraScope, ...repository.InfraScopeField) error {
				return nil
			},
			setStateProvidersFunc: func(_ context.Context, id int64, providerIDs mapset.Set[int64]) error {
				assert.Equal(t, scopeID, id)
				saved = append(saved, sortedIDs(providerIDs))
				return nil
			},
		},
		blockRepo: fakeScopeBlockRepo{
			bulkUpdateFunc: func(context.Context, []domainblock.Block, ...repository.BlockField) error {
				return nil
			},
		},
	}
	svc := ApplyService{
		withUoW:   fakeWithInfraScopeUoW(uow, nil),
		withUoWTX: fakeWithInfraScopeUoW(uow, nil),
		withAdapter: func(_ domaininfra.Infra, fn func(portsiac.IaCAdapter) error) error {
			if len(saved) == 1 {
				adapterSawReservation = true
			}
			return fn(fakeIaCAdapter{stateProviderIDs: mapset.NewSet[int64](7)})
		},
	}

	require.NoError(t, svc.ApplyPlanned(ctx, scopeID, nil, nil))

	assert.True(t, adapterSawReservation)
	assert.Equal(t, [][]int64{{7, 9}, {7}, {7}}, saved)
}

func TestApplyServiceApplyPlannedReleasesReservationOnFailure(t *testing.T) {
	t.Parallel()

	ctx := applyTestContext()
	scopeID := int64(30)
	fullScope := testFullInfraScope(scopeID, nil)
	fullScope.DefaultProvider = &domainprovider.Provider{ID: 7}
	var saved [][]int64
	uow := fakeInfraScopeUoW{
		scopeRepo: fakeInfraScopeRepo{
			getFullByIDFunc: func(context.Context, int64) (domaininfra.FullInfraScope, error) {
				return fullScope, nil
			},
			updateFunc: func(context.Context, domaininfra.InfraScope, ...repository.InfraScopeField) error {
				return nil
			},
			setStateProvidersFunc: func(_ context.Context, _ int64, providerIDs mapset.Set[int64]) error {
				saved = append(saved, sortedIDs(providerIDs))
				return nil
			},
		},
	}
	applyErr := errors.New("apply failed")
	svc := ApplyService{
		withUoW:   fakeWithInfraScopeUoW(uow, nil),
		withUoWTX: fakeWithInfraScopeUoW(uow, nil),
		withAdapter: func(_ domaininfra.Infra, fn func(portsiac.IaCAdapter) error) error {
			return fn(fakeIaCAdapter{applyVerifiedErr: applyErr, stateProviderIDs: mapset.NewSet[int64]()})
		},
	}

	err := svc.ApplyPlanned(ctx, scopeID, nil, nil)

	require.ErrorIs(t, err, applyErr)
	assert.Equal(t, [][]int64{{7}, {}}, saved)
}

func TestApplyServiceDoImportStopsWhenReservationFails(t *testing.T) {
	t.Parallel()

	ctx := applyTestContext()
	scopeID := int64(30)
	reserveErr := errors.New("provider deleted")
	uow := fakeInfraScopeUoW{
		scopeRepo: fakeInfraScopeRepo{
			getFullByIDFunc: func(context.Context, int64) (domaininfra.FullInfraScope, error) {
				return testFullInfraScope(scopeID, nil), nil
			},
			setStateProvidersFunc: func(context.Context, int64, mapset.Set[int64]) error {
				return reserveErr
			},
		},
	}
	svc := ApplyService{
		withUoW:   fakeWithInfraScopeUoW(uow, nil),
		withUoWTX: fakeWithInfraScopeUoW(uow, nil),
		withAdapter: func(domaininfra.Infra, func(portsiac.IaCAdapter) error) error {
			t.Fatal("adapter must not run")
			return nil
		},
	}

	_, err := svc.DoImport(ctx, scopeID, []ImportResource{{Name: "module.app.test_item.first", ID: "first"}})

	require.ErrorIs(t, err, reserveErr)
}

// sortedIDs returns the set's IDs in ascending order so tests can compare them as slices
func sortedIDs(ids mapset.Set[int64]) []int64 {
	sorted := ids.ToSlice()
	slices.Sort(sorted)
	return sorted
}

type fakeIaCAdapter struct {
	diff               portsiac.Diff
	state              json.RawMessage
	err                error
	applyVerifiedErr   error
	applyVerifiedState json.RawMessage
	applyOutputs       portsiac.BlockOutputs
	importResults      []portsiac.ImportResult
	importResources    []portsiac.ResourceRef
	// stateProviderIDs, when set, are reported as the providers of the state after every run
	stateProviderIDs mapset.Set[int64]
}

func (f fakeIaCAdapter) setStateProviders(scope *domaininfra.FullInfraScope) {
	if f.stateProviderIDs != nil {
		scope.StateProviderIDs = f.stateProviderIDs
	}
}

func (f fakeIaCAdapter) GetDiff(
	ctx context.Context,
	scope *domaininfra.FullInfraScope,
	blockIDs []int64,
) (portsiac.Diff, error) {
	if f.err != nil {
		return portsiac.Diff{}, f.err
	}
	scope.State = f.state
	f.setStateProviders(scope)
	return f.diff, nil
}

func (f fakeIaCAdapter) GetImportResources(
	ctx context.Context,
	scope *domaininfra.FullInfraScope,
	blockIDs []int64,
) ([]portsiac.ResourceRef, error) {
	if f.err != nil {
		return nil, f.err
	}
	scope.State = f.state
	return f.importResources, nil
}

func (f fakeIaCAdapter) Apply(
	ctx context.Context,
	scope *domaininfra.FullInfraScope,
	blockIDs []int64,
) error {
	if f.err != nil {
		return f.err
	}
	scope.State = f.state
	return nil
}

func (f fakeIaCAdapter) ApplyVerified(
	ctx context.Context,
	scope *domaininfra.FullInfraScope,
	blockIDs []int64,
	digest []byte,
) (portsiac.BlockOutputs, error) {
	if f.applyVerifiedState != nil {
		scope.State = f.applyVerifiedState
	}
	f.setStateProviders(scope)
	if f.applyVerifiedErr != nil {
		return nil, f.applyVerifiedErr
	}
	if err := f.Apply(ctx, scope, blockIDs); err != nil {
		return nil, err
	}
	return f.applyOutputs, nil
}

func (f fakeIaCAdapter) Import(
	ctx context.Context,
	scope *domaininfra.FullInfraScope,
	resources []portsiac.ImportResource,
) ([]portsiac.ImportResult, error) {
	scope.State = f.state
	f.setStateProviders(scope)
	return f.importResults, f.err
}

func (f fakeIaCAdapter) FillProviderSchema(ctx context.Context, providerType *domainprovider.ProviderType) error {
	panic("FillProviderSchema not implemented")
}

func testFullInfraScope(scopeID int64, blocks []domainblock.Block) domaininfra.FullInfraScope {
	return domaininfra.NewFullInfraScope(
		domaininfra.InfraScope{
			ID: scopeID,
			Infra: domaininfra.Infra{
				ID:   10,
				Type: domaininfra.InfraTypeTerraform,
			},
			LockedByJob: meta.Link{ID: applyTestJobID},
		},
		blocks,
		[]domainprovider.Provider{},
	)
}
