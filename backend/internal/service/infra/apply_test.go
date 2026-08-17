package infra

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	mapset "github.com/deckarep/golang-set/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainblock "github.com/amyasnikov/iacinator/internal/domain/block"
	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	domainjob "github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	domainprovider "github.com/amyasnikov/iacinator/internal/domain/provider"
	portsiac "github.com/amyasnikov/iacinator/internal/ports/iac"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

const applyTestJobID int64 = 88

func applyTestContext() context.Context {
	return domainjob.ContextWithJobID(context.Background(), applyTestJobID)
}

func TestApplyServiceCalcDiffSavesDiffAndUpdatesBlockStatuses(t *testing.T) {
	t.Parallel()

	ctx := applyTestContext()
	tenantID := int64(30)
	fullTenant := testFullInfraTenant(tenantID, []domainblock.Block{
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
		clearedTenant int64
		clearedJobID  int64
		savedTenant   domaininfra.InfraTenant
		savedFields   []repository.InfraTenantField
		updatedBlocks []domainblock.Block
		updatedFields []repository.BlockField
		gotInfraType  domaininfra.InfraType
	)
	uow := fakeInfraTenantUoW{
		tenantRepo: fakeInfraTenantRepo{
			getFullByIDFunc: func(ctx context.Context, id int64) (domaininfra.FullInfraTenant, error) {
				assert.Equal(t, tenantID, id)
				return fullTenant, nil
			},
			updateFunc: func(
				ctx context.Context,
				grantedToID *int64,
				tenant domaininfra.InfraTenant,
				fields ...repository.InfraTenantField,
			) error {
				savedTenant = tenant
				savedFields = fields
				return nil
			},
			clearLockedByJobIDFunc: func(ctx context.Context, id, jobID int64) (bool, error) {
				clearedTenant = id
				clearedJobID = jobID
				return true, nil
			},
		},
		blockRepo: fakeTenantBlockRepo{
			bulkUpdateFunc: func(ctx context.Context, blocks []domainblock.Block, fields ...repository.BlockField) error {
				updatedBlocks = blocks
				updatedFields = fields
				return nil
			},
		},
	}
	svc := ApplyService{
		withUoW:   fakeWithInfraTenantUoW(uow, nil),
		withUoWTX: fakeWithInfraTenantUoW(uow, nil),
		withAdapter: func(infra domaininfra.Infra, fn func(portsiac.IaCAdapter) error) error {
			gotInfraType = infra.Type
			return fn(fakeIaCAdapter{diff: diff, state: json.RawMessage(`{"terraform_version":"1.0.0"}`)})
		},
	}

	output, err := svc.CalcDiff(ctx, tenantID, nil)

	require.NoError(t, err)
	assert.Equal(t, tenantID, clearedTenant)
	assert.Equal(t, applyTestJobID, clearedJobID)
	assert.Equal(t, domaininfra.InfraTypeTerraform, gotInfraType)
	assert.JSONEq(t, `{"terraform_version":"1.0.0"}`, string(savedTenant.State))
	assert.Equal(t, []repository.InfraTenantField{
		repository.InfraTenantFieldState,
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
	tenantID := int64(30)
	fullTenant := testFullInfraTenant(tenantID, []domainblock.Block{
		{ID: 1, Status: domainblock.BlockStatusChanged},
		{ID: 2, Status: domainblock.BlockStatusChanged},
	})
	diff := portsiac.Diff{
		Text:        "No changes",
		DirtyBlocks: mapset.NewSet[int64](),
	}
	var updatedBlocks []domainblock.Block
	uow := fakeInfraTenantUoW{
		tenantRepo: fakeInfraTenantRepo{
			getFullByIDFunc: func(ctx context.Context, id int64) (domaininfra.FullInfraTenant, error) {
				return fullTenant, nil
			},
			updateFunc: func(
				ctx context.Context,
				grantedToID *int64,
				tenant domaininfra.InfraTenant,
				fields ...repository.InfraTenantField,
			) error {
				return nil
			},
		},
		blockRepo: fakeTenantBlockRepo{
			bulkUpdateFunc: func(ctx context.Context, blocks []domainblock.Block, fields ...repository.BlockField) error {
				updatedBlocks = blocks
				return nil
			},
		},
	}
	svc := ApplyService{
		withUoW:   fakeWithInfraTenantUoW(uow, nil),
		withUoWTX: fakeWithInfraTenantUoW(uow, nil),
		withAdapter: func(_ domaininfra.Infra, fn func(portsiac.IaCAdapter) error) error {
			return fn(fakeIaCAdapter{diff: diff})
		},
	}

	_, err := svc.CalcDiff(ctx, tenantID, []int64{1})

	require.NoError(t, err)
	require.Len(t, updatedBlocks, 1)
	assert.Equal(t, int64(1), updatedBlocks[0].ID)
	assert.Equal(t, domainblock.BlockStatusApplied, updatedBlocks[0].Status)
}

func TestApplyServiceCalcDiffReleasesLockOnAdapterError(t *testing.T) {
	t.Parallel()

	ctx := applyTestContext()
	tenantID := int64(30)
	adapterErr := errors.New("plan failed")
	var clearedTenant int64
	uow := fakeInfraTenantUoW{
		tenantRepo: fakeInfraTenantRepo{
			getFullByIDFunc: func(ctx context.Context, id int64) (domaininfra.FullInfraTenant, error) {
				return testFullInfraTenant(tenantID, nil), nil
			},
			updateFunc: func(
				ctx context.Context,
				grantedToID *int64,
				tenant domaininfra.InfraTenant,
				fields ...repository.InfraTenantField,
			) error {
				t.Fatal("tenant update should not run after adapter error")
				return nil
			},
			clearLockedByJobIDFunc: func(ctx context.Context, id, jobID int64) (bool, error) {
				clearedTenant = id
				return true, nil
			},
		},
	}
	svc := ApplyService{
		withUoW:   fakeWithInfraTenantUoW(uow, nil),
		withUoWTX: fakeWithInfraTenantUoW(uow, nil),
		withAdapter: func(_ domaininfra.Infra, fn func(portsiac.IaCAdapter) error) error {
			return fn(fakeIaCAdapter{err: adapterErr})
		},
	}

	_, err := svc.CalcDiff(ctx, tenantID, nil)

	require.ErrorIs(t, err, adapterErr)
	assert.Equal(t, tenantID, clearedTenant)
}

func TestApplyServiceApplyPlannedRefreshesDiffAndUpdatesBlockStatuses(t *testing.T) {
	t.Parallel()

	ctx := applyTestContext()
	tenantID := int64(30)
	fullTenant := testFullInfraTenant(tenantID, []domainblock.Block{
		{ID: 1, Status: domainblock.BlockStatusApplied},
		{ID: 2, Status: domainblock.BlockStatusNew},
		{ID: 3, Status: domainblock.BlockStatusChanged},
	})
	diff := portsiac.Diff{
		Text:        "plan: 1 to change",
		DirtyBlocks: mapset.NewSet[int64](1),
	}
	var (
		clearedTenant int64
		clearedJobID  int64
		savedTenant   domaininfra.InfraTenant
		savedFields   []repository.InfraTenantField
		updatedBlocks []domainblock.Block
		updatedFields []repository.BlockField
		gotInfraType  domaininfra.InfraType
	)
	uow := fakeInfraTenantUoW{
		tenantRepo: fakeInfraTenantRepo{
			getFullByIDFunc: func(ctx context.Context, id int64) (domaininfra.FullInfraTenant, error) {
				assert.Equal(t, tenantID, id)
				return fullTenant, nil
			},
			updateFunc: func(
				ctx context.Context,
				grantedToID *int64,
				tenant domaininfra.InfraTenant,
				fields ...repository.InfraTenantField,
			) error {
				savedTenant = tenant
				savedFields = fields
				return nil
			},
			clearLockedByJobIDFunc: func(ctx context.Context, id, jobID int64) (bool, error) {
				clearedTenant = id
				clearedJobID = jobID
				return true, nil
			},
		},
		blockRepo: fakeTenantBlockRepo{
			bulkUpdateFunc: func(ctx context.Context, blocks []domainblock.Block, fields ...repository.BlockField) error {
				updatedBlocks = blocks
				updatedFields = fields
				return nil
			},
		},
	}
	svc := ApplyService{
		withUoW:   fakeWithInfraTenantUoW(uow, nil),
		withUoWTX: fakeWithInfraTenantUoW(uow, nil),
		withAdapter: func(infra domaininfra.Infra, fn func(portsiac.IaCAdapter) error) error {
			gotInfraType = infra.Type
			return fn(fakeIaCAdapter{diff: diff, state: json.RawMessage(`{"terraform_version":"1.0.0"}`)})
		},
	}

	err := svc.ApplyPlanned(ctx, tenantID, nil, []byte("digest"))

	require.NoError(t, err)
	assert.Equal(t, tenantID, clearedTenant)
	assert.Equal(t, applyTestJobID, clearedJobID)
	assert.Equal(t, domaininfra.InfraTypeTerraform, gotInfraType)
	assert.JSONEq(t, `{"terraform_version":"1.0.0"}`, string(savedTenant.State))
	assert.Equal(t, []repository.InfraTenantField{
		repository.InfraTenantFieldState,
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
	tenantID := int64(30)
	fullTenant := testFullInfraTenant(tenantID, []domainblock.Block{
		{ID: 1, Status: domainblock.BlockStatusChanged},
		{ID: 2, Status: domainblock.BlockStatusChanged},
	})
	var updatedBlocks []domainblock.Block
	uow := fakeInfraTenantUoW{
		tenantRepo: fakeInfraTenantRepo{
			getFullByIDFunc: func(ctx context.Context, id int64) (domaininfra.FullInfraTenant, error) {
				return fullTenant, nil
			},
			updateFunc: func(
				ctx context.Context,
				grantedToID *int64,
				tenant domaininfra.InfraTenant,
				fields ...repository.InfraTenantField,
			) error {
				return nil
			},
		},
		blockRepo: fakeTenantBlockRepo{
			bulkUpdateFunc: func(ctx context.Context, blocks []domainblock.Block, fields ...repository.BlockField) error {
				updatedBlocks = blocks
				return nil
			},
		},
	}
	svc := ApplyService{
		withUoW:   fakeWithInfraTenantUoW(uow, nil),
		withUoWTX: fakeWithInfraTenantUoW(uow, nil),
		withAdapter: func(_ domaininfra.Infra, fn func(portsiac.IaCAdapter) error) error {
			return fn(fakeIaCAdapter{})
		},
	}

	err := svc.ApplyPlanned(ctx, tenantID, []int64{1}, []byte("digest"))

	require.NoError(t, err)
	require.Len(t, updatedBlocks, 2)
	for _, block := range updatedBlocks {
		assert.Equal(t, domainblock.BlockStatusApplied, block.Status)
	}
}

func TestApplyServiceApplyPlannedReleasesLockOnAdapterError(t *testing.T) {
	t.Parallel()

	ctx := applyTestContext()
	tenantID := int64(30)
	adapterErr := errors.New("apply failed")
	var clearedTenant int64
	uow := fakeInfraTenantUoW{
		tenantRepo: fakeInfraTenantRepo{
			getFullByIDFunc: func(ctx context.Context, id int64) (domaininfra.FullInfraTenant, error) {
				return testFullInfraTenant(tenantID, nil), nil
			},
			updateFunc: func(
				ctx context.Context,
				grantedToID *int64,
				tenant domaininfra.InfraTenant,
				fields ...repository.InfraTenantField,
			) error {
				t.Fatal("tenant update should not run after adapter error")
				return nil
			},
			clearLockedByJobIDFunc: func(ctx context.Context, id, jobID int64) (bool, error) {
				clearedTenant = id
				return true, nil
			},
		},
		blockRepo: fakeTenantBlockRepo{
			bulkUpdateFunc: func(ctx context.Context, blocks []domainblock.Block, fields ...repository.BlockField) error {
				t.Fatal("block update should not run after adapter error")
				return nil
			},
		},
	}
	svc := ApplyService{
		withUoW:   fakeWithInfraTenantUoW(uow, nil),
		withUoWTX: fakeWithInfraTenantUoW(uow, nil),
		withAdapter: func(_ domaininfra.Infra, fn func(portsiac.IaCAdapter) error) error {
			return fn(fakeIaCAdapter{err: adapterErr})
		},
	}

	err := svc.ApplyPlanned(ctx, tenantID, nil, []byte("digest"))

	require.ErrorIs(t, err, adapterErr)
	assert.Equal(t, tenantID, clearedTenant)
}

func TestApplyServiceApplyPlannedReturnsPlanDigestMismatch(t *testing.T) {
	t.Parallel()

	ctx := applyTestContext()
	tenantID := int64(30)
	uow := fakeInfraTenantUoW{
		tenantRepo: fakeInfraTenantRepo{
			getFullByIDFunc: func(context.Context, int64) (domaininfra.FullInfraTenant, error) {
				return testFullInfraTenant(tenantID, nil), nil
			},
		},
	}
	svc := ApplyService{
		withUoW:   fakeWithInfraTenantUoW(uow, nil),
		withUoWTX: fakeWithInfraTenantUoW(uow, nil),
		withAdapter: func(_ domaininfra.Infra, fn func(portsiac.IaCAdapter) error) error {
			return fn(fakeIaCAdapter{applyVerifiedErr: portsiac.ErrPlanDigestMismatch})
		},
	}

	err := svc.ApplyPlanned(ctx, tenantID, nil, []byte("digest"))

	require.ErrorIs(t, err, portsiac.ErrPlanDigestMismatch)
	var expected interface{ ErrorKind() meta.ErrorKind }
	require.ErrorAs(t, err, &expected)
	assert.Equal(t, meta.ErrorKindValidation, expected.ErrorKind())
	assert.ErrorContains(t, err, "calculate a new diff")
}

func TestApplyServiceApplyPlannedPersistsStateAfterPartialFailure(t *testing.T) {
	t.Parallel()

	ctx := applyTestContext()
	tenantID := int64(30)
	applyErr := errors.New("apply failed after changes")
	var (
		savedTenant   domaininfra.InfraTenant
		updatedBlocks bool
	)
	uow := fakeInfraTenantUoW{
		tenantRepo: fakeInfraTenantRepo{
			getFullByIDFunc: func(context.Context, int64) (domaininfra.FullInfraTenant, error) {
				return testFullInfraTenant(tenantID, nil), nil
			},
			updateFunc: func(
				_ context.Context,
				_ *int64,
				tenant domaininfra.InfraTenant,
				fields ...repository.InfraTenantField,
			) error {
				assert.Equal(t, []repository.InfraTenantField{repository.InfraTenantFieldState}, fields)
				savedTenant = tenant
				return nil
			},
		},
		blockRepo: fakeTenantBlockRepo{
			bulkUpdateFunc: func(context.Context, []domainblock.Block, ...repository.BlockField) error {
				updatedBlocks = true
				return nil
			},
		},
	}
	svc := ApplyService{
		withUoW:   fakeWithInfraTenantUoW(uow, nil),
		withUoWTX: fakeWithInfraTenantUoW(uow, nil),
		withAdapter: func(_ domaininfra.Infra, fn func(portsiac.IaCAdapter) error) error {
			return fn(fakeIaCAdapter{
				applyVerifiedErr:   applyErr,
				applyVerifiedState: json.RawMessage(`{"terraform_version":"1.0.0"}`),
			})
		},
	}

	err := svc.ApplyPlanned(ctx, tenantID, nil, []byte("digest"))

	require.ErrorIs(t, err, applyErr)
	assert.JSONEq(t, `{"terraform_version":"1.0.0"}`, string(savedTenant.State))
	assert.False(t, updatedBlocks)
}

func TestApplyServiceApplyPlannedPersistsStateAfterRefreshFailure(t *testing.T) {
	t.Parallel()

	ctx := applyTestContext()
	tenantID := int64(30)
	refreshErr := errors.New("refresh failed")
	var (
		savedTenant   domaininfra.InfraTenant
		updatedBlocks bool
		adapterCalls  int
	)
	uow := fakeInfraTenantUoW{
		tenantRepo: fakeInfraTenantRepo{
			getFullByIDFunc: func(context.Context, int64) (domaininfra.FullInfraTenant, error) {
				return testFullInfraTenant(tenantID, nil), nil
			},
			updateFunc: func(
				_ context.Context,
				_ *int64,
				tenant domaininfra.InfraTenant,
				fields ...repository.InfraTenantField,
			) error {
				assert.Equal(t, []repository.InfraTenantField{repository.InfraTenantFieldState}, fields)
				savedTenant = tenant
				return nil
			},
		},
		blockRepo: fakeTenantBlockRepo{
			bulkUpdateFunc: func(context.Context, []domainblock.Block, ...repository.BlockField) error {
				updatedBlocks = true
				return nil
			},
		},
	}
	svc := ApplyService{
		withUoW:   fakeWithInfraTenantUoW(uow, nil),
		withUoWTX: fakeWithInfraTenantUoW(uow, nil),
		withAdapter: func(_ domaininfra.Infra, fn func(portsiac.IaCAdapter) error) error {
			adapterCalls++
			if adapterCalls == 1 {
				return fn(fakeIaCAdapter{state: json.RawMessage(`{"terraform_version":"1.0.0"}`)})
			}
			return fn(fakeIaCAdapter{err: refreshErr})
		},
	}

	err := svc.ApplyPlanned(ctx, tenantID, nil, []byte("digest"))

	require.ErrorIs(t, err, refreshErr)
	assert.JSONEq(t, `{"terraform_version":"1.0.0"}`, string(savedTenant.State))
	assert.False(t, updatedBlocks)
}

type fakeIaCAdapter struct {
	diff               portsiac.Diff
	state              json.RawMessage
	err                error
	applyVerifiedErr   error
	applyVerifiedState json.RawMessage
}

func (f fakeIaCAdapter) GetDiff(
	ctx context.Context,
	tenant *domaininfra.FullInfraTenant,
	blockIDs []int64,
) (portsiac.Diff, error) {
	if f.err != nil {
		return portsiac.Diff{}, f.err
	}
	tenant.State = f.state
	return f.diff, nil
}

func (f fakeIaCAdapter) Apply(
	ctx context.Context,
	tenant *domaininfra.FullInfraTenant,
	blockIDs []int64,
) error {
	if f.err != nil {
		return f.err
	}
	tenant.State = f.state
	return nil
}

func (f fakeIaCAdapter) ApplyVerified(
	ctx context.Context,
	tenant *domaininfra.FullInfraTenant,
	blockIDs []int64,
	digest []byte,
) error {
	if f.applyVerifiedState != nil {
		tenant.State = f.applyVerifiedState
	}
	if f.applyVerifiedErr != nil {
		return f.applyVerifiedErr
	}
	return f.Apply(ctx, tenant, blockIDs)
}

func (f fakeIaCAdapter) FillProviderSchema(ctx context.Context, providerType *domainprovider.ProviderType) error {
	panic("FillProviderSchema not implemented")
}

func testFullInfraTenant(tenantID int64, blocks []domainblock.Block) domaininfra.FullInfraTenant {
	return domaininfra.NewFullInfraTenant(
		domaininfra.InfraTenant{
			ID: tenantID,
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
