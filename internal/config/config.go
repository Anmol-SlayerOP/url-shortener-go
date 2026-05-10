package config

import (
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/Anmol-SlayerOP/url-shortener-go/internal/models"
)

func Load() (*models.Config, error) {
	// .env is optional — when running in Docker, variables are injected directly.
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, reading config from environment variables")
	}

	return &models.Config{
		Postgres: models.PostgresURL{
			URL: getEnv("DB_URL", "postgres://user:securepassword@localhost:5432/table_name?sslmode=disable"),
		},
		Redis: models.RedisURL{
			URL: getEnv("REDIS_URL", "redis://localhost:6379/0"),
		},
		Server: models.ServerConfig{
			Port:        getEnv("PORT", "8080"),
			Environment: getEnv("ENVIRONMENT", "production"),
			Timeout:     30 * time.Second,
		},
	}, nil
}

func getEnv(key string, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		log.Println("Retrive the env variables")
		return value
	}

	return defaultValue
}
