package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"erplite/internal/app"
	"erplite/internal/config"
	"erplite/internal/handler"
	locLog "erplite/internal/logger"
	"erplite/internal/repository/postgres"
	"erplite/internal/service"
)

func main() {
	cfg := config.MustLoad()

	logger := locLog.NewLogger(cfg.AppEnv)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	application := app.NewApp(logger)

	dbConnect, dbCleanup, err := postgres.InitDB(logger, cfg.DB.DSN())
	if err != nil {
		logger.Error(ctx, "database not connected", err)
		os.Exit(1)
	}

	application.AddCleanup(dbCleanup)

	repoOrder := postgres.NewRepoOrder(dbConnect)

	orderSrv := service.NewOrderService(repoOrder)

	handlerSrv := handler.NewHandlerSrv(orderSrv)

	router := handler.RegisterRoute(handlerSrv)

	mw := handler.NewMiddlewareManager(logger)

	finalHandler := handler.Chain(
		router,
		mw.LogMiddleware,
		handler.RecoveryMiddleware,
		handler.HeadersMiddleware,
	)

	serverAPI := application.NewServer(cfg.Port, finalHandler)

	logger.Info("run server", slog.String("port", cfg.Port))

	go func() {
		if err := serverAPI.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error(ctx, "server error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	logger.Info("graceful shutdown")
	// Сбрасываем контекст сигналов, чтобы повторное нажатие Ctrl+C принудительно убило процесс.
	stop()

	if err = application.Stop(10 * time.Second); err != nil {
		logger.Error(ctx, "app stopped, cleanup errors", err)
		os.Exit(1)
	}

	logger.Info("app success stopped")
}

// в squirrel можно один раз на уровне пакета (или структуры репозитория) создать кэш/фабрику билдера: psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar), и дальше вызывать psql.Update("orders")... или psql.Select(...).
// Модернизировать конфигурацию
// Изменить Init
// Внедрить Server ServerConfig
