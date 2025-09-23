package logger

import (
	"log/slog"
	"os"
	"strings"
)

type Logger struct {
	*slog.Logger
}

func New(level string) *Logger {
	var logLevel slog.Level
	switch strings.ToLower(level) {
	case "debug":
		logLevel = slog.LevelDebug
	case "info":
		logLevel = slog.LevelInfo
	case "warn", "warning":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{
		Level: logLevel,
	}

	handler := slog.NewJSONHandler(os.Stdout, opts)
	logger := slog.New(handler)

	return &Logger{Logger: logger}
}

func (l *Logger) WithContext(ctx ...interface{}) *Logger {
	if len(ctx)%2 != 0 {
		l.Warn("Invalid context pairs provided to WithContext")
		return l
	}

	args := make([]interface{}, len(ctx))
	copy(args, ctx)

	newLogger := l.Logger.With(args...)
	return &Logger{Logger: newLogger}
}

func (l *Logger) WithModule(module string) *Logger {
	return l.WithContext("module", module)
}