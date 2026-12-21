// Package config отвечает за загрузку и валидацию конфигурации приложения.
package config

import (
	"fmt"
	"net/url"
	"os"

	"github.com/joho/godotenv"
)

// Config принимает параметры конфигурации.
type Config struct {
	AppEnv string
	Port   string
	DB     DBConfig
}

// DBConfig принимает параметры подключения базы данных.
type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

// DSN формирует строку подключения к базе данных.
func (c DBConfig) DSN() string {
	q := url.Values{}
	q.Set("sslmode", c.SSLMode)

	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(c.User, c.Password),
		Host:     fmt.Sprintf("%s:%s", c.Host, c.Port),
		Path:     c.Name,
		RawQuery: q.Encode(),
	}

	return u.String()
}

// MustLoad загружает файл конфигурации.
func MustLoad() *Config {
	_ = godotenv.Load()

	dbconfig := DBConfig{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     getEnv("DB_PORT", "5432"),
		User:     getEnv("DB_USER", "dev_user"),
		Password: getEnv("DB_PASSWORD", "dev_password"),
		Name:     getEnv("DB_NAME", "app_db"),
		SSLMode:  getEnv("SSLMODE", "disable"),
	}

	return &Config{
		AppEnv: getEnv("APP_ENV", "local"),
		Port:   getEnv("SERVER_PORT", ":8080"),
		DB:     dbconfig,
	}
}

// getEnv распределяет параметры в структуру конфигурации.
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists { // os.LookupEnv достает из окружения значение переменной по ключу
		return value
	}

	return defaultValue
}
