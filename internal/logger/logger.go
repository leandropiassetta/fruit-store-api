package logger

import (
	"context"
	"log/slog"
	"os"
)

type contextKey string

const requestIDKey contextKey = "request_id"

var log *slog.Logger

// Re-exports of slog for common use
type Attr = slog.Attr

// Helper functions to create attributes
var (
	String = slog.String
	Int    = slog.Int
	Int64  = slog.Int64
	Bool   = slog.Bool
	Any    = slog.Any
)

// Init initializes the structured logger with custom options
func Init(level string) {
	var logLevel slog.Level

	switch level {
	case "debug":
		logLevel = slog.LevelDebug
	case "info":
		logLevel = slog.LevelInfo
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{
		Level:     logLevel,
		AddSource: true,
	}

	handler := slog.NewJSONHandler(os.Stdout, opts)
	log = slog.New(handler)
	slog.SetDefault(log)
}

// WithRequestID returns a context with request_id
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey, requestID)
}

// GetRequestID extracts the request_id from context
func GetRequestID(ctx context.Context) string {
	if id, ok := ctx.Value(requestIDKey).(string); ok {
		return id
	}
	return ""
}

// Logger returns the global logger
func Logger() *slog.Logger {
	if log == nil {
		Init("info")
	}
	return log
}

// getAttrsWithRequestID returns attributes with request_id if available
func getAttrsWithRequestID(ctx context.Context, attrs ...slog.Attr) []slog.Attr {
	if requestID := GetRequestID(ctx); requestID != "" {
		return append([]slog.Attr{slog.String("request_id", requestID)}, attrs...)
	}
	return attrs
}

// Info logs an information message
func Info(ctx context.Context, msg string, attrs ...slog.Attr) {
	logger := Logger()
	allAttrs := getAttrsWithRequestID(ctx, attrs...)
	logger.LogAttrs(ctx, slog.LevelInfo, msg, allAttrs...)
}

// Debug loga mensagem de debug
func Debug(ctx context.Context, msg string, attrs ...slog.Attr) {
	logger := Logger()
	allAttrs := getAttrsWithRequestID(ctx, attrs...)
	logger.LogAttrs(ctx, slog.LevelDebug, msg, allAttrs...)
}

// Warn loga mensagem de aviso
func Warn(ctx context.Context, msg string, attrs ...slog.Attr) {
	logger := Logger()
	allAttrs := getAttrsWithRequestID(ctx, attrs...)
	logger.LogAttrs(ctx, slog.LevelWarn, msg, allAttrs...)
}

// Error loga mensagem de erro
func Error(ctx context.Context, msg string, attrs ...slog.Attr) {
	logger := Logger()
	allAttrs := getAttrsWithRequestID(ctx, attrs...)
	logger.LogAttrs(ctx, slog.LevelError, msg, allAttrs...)
}
