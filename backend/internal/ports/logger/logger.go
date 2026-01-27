package logger

type Logger interface {
	Info(message string, extra ...any)
	Warning(message string, extra ...any)
	Error(message string, extra ...any)
}
