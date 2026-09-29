package worker

import (
	"context"
	"testing"

	"github.com/riverqueue/river"
	"github.com/stretchr/testify/assert"

	domainjob "github.com/amyasnikov/iacinator/internal/domain/job"
	svcinfra "github.com/amyasnikov/iacinator/internal/service/infra"
)

func TestDoImportWorkerSetsTerminalOutcome(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		results     []svcinfra.ImportResult
		wantError   bool
		wantPartial bool
	}{
		{
			name: "completed",
			results: []svcinfra.ImportResult{
				{Status: svcinfra.ImportResultStatusCompleted},
			},
		},
		{
			name: "partially completed",
			results: []svcinfra.ImportResult{
				{Status: svcinfra.ImportResultStatusCompleted},
				{Status: svcinfra.ImportResultStatusFailed},
			},
			wantPartial: true,
		},
		{
			name: "failed",
			results: []svcinfra.ImportResult{
				{Status: svcinfra.ImportResultStatusFailed},
			},
			wantError: true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			keeper := &domainjob.JobKeeper{}
			ctx := context.WithValue(context.Background(), keeperContextKey, keeper)
			worker := NewDoImportWorker(fakeScopeApplyService{
				doImportOutput: svcinfra.DoImportResult{Results: test.results},
			})

			err := worker.Work(ctx, &river.Job[svcinfra.DoImportArgs]{})

			assert.Equal(t, test.wantError, err != nil)
			assert.Equal(t, test.wantPartial, keeper.PartiallyCompleted())
		})
	}
}

type fakeScopeApplyService struct {
	doImportOutput svcinfra.DoImportResult
}

func (f fakeScopeApplyService) CalcDiff(
	context.Context,
	int64,
	[]int64,
) (svcinfra.DiffResult, error) {
	panic("CalcDiff not implemented")
}

func (f fakeScopeApplyService) ApplyPlanned(context.Context, int64, []int64, []byte) error {
	panic("ApplyPlanned not implemented")
}

func (f fakeScopeApplyService) CalcImport(
	context.Context,
	int64,
	[]int64,
) (svcinfra.CalcImportResult, error) {
	panic("CalcImport not implemented")
}

func (f fakeScopeApplyService) DoImport(
	context.Context,
	int64,
	[]svcinfra.ImportResource,
) (svcinfra.DoImportResult, error) {
	return f.doImportOutput, nil
}
