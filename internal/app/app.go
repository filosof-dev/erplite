// Package app управляет сборкой, запуском и корректной остановкой HTTP-сервера.
package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"erplite/internal/logger"
)

// App управляет жизненным циклом приложения.
type App struct {
	logger       *logger.AppLogger
	cleanupTasks []func(context.Context) error // задачи для завершения работы сервера
}

// NewApp создает объект приложения.
func NewApp(logger *logger.AppLogger) *App {
	return &App{
		logger:       logger,
		cleanupTasks: make([]func(context.Context) error, 0),
	}
}

// NewServer настраивает сервер.
func (a *App) NewServer(addr string, router http.Handler) *http.Server {
	server := &http.Server{
		Addr:           addr,
		Handler:        router,
		ReadTimeout:    5 * time.Second,
		WriteTimeout:   10 * time.Second,
		IdleTimeout:    120 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	// Функция для graceful shutdown.
	cleanup := func(ctx context.Context) error {
		a.logger.Info("stopping the HTTP server (terminating active requests)")
		if err := server.Shutdown(ctx); err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				return errors.New("app.NewServer: the server was forcibly stopped due to a timeout")
			}
			return fmt.Errorf("app.NewServer: error while stopping the server: %w", err)
		}

		return nil
	}

	a.AddCleanup(cleanup)

	return server
}

// AddCleanup регистрирует функцию для Graceful Shutdown. Регистрация и выполнение происходят по схеме LIFO.
func (a *App) AddCleanup(task func(context.Context) error) {
	a.cleanupTasks = append(a.cleanupTasks, task)
}

// Stop последовательно выполняет все зарегистрированные задачи для завершения работы сервера в обратном порядке.
func (a *App) Stop(timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	var aggErr error

	// Идем с конца слайса (LIFO - Last In, First Out).
	for _, task := range slices.Backward(a.cleanupTasks) {
		if err := task(ctx); err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				a.logger.Error(ctx, "resource cleanup deadline exceeded", err)
			}
			aggErr = errors.Join(aggErr, err)
		}
	}

	return aggErr
}
