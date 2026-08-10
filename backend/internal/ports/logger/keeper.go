package logger

type Logger interface {
	LogInfo(message string, extra ...any)
	LogWarning(message string, extra ...any)
	LogError(message string, extra ...any)
}

type Keeper interface {
	Logger
	SetOutput(output any)
}
