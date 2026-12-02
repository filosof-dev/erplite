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
	"erplite/internal/repository/sqlite"
	"erplite/internal/service"
)

func main() {
	cfg := config.MustLoad()

	logger := locLog.NewLogger()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	application := app.NewApp(logger)

	dbConnect, dbCleanup, err := sqlite.InitDB(logger, cfg.DBPath)
	if err != nil {
		logger.Error(ctx, "database not connected", err)
		os.Exit(1)
	}

	application.AddCleanup(dbCleanup)

	repoOrder := sqlite.NewRepoOrder(dbConnect)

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
