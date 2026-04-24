package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	AppPort         string
	AppEnv          string
	DatabaseDSN     string
	RedisAddr       string
	RedisPassword   string
	RedisDB         int
	CacheTTLSeconds int
}

func Load() (Config, error) {
	cfg := Config{
		AppPort:         getEnv("APP_PORT", "8080"),
		AppEnv:          getEnv("APP_ENV", "development"),
		DatabaseDSN:     getEnv("DB_DSN", "postgres://postgres:postgres@localhost:5432/product_catalog?sslmode=disable"),
		RedisAddr:       getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:   getEnv("REDIS_PASSWORD", ""),
		CacheTTLSeconds: getEnvInt("CACHE_TTL_SECONDS", 60),
		RedisDB:         getEnvInt("REDIS_DB", 0),
	}

	if cfg.DatabaseDSN == "" {
		return Config{}, fmt.Errorf("DB_DSN is required")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	return v
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}
