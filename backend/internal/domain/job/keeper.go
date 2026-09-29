package job

import (
	"log/slog"
	"time"
)

type JobKeeper struct {
	logs               []LogMessage
	output             any
	partiallyCompleted bool
}

func (l *JobKeeper) log(level LogLevel, message string, extra ...any) {
	now := time.Now().UTC()
	l.logs = append(l.logs, LogMessage{
		Timestamp: now,
		Message:   message,
		Level:     level,
		Extra:     kvSliceToMap(extra),
	})
}

func (k *JobKeeper) SetOutput(output any) {
	k.output = output
}

func (k *JobKeeper) Output() any {
	if k.output == nil {
		return map[string]string{}
	}
	return k.output
}

func (k *JobKeeper) MarkPartiallyCompleted() {
	k.partiallyCompleted = true
}

func (k *JobKeeper) PartiallyCompleted() bool {
	return k.partiallyCompleted
}

func (k *JobKeeper) LogInfo(message string, extra ...any) {
	k.log(LogLevelInfo, message, extra...)
	slog.Info(message, extra...)
}

func (k *JobKeeper) LogWarning(message string, extra ...any) {
	k.log(LogLevelWarning, message, extra...)
	slog.Warn(message, extra...)
}

func (k *JobKeeper) LogError(message string, extra ...any) {
	k.log(LogLevelError, message, extra...)
	slog.Error(message, extra...)
}

func (k *JobKeeper) Logs() []LogMessage {
	if len(k.logs) == 0 {
		return nil
	}
	result := make([]LogMessage, len(k.logs))
	copy(result, k.logs)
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
