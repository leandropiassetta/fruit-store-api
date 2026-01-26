package logger

import (
	"context"
	"log/slog"
	"os"
)

type contextKey string

const requestIDKey contextKey = "request_id"

var log *slog.Logger

// Re-exports de slog para uso comum
type Attr = slog.Attr

// Funções helper para criar atributos
var (
	String = slog.String
	Int    = slog.Int
	Int64  = slog.Int64
	Bool   = slog.Bool
	Any    = slog.Any
)

// Init initializa o logger estruturado com opções customizadas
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

// WithRequestID retorna um contexto com request_id
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey, requestID)
}

// GetRequestID extrai o request_id do contexto
func GetRequestID(ctx context.Context) string {
	if id, ok := ctx.Value(requestIDKey).(string); ok {
		return id
	}
	return ""
}

// Logger retorna o logger global
func Logger() *slog.Logger {
	if log == nil {
		Init("info")
	}
	return log
}

// getAttrsWithRequestID retorna atributos com request_id se disponível
func getAttrsWithRequestID(ctx context.Context, attrs ...slog.Attr) []slog.Attr {
	if requestID := GetRequestID(ctx); requestID != "" {
		return append([]slog.Attr{slog.String("request_id", requestID)}, attrs...)
	}
	return attrs
}

// Info loga mensagem de informação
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
