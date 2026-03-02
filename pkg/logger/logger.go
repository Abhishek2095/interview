package logger

// Logger defines a structured logging interface.
// Implementations live in sub-packages (e.g. pkg/logger/slog).
type Logger interface {
	Debug(msg string, keysAndValues ...any)
	Info(msg string, keysAndValues ...any)
	Warn(msg string, keysAndValues ...any)
	Error(msg string, keysAndValues ...any)
	With(keysAndValues ...any) Logger
}
