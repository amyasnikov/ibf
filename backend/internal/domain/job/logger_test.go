package job

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJobLoggerLogsEmpty(t *testing.T) {
	t.Parallel()

	logger := &JobKeeper{}
	assert.Nil(t, logger.Logs())
}

func TestJobLoggerInfoWarningError(t *testing.T) {
	t.Parallel()

	logger := &JobKeeper{}
	logger.LogInfo("hello", "job", 1, "ok", true, 123)
	logger.LogWarning("warn", "detail", "value")
	logger.LogError("fail")

	logs := logger.Logs()
	require.Len(t, logs, 3)
	assert.Equal(t, LogLevelInfo, logs[0].Level)
	assert.Equal(t, "hello", logs[0].Message)
	assert.False(t, logs[0].Timestamp.IsZero())
	assert.Equal(t, 1, logs[0].Extra["job"])
	assert.Equal(t, true, logs[0].Extra["ok"])

	assert.Equal(t, LogLevelWarning, logs[1].Level)
	assert.Equal(t, "warn", logs[1].Message)
	assert.Equal(t, "value", logs[1].Extra["detail"])

	assert.Equal(t, LogLevelError, logs[2].Level)
	assert.Equal(t, "fail", logs[2].Message)
}

func TestJobLoggerLogsReturnsCopy(t *testing.T) {
	t.Parallel()

	logger := &JobKeeper{}
	logger.LogInfo("hello")

	logs := logger.Logs()
	logs[0].Message = "changed"

	freshLogs := logger.Logs()
	assert.Equal(t, "hello", freshLogs[0].Message)
}
