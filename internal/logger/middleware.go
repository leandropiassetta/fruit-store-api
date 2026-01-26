package logger

import (
	"net/http"
	"time"

	"github.com/google/uuid"
)

// LoggingMiddleware is middleware that logs HTTP requests and responses
type LoggingMiddleware struct {
	next http.Handler
}

// NewLoggingMiddleware creates a new logging middleware
func NewLoggingMiddleware(next http.Handler) *LoggingMiddleware {
	return &LoggingMiddleware{next: next}
}

// statusWriter implements http.ResponseWriter to capture status code
type statusWriter struct {
	http.ResponseWriter
	statusCode int
}

func (w *statusWriter) WriteHeader(code int) {
	w.statusCode = code
	w.ResponseWriter.WriteHeader(code)
}

// ServeHTTP implements the logging middleware
func (m *LoggingMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Generate unique request_id
	requestID := uuid.New().String()
	ctx := WithRequestID(r.Context(), requestID)

	// Wrapper to capture status code
	sw := &statusWriter{ResponseWriter: w, statusCode: http.StatusOK}

	// Log request start
	start := time.Now()
	Debug(ctx, "request_started",
		String("method", r.Method),
		String("path", r.RequestURI),
		String("remote_addr", r.RemoteAddr),
		String("user_agent", r.UserAgent()),
	)

	// Pass to next handler
	r = r.WithContext(ctx)
	m.next.ServeHTTP(sw, r)

	// Log request completion
	duration := time.Since(start)
	Info(ctx, "request_completed",
		String("method", r.Method),
		String("path", r.RequestURI),
		Int("status", sw.statusCode),
		String("duration", duration.String()),
		Int64("duration_ms", duration.Milliseconds()),
	)
}
