package logger

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
)

type contextKey string

const traceIDKey contextKey = "trace_id"

// FromContext extracts the trace_id from the context (if it exists) and returns a slog.Logger
// instance augmented with slog.String("trace_id", traceID).
func FromContext(ctx context.Context) *slog.Logger {
	logger := slog.Default()

	if ctx == nil {
		return logger
	}

	traceID, ok := ctx.Value(traceIDKey).(string)
	if !ok || traceID == "" {
		return logger
	}

	return logger.With(slog.String("trace_id", traceID))
}

// WithTraceID returns a new context with the given trace_id.
func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, traceIDKey, traceID)
}

// SetupLogger initializes the logger to write to both stdout and a file
func SetupLogger(level slog.Level, logEnabled string) (io.Closer, error) {
	var writer io.Writer = os.Stdout
	var logFile *os.File
	var err error

	if logEnabled == "false" {
		writer = io.Discard
	} else {
		logDir := "logs"
		if err := os.MkdirAll(logDir, 0755); err != nil {
			return nil, err
		}
		
		logPath := filepath.Join(logDir, "app.log")
		logFile, err = os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return nil, err
		}
		
		writer = io.MultiWriter(os.Stdout, logFile)
	}

	h := slog.NewJSONHandler(writer, &slog.HandlerOptions{
		Level: level,
	})
	slog.SetDefault(slog.New(h))

	return logFile, nil
}

