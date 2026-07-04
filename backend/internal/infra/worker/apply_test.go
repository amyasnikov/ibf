package worker

import (
	"context"
	"testing"

	"github.com/riverqueue/river"
	"github.com/stretchr/testify/assert"
)

func TestCalcDiffWorkerDelegates(t *testing.T) {
	t.Parallel()

	svc := &fakeTenantApplyService{}
	w := NewCalcDiffWorker(svc)

	err := w.Work(context.Background(), &river.Job[CalcDiffArgs]{
		Args: CalcDiffArgs{TenantID: 10, UserID: 20, BlockIDs: []int64{30}},
	})

	assert.NoError(t, err)
	assert.Equal(t, "calc_diff", svc.called)
	assert.Equal(t, int64(10), svc.tenantID)
	assert.Equal(t, int64(20), svc.userID)
	assert.Equal(t, []int64{30}, svc.blockIDs)
}

func TestApplyWorkerDelegates(t *testing.T) {
	t.Parallel()

	svc := &fakeTenantApplyService{}
	w := NewApplyWorker(svc)

	err := w.Work(context.Background(), &river.Job[ApplyArgs]{
		Args: ApplyArgs{TenantID: 11, UserID: 21, BlockIDs: []int64{}},
	})

	assert.NoError(t, err)
	assert.Equal(t, "apply", svc.called)
	assert.Equal(t, int64(11), svc.tenantID)
	assert.Equal(t, int64(21), svc.userID)
	assert.NotNil(t, svc.blockIDs)
	assert.Empty(t, svc.blockIDs)
}

type fakeTenantApplyService struct {
	called   string
	tenantID int64
	userID   int64
	blockIDs []int64
}

func (f *fakeTenantApplyService) CalcDiff(
	ctx context.Context,
	tenantID,
	userID int64,
	blockIDs []int64,
) error {
	f.called = "calc_diff"
	f.tenantID = tenantID
	f.userID = userID
	f.blockIDs = blockIDs
	return nil
}

func (f *fakeTenantApplyService) Apply(
	ctx context.Context,
	tenantID,
	userID int64,
	blockIDs []int64,
) error {
	f.called = "apply"
	f.tenantID = tenantID
	f.userID = userID
	f.blockIDs = blockIDs
	return nil
}
