package config

import (
	"github.com/DewaSRY/chi-backend/internal/utils"
)

type Config struct {
	Port        string
	Host        string
	DatabaseURL string
	JWTSecret   string
	Environment string
}

func Load() *Config {
	return &Config{
		Port:        utils.GetEnv("PORT", "8080"),
		Host:        utils.GetEnv("PORT", "localhost"),
		DatabaseURL: utils.GetEnv("DATABASE_URL", "postgres://postgres:password@localhost:5432/db?sslmode=disable"),
		JWTSecret:   utils.GetEnv("JWT_SECRET", "your-secret-key"),
		Environment: utils.GetEnv("ENVIRONMENT", "development"),
	}
}
