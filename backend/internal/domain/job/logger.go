package job

import (
	"log/slog"
	"time"
)

type JobLogger struct {
	logs []LogMessage
}

func (l *JobLogger) log(level LogLevel, message string, extra ...any) {
	now := time.Now().UTC()
	l.logs = append(l.logs, LogMessage{
		Timestamp: now,
		Message:   message,
		Level:     level,
		Extra:     kvSliceToMap(extra),
	})
}

func (l *JobLogger) Info(message string, extra ...any) {
	l.log(LogLevelInfo, message, extra...)
	slog.Info(message, extra...)
}

func (l *JobLogger) Warning(message string, extra ...any) {
	l.log(LogLevelWarning, message, extra...)
	slog.Warn(message, extra...)
}

func (l *JobLogger) Error(message string, extra ...any) {
	l.log(LogLevelError, message, extra...)
	slog.Error(message, extra...)
}

func (l *JobLogger) Logs() []LogMessage {
	if len(l.logs) == 0 {
		return nil
	}
	result := make([]LogMessage, len(l.logs))
	copy(result, l.logs)
	return result
}

func kvSliceToMap(pairs []any) map[string]any {
	if len(pairs) == 0 {
		return map[string]any{}
	}
	result := make(map[string]any, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		key, ok := pairs[i].(string)
		if !ok {
			continue
		}
		result[key] = pairs[i+1]
	}
	return result
}
