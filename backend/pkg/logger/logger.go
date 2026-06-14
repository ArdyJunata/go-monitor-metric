package logger

import (
	"context"
	"log/slog"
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
