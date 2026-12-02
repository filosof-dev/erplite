package sqlite

import (
	"context"
	"database/sql"
	"erplite/internal/logger"
	"errors"
	"fmt"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/sqlite"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "modernc.org/sqlite"
)

// InitDB инициализирует базу данных.
func InitDB(logger *logger.AppLogger, dbPath string) (*sql.DB, func(context.Context) error, error) {
	var err error

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, nil, fmt.Errorf("sqlite.InitDB: ping database: %w", err)
	}

	db.SetMaxOpenConns(1) // лимит подключений для корректной выгрузки WAL

	// Инициализация миграции.
	m, err := migrate.New(
		"file://migrations",
		"sqlite://"+dbPath,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("sqlite.InitDB: create migrator error: %w", err)
	}

	// Старт миграции.
	err = m.Up()
	if err != nil && err != migrate.ErrNoChange {
		return nil, nil, fmt.Errorf("sqlite.InitDB: migration error: %w", err)
	}

	if errors.Is(err, migrate.ErrNoChange) {
		logger.Info("database schema is up to date")
	} else {
		logger.Info("database migrations applied")
	}

	// Закрытие соединения мигратора.
	sourceErr, dbErr := m.Close()
	if sourceErr != nil || dbErr != nil {
		return nil, nil, fmt.Errorf("sqlite.InitDB: close migrator: %w", errors.Join(sourceErr, dbErr))
	}

	cleanup := func(ctx context.Context) error {

		// Синхронизация WAL с базой (принудительный чекпоинт).
		logger.Info("sync WAL files")
		_, err := db.Exec("PRAGMA wal_checkpoint(TRUNCATE);")
		if err != nil {
			logger.Error(ctx, "closing database, checkpoint error", err)
		}

		// Закрытие базы данных.
		if err := db.Close(); err != nil {
			return fmt.Errorf("sqlite.InitDB: closing database: %w", err)
		}

		logger.Info("database closed, WAL files deleted")

		return nil
	}

	// Параметры SQLite.
	_, _ = db.Exec("PRAGMA journal_mode = WAL;")
	_, _ = db.Exec("PRAGMA foreign_keys = ON;")
	_, _ = db.Exec("PRAGMA wal_autocheckpoint = 20;")

	return db, cleanup, nil
}
