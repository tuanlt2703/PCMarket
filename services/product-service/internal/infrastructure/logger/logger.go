package logger

import (
	"context"
	"log/slog"
	"os"
	"strings"
)

type loggerContextKey struct{}

func New(level string) *slog.Logger {
	var logLevel slog.Level

	switch strings.ToUpper(level) {
	case "DEBUG":
		logLevel = slog.LevelDebug
	case "WARN":
		logLevel = slog.LevelWarn
	case "ERROR":
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	})

	return slog.New(handler)
}

func WithContext(ctx context.Context, log *slog.Logger) context.Context {
	return context.WithValue(ctx, loggerContextKey{}, log)
}

func FromContext(ctx context.Context, fallback *slog.Logger) *slog.Logger {
	log, ok := ctx.Value(loggerContextKey{}).(*slog.Logger)
	if ok && log != nil {
		return log
	}

	return fallback
}
