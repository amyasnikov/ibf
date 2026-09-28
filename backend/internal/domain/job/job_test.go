package job

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type jobOption func(*Job)

func newValidJob(opts ...jobOption) Job {
	j := Job{
		ID:        1,
		Workflow:  WorkflowDSSync,
		Arguments: []byte(`{"id":42}`),
		Status:    JobStatusPending,
	}
	for _, opt := range opts {
		opt(&j)
	}
	return j
}

func withJobArguments(args []byte) jobOption {
	return func(j *Job) {
		j.Arguments = args
	}
}

func withJobLogs(logs []LogMessage) jobOption {
	return func(j *Job) {
		j.Logs = logs
	}
}

func TestJobUnmarshalArgs(t *testing.T) {
	t.Parallel()

	j := newValidJob()
	var payload struct {
		ID int `json:"id"`
	}
	err := j.UnmarshalArgs(&payload)
	assert.NoError(t, err)
	assert.Equal(t, 42, payload.ID)
}

func TestJobUnmarshalArgsInvalid(t *testing.T) {
	t.Parallel()

	j := newValidJob(withJobArguments([]byte(`{`)))
	var payload map[string]any
	err := j.UnmarshalArgs(&payload)
	assert.Error(t, err)
}

func TestJobStart(t *testing.T) {
	t.Parallel()

	j := newValidJob()
	j.Start()
	assert.Equal(t, JobStatusRunning, j.Status)
	assert.NotNil(t, j.StartedAt)
	assert.Nil(t, j.FinishedAt)
}

func TestJobComplete(t *testing.T) {
	t.Parallel()

	j := newValidJob()
	j.Start()
	j.Complete()
	assert.Equal(t, JobStatusCompleted, j.Status)
	assert.NotNil(t, j.StartedAt)
	assert.NotNil(t, j.FinishedAt)
}

func TestJobCompletePartially(t *testing.T) {
	t.Parallel()

	j := newValidJob()
	j.Start()
	j.CompletePartially()
	assert.Equal(t, JobStatusPartiallyCompleted, j.Status)
	assert.NotNil(t, j.StartedAt)
	assert.NotNil(t, j.FinishedAt)
	assert.True(t, j.Terminated())
}

func TestJobFail(t *testing.T) {
	t.Parallel()

	j := newValidJob(withJobLogs([]LogMessage{
		{Message: "already there", Level: LogLevelInfo},
	}))
	j.Fail("boom")
	assert.Equal(t, JobStatusFailed, j.Status)
	assert.NotNil(t, j.FinishedAt)
	if assert.Len(t, j.Logs, 2) {
		last := j.Logs[1]
		assert.Equal(t, "boom", last.Message)
		assert.Equal(t, LogLevelError, last.Level)
		assert.False(t, last.Timestamp.IsZero())
	}
}

func TestJobCancel(t *testing.T) {
	t.Parallel()

	j := newValidJob()
	j.Cancel()

	assert.Equal(t, JobStatusCancelled, j.Status)
	assert.NotNil(t, j.FinishedAt)
	assert.True(t, j.Terminated())
}
