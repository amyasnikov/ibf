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
	domainprovider "github.com/amyasnikov/iacinator/internal/domain/provider"
	portsiac "github.com/amyasnikov/iacinator/internal/ports/iac"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

func TestApplyServiceCalcDiffSavesDiffAndUpdatesBlockStatuses(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	userID := int64(7)
	tenantID := int64(30)
	fullTenant := testFullInfraTenant(tenantID, []domainblock.Block{
		{ID: 1, Status: domainblock.BlockStatusApplied},
		{ID: 2, Status: domainblock.BlockStatusNew},
		{ID: 3, Status: domainblock.BlockStatusChanged},
		{ID: 4, Status: domainblock.BlockStatusChanged},
		{ID: 5, Status: domainblock.BlockStatusApplied},
	})
	diff := portsiac.Diff{
		Text:        "plan: 1 to change",
		DirtyBlocks: mapset.NewSet[int64](1, 2, 3),
	}
	var (
		gotLock        domaininfra.TenantLock
		releasedTenant int64
		savedTenant    domaininfra.InfraTenant
		savedFields    []repository.InfraTenantField
		updatedBlocks  []domainblock.Block
		updatedFields  []repository.BlockField
		gotAdapterType portsiac.AdapterType
	)
	uow := fakeInfraTenantUoW{
		tenantRepo: fakeInfraTenantRepo{
			acquireTenantLockFunc: func(ctx context.Context, lock domaininfra.TenantLock) error {
				gotLock = lock
				return nil
			},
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
			releaseTenantLockFunc: func(ctx context.Context, id int64) error {
				releasedTenant = id
				return nil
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
		withUoWTX: withInfraTenantUoW(uow, nil),
		withApplier: func(ctx context.Context, adapterType portsiac.AdapterType, fn func(portsiac.IaCTenantApplier) error) error {
			gotAdapterType = adapterType
			return fn(fakeTenantApplier{diff: diff, state: json.RawMessage(`{"terraform_version":"1.0.0"}`)})
		},
	}

	err := svc.CalcDiff(ctx, tenantID, userID, nil)

	require.NoError(t, err)
	assert.Equal(t, userID, gotLock.LockedByUserID)
	assert.Equal(t, tenantID, gotLock.TenantID)
	assert.Equal(t, domaininfra.TenantLockReasonCalcDiff, gotLock.Reason)
	assert.Nil(t, gotLock.JobID)
	assert.False(t, gotLock.CreatedAt.IsZero())
	assert.True(t, gotLock.ExpiresAt.After(gotLock.CreatedAt))
	assert.Equal(t, tenantID, releasedTenant)
	assert.Equal(t, portsiac.TerraformAdapterType, gotAdapterType)
	assert.JSONEq(t, `{"terraform_version":"1.0.0"}`, string(savedTenant.State))
	assert.Equal(t, diff.Text, savedTenant.LastDiff)
	require.NotNil(t, savedTenant.LastDiffAt)
	assert.Equal(t, []repository.InfraTenantField{
		repository.InfraTenantFieldState,
		repository.InfraTenantFieldLastDiff,
		repository.InfraTenantFieldLastDiffAt,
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
}

func TestApplyServiceCalcDiffUpdatesOnlyTargetedBlockStatuses(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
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
			acquireTenantLockFunc: func(ctx context.Context, lock domaininfra.TenantLock) error {
				return nil
			},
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
			releaseTenantLockFunc: func(ctx context.Context, id int64) error {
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
		withUoWTX: withInfraTenantUoW(uow, nil),
		withApplier: func(ctx context.Context, adapterType portsiac.AdapterType, fn func(portsiac.IaCTenantApplier) error) error {
			return fn(fakeTenantApplier{diff: diff})
		},
	}

	err := svc.CalcDiff(ctx, tenantID, 7, []int64{1})

	require.NoError(t, err)
	require.Len(t, updatedBlocks, 1)
	assert.Equal(t, int64(1), updatedBlocks[0].ID)
	assert.Equal(t, domainblock.BlockStatusApplied, updatedBlocks[0].Status)
}

func TestApplyServiceCalcDiffReleasesLockOnAdapterError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	tenantID := int64(30)
	adapterErr := errors.New("plan failed")
	var releasedTenant int64
	uow := fakeInfraTenantUoW{
		tenantRepo: fakeInfraTenantRepo{
			acquireTenantLockFunc: func(ctx context.Context, lock domaininfra.TenantLock) error {
				return nil
			},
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
			releaseTenantLockFunc: func(ctx context.Context, id int64) error {
				releasedTenant = id
				return nil
			},
		},
	}
	svc := ApplyService{
		withUoWTX: withInfraTenantUoW(uow, nil),
		withApplier: func(ctx context.Context, adapterType portsiac.AdapterType, fn func(portsiac.IaCTenantApplier) error) error {
			return fn(fakeTenantApplier{err: adapterErr})
		},
	}

	err := svc.CalcDiff(ctx, tenantID, 7, nil)

	require.ErrorIs(t, err, adapterErr)
	assert.Equal(t, tenantID, releasedTenant)
}

func TestApplyServiceApplySavesStateAndMarksBlocksApplied(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	userID := int64(7)
	tenantID := int64(30)
	fullTenant := testFullInfraTenant(tenantID, []domainblock.Block{
		{ID: 1, Status: domainblock.BlockStatusApplied},
		{ID: 2, Status: domainblock.BlockStatusNew},
		{ID: 3, Status: domainblock.BlockStatusChanged},
	})
	var (
		gotLock        domaininfra.TenantLock
		releasedTenant int64
		savedTenant    domaininfra.InfraTenant
		savedFields    []repository.InfraTenantField
		updatedBlocks  []domainblock.Block
		updatedFields  []repository.BlockField
		gotAdapterType portsiac.AdapterType
	)
	uow := fakeInfraTenantUoW{
		tenantRepo: fakeInfraTenantRepo{
			acquireTenantLockFunc: func(ctx context.Context, lock domaininfra.TenantLock) error {
				gotLock = lock
				return nil
			},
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
			releaseTenantLockFunc: func(ctx context.Context, id int64) error {
				releasedTenant = id
				return nil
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
		withUoWTX: withInfraTenantUoW(uow, nil),
		withApplier: func(ctx context.Context, adapterType portsiac.AdapterType, fn func(portsiac.IaCTenantApplier) error) error {
			gotAdapterType = adapterType
			return fn(fakeTenantApplier{state: json.RawMessage(`{"terraform_version":"1.0.0"}`)})
		},
	}

	err := svc.Apply(ctx, tenantID, userID, nil)

	require.NoError(t, err)
	assert.Equal(t, userID, gotLock.LockedByUserID)
	assert.Equal(t, tenantID, gotLock.TenantID)
	assert.Equal(t, domaininfra.TenantLockReasonApply, gotLock.Reason)
	assert.Nil(t, gotLock.JobID)
	assert.False(t, gotLock.CreatedAt.IsZero())
	assert.True(t, gotLock.ExpiresAt.After(gotLock.CreatedAt))
	assert.Equal(t, tenantID, releasedTenant)
	assert.Equal(t, portsiac.TerraformAdapterType, gotAdapterType)
	assert.JSONEq(t, `{"terraform_version":"1.0.0"}`, string(savedTenant.State))
	assert.Equal(t, []repository.InfraTenantField{repository.InfraTenantFieldState}, savedFields)
	require.Len(t, updatedBlocks, 2)
	gotStatuses := map[int64]domainblock.BlockStatus{}
	for _, block := range updatedBlocks {
		gotStatuses[block.ID] = block.Status
	}
	assert.Equal(t, map[int64]domainblock.BlockStatus{
		2: domainblock.BlockStatusApplied,
		3: domainblock.BlockStatusApplied,
	}, gotStatuses)
	assert.Equal(t, []repository.BlockField{repository.BlockFieldStatus}, updatedFields)
}

func TestApplyServiceApplyUpdatesOnlyTargetedBlockStatuses(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	tenantID := int64(30)
	fullTenant := testFullInfraTenant(tenantID, []domainblock.Block{
		{ID: 1, Status: domainblock.BlockStatusChanged},
		{ID: 2, Status: domainblock.BlockStatusChanged},
	})
	var updatedBlocks []domainblock.Block
	uow := fakeInfraTenantUoW{
		tenantRepo: fakeInfraTenantRepo{
			acquireTenantLockFunc: func(ctx context.Context, lock domaininfra.TenantLock) error {
				return nil
			},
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
			releaseTenantLockFunc: func(ctx context.Context, id int64) error {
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
		withUoWTX: withInfraTenantUoW(uow, nil),
		withApplier: func(ctx context.Context, adapterType portsiac.AdapterType, fn func(portsiac.IaCTenantApplier) error) error {
			return fn(fakeTenantApplier{})
		},
	}

	err := svc.Apply(ctx, tenantID, 7, []int64{1})

	require.NoError(t, err)
	require.Len(t, updatedBlocks, 1)
	assert.Equal(t, int64(1), updatedBlocks[0].ID)
	assert.Equal(t, domainblock.BlockStatusApplied, updatedBlocks[0].Status)
}

func TestApplyServiceApplyReleasesLockOnAdapterError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	tenantID := int64(30)
	adapterErr := errors.New("apply failed")
	var releasedTenant int64
	uow := fakeInfraTenantUoW{
		tenantRepo: fakeInfraTenantRepo{
			acquireTenantLockFunc: func(ctx context.Context, lock domaininfra.TenantLock) error {
				return nil
			},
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
			releaseTenantLockFunc: func(ctx context.Context, id int64) error {
				releasedTenant = id
				return nil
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
		withUoWTX: withInfraTenantUoW(uow, nil),
		withApplier: func(ctx context.Context, adapterType portsiac.AdapterType, fn func(portsiac.IaCTenantApplier) error) error {
			return fn(fakeTenantApplier{err: adapterErr})
		},
	}

	err := svc.Apply(ctx, tenantID, 7, nil)

	require.ErrorIs(t, err, adapterErr)
	assert.Equal(t, tenantID, releasedTenant)
}

type fakeTenantApplier struct {
	diff  portsiac.Diff
	state json.RawMessage
	err   error
}

func (f fakeTenantApplier) GetDiff(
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

func (f fakeTenantApplier) Apply(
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

func testFullInfraTenant(tenantID int64, blocks []domainblock.Block) domaininfra.FullInfraTenant {
	return domaininfra.NewFullInfraTenant(
		domaininfra.InfraTenant{
			ID: tenantID,
			Infra: domaininfra.Infra{
				ID:   10,
				Type: domaininfra.InfraTypeTerraform,
			},
		},
		blocks,
		[]domainprovider.Provider{},
	)
}
