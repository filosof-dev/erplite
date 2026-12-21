// Package logger предоставляет обёртку над slog для контекстного логирования.
package logger

import (
	"context"
	"log/slog"
	"os"
)

type ctxKey int

const loggerKey ctxKey = iota

// ToContext внедряет логер в контекст.
func ToContext(ctx context.Context, l *AppLogger) context.Context {
	return context.WithValue(ctx, loggerKey, l)
}

// FromContext возвращает логер из контекста.
func FromContext(ctx context.Context) *AppLogger {
	if l, ok := ctx.Value(loggerKey).(*AppLogger); ok {
		return l
	}
	return &AppLogger{Logger: slog.Default()}
}

// AppLogger представляет обертку над стандартным slog для вызова кастомного Error.
type AppLogger struct {
	*slog.Logger
}

// NewLogger создает экземпляр логгера.
func NewLogger(appEnv string) *AppLogger {
	var handler slog.Handler

	switch appEnv {
	case "local":
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
	default:
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	}

	baseLogger := slog.New(handler)

	slog.SetDefault(baseLogger)

	return &AppLogger{Logger: baseLogger}
}

// With возвращает копию логера для каждого запроса с его параметрами.
func (l *AppLogger) With(args ...any) *AppLogger {
	cloneAppLogger := *l
	cloneAppLogger.Logger = l.Logger.With(args...)
	return &cloneAppLogger
}

// Error служит кастомным методом для ошибок.
func (l *AppLogger) Error(ctx context.Context, msg string, err error, attrs ...slog.Attr) {
	if err != nil {
		attrs = append(attrs, slog.Any("error", err)) // фиксация "error" для единого стиля
	}

	l.Logger.LogAttrs(ctx, slog.LevelError, msg, attrs...)
}
