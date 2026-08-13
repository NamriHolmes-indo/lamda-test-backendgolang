package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort    string
	DBURL      string
	LogDir     string
	JWTSecret  string
	CORSOrigin string
}

func Load() *Config {
	_ = godotenv.Load()
	return &Config{
		AppPort:    getEnv("APP_PORT", "8080"),
		DBURL:      getEnv("DB_URL", "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable"),
		LogDir:     getEnv("LOG_DIR", "logs"),
		JWTSecret:  getEnv("JWT_SECRET", "rahasia"),
		CORSOrigin: getEnv("CORS_ORIGIN", "*"),
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}