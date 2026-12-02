package handler

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime"
	"slices"
	"time"

	loggerPack "erplite/internal/logger"

	"github.com/google/uuid"
)

// HeadersMiddleware служит для установки HTTP заголовков.
func HeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		next.ServeHTTP(w, r)
	})
}

// ResponseWriter является декоратор-оберткой для http.ResponseWriter, чтобы перехватить статус код ответа.
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

// WriteHeader перехватывает статус код и пробрасывает дальше.
func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// MiddlewareManager объект с логером.
type MiddlewareManager struct {
	log *loggerPack.AppLogger
}

// NewMiddlewareManager создает объект с логером.
func NewMiddlewareManager(log *loggerPack.AppLogger) *MiddlewareManager {
	return &MiddlewareManager{log: log}
}

// LogMiddleware служит фабрикой логера.
func (m *MiddlewareManager) LogMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Инициализация уникального Request ID запроса.
		reqID := r.Header.Get("X-Request-ID")
		if reqID == "" {
			reqID = uuid.New().String()
		}

		// Создание логера и установка постоянной записи id запроса.
		logger := m.log.With(slog.String("request_id", reqID))

		ctx := loggerPack.ToContext(r.Context(), logger)
		r = r.WithContext(ctx)

		// Оборачивание для перехвата статус-кода.
		wrappedWriter := &responseWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		next.ServeHTTP(wrappedWriter, r)

		duration := time.Since(start)

		level := slog.LevelInfo
		if wrappedWriter.statusCode >= 500 {
			level = slog.LevelError
		} else if wrappedWriter.statusCode >= 400 {
			level = slog.LevelWarn
		}

		// Логирование запроса.
		logger.Log(r.Context(), level, "http request processed",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", wrappedWriter.statusCode),
			slog.Duration("duration", duration),
			slog.String("ip", r.RemoteAddr),
		)
	})
}

// ResponseWriterWrapper служит оберткой для слежки за ответом.
type responseWriterWrapper struct {
	http.ResponseWriter
	wroteHeader bool
}

// WriteHeader устанавливает чек отправления.
func (rw *responseWriterWrapper) WriteHeader(code int) {
	rw.wroteHeader = true // ответ отправляется
	rw.ResponseWriter.WriteHeader(code)
}

// Write устанавливает чек отправления.
func (rw *responseWriterWrapper) Write(b []byte) (int, error) {
	rw.wroteHeader = true
	return rw.ResponseWriter.Write(b)
}

// RecoveryMiddleware является фабрикой для recovery.
func RecoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wrappedWriter := &responseWriterWrapper{ResponseWriter: w}

		defer func() {
			if rcv := recover(); rcv != nil {
				logCtx := loggerPack.FromContext(r.Context())

				// Получаем стек-трейс, чтобы знать место падения.
				trace := make([]byte, 2048)
				length := runtime.Stack(trace, false)

				err, ok := rcv.(error)
				if !ok {
					err = fmt.Errorf("%v", rcv)
				}

				// Логируем панику с полным стеком через единый AppLogger.
				logCtx.Error(r.Context(), "panic recovered",
					err,
					slog.String("stack", string(trace[:length])),
				)

				// Отправляем клиенту статус 500, только если хендлер еще ничего не успел отправить.
				if !wrappedWriter.wroteHeader {
					http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				} else {
					// Сигнализируем net/http о необходимости немедленно разорвать соединение,
					// т.к. заголовки ответа уже отправлены и вернуть 500 невозможно.
					panic(http.ErrAbortHandler)
				}
			}
		}()

		next.ServeHTTP(wrappedWriter, r)
	})
}

// Middleware служит объектом для слайса middlewares.
type Middleware func(http.Handler) http.Handler

// Chain собирает middlewares.
func Chain(finalHandler http.Handler, middlewares ...Middleware) http.Handler {
	for _, mw := range slices.Backward(middlewares) {
		finalHandler = mw(finalHandler)
	}
	return finalHandler
}
