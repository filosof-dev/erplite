// Package config отвечает за загрузку и валидацию конфигурации приложения.
package config

import (
	"os"

	"github.com/joho/godotenv"
)

// Config принимает параметры конфигурации.
type Config struct {
	Env    string
	Port   string
	DBPath string
}

// MustLoad загружает файл конфигурации.
func MustLoad() *Config {
	_ = godotenv.Load()

	return &Config{
		Env:    getEnv("APP_ENV", "local"),
		Port:   getEnv("SERVER_PORT", ":8080"),
		DBPath: getEnv("DB_PATH", "./ERPlite.db"),
	}
}

// getEnv распределяет параметры в структуру конфигурации.
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists { // os.LookupEnv достает из окружения значение переменной по ключу
		return value
	}

	return defaultValue
}
