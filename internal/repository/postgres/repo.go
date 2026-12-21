package postgres

import (
	"context"
	"erplite/internal/logger"
	"errors"
	"fmt"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
)

// InitDB инициализирует базу данных.
func InitDB(logger *logger.AppLogger, dsn string) (*pgxpool.Pool, func(context.Context) error, error) {

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	poolCfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, nil, fmt.Errorf("postgres.InitDB: parse config : %w", err)
	}

	poolCfg.MaxConns = 10

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, nil, fmt.Errorf("postgres.InitDB: create pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, nil, fmt.Errorf("postgres.InitDB: ping database: %w", err)
	}

	// Инициализация миграции.
	m, err := migrate.New(
		"file://migrations",
		dsn,
	)
	if err != nil {
		pool.Close()
		return nil, nil, fmt.Errorf("postgres.InitDB: create migrator error: %w", err)
	}

	// Старт миграции.
	err = m.Up()
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		pool.Close()
		return nil, nil, fmt.Errorf("postgres.InitDB: migration error: %w", err)
	}

	if errors.Is(err, migrate.ErrNoChange) {
		logger.Info("database schema is up to date")
	} else {
		logger.Info("database migrations applied")
	}

	// Закрытие соединения мигратора.
	sourceErr, dbErr := m.Close()
	if sourceErr != nil || dbErr != nil {
		pool.Close()
		return nil, nil, fmt.Errorf("postgres.InitDB: close migrator: %w", errors.Join(sourceErr, dbErr))
	}

	cleanup := func(ctx context.Context) error {
		pool.Close()
		logger.Info("database closed")

		return nil
	}

	return pool, cleanup, nil
}
