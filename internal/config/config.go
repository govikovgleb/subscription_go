package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
	Port        string
	SwaggerHost string
}

func Load() *Config {
	godotenv.Load()
	return &Config{
		DatabaseURL: buildDatabaseURL(),
		Port:        getEnv("PORT", "8080"),
		SwaggerHost: getEnv("SWAGGER_HOST", ""),
	}
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func buildDatabaseURL() string {
	if url := getEnv("DATABASE_URL", ""); url != "" {
		return url
	}
	user := getEnv("POSTGRES_USER", "subuser")
	password := getEnv("POSTGRES_PASSWORD", "subpass")
	host := getEnv("POSTGRES_HOST", "localhost")
	port := getEnv("POSTGRES_PORT", "5432")
	db := getEnv("POSTGRES_DB", "subscription")
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", user, password, host, port, db)
}

func (c *Config) DSN() string {
	return c.DatabaseURL
}

func (c *Config) SwaggerHostOrDefault() string {
	if c.SwaggerHost != "" {
		return c.SwaggerHost
	}
	return "localhost:" + c.Port
}
