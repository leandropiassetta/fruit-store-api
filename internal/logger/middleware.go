package logger

import (
	"net/http"
	"time"

	"github.com/google/uuid"
)

// LoggingMiddleware é um middleware que registra requisições e respostas HTTP
type LoggingMiddleware struct {
	next http.Handler
}

// NewLoggingMiddleware cria um novo middleware de logging
func NewLoggingMiddleware(next http.Handler) *LoggingMiddleware {
	return &LoggingMiddleware{next: next}
}

// statusWriter implementa http.ResponseWriter para capturar status code
type statusWriter struct {
	http.ResponseWriter
	statusCode int
}

func (w *statusWriter) WriteHeader(code int) {
	w.statusCode = code
	w.ResponseWriter.WriteHeader(code)
}

// ServeHTTP implementa o middleware de logging
func (m *LoggingMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Gerar request_id único
	requestID := uuid.New().String()
	ctx := WithRequestID(r.Context(), requestID)

	// Wrapper para capturar status code
	sw := &statusWriter{ResponseWriter: w, statusCode: http.StatusOK}

	// Registrar início da requisição
	start := time.Now()
	Debug(ctx, "request_started",
		String("method", r.Method),
		String("path", r.RequestURI),
		String("remote_addr", r.RemoteAddr),
		String("user_agent", r.UserAgent()),
	)

	// Passar para o próximo handler
	r = r.WithContext(ctx)
	m.next.ServeHTTP(sw, r)

	// Registrar conclusão da requisição
	duration := time.Since(start)
	Info(ctx, "request_completed",
		String("method", r.Method),
		String("path", r.RequestURI),
		Int("status", sw.statusCode),
		String("duration", duration.String()),
		Int64("duration_ms", duration.Milliseconds()),
	)
}
