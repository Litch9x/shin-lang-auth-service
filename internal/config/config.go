package config

import (
	"os"
	"strconv"
)

type Config struct {
	AppPort     string
	DBHost      string
	DBPort      string
	DBUser      string
	DBPassword  string
	DBName      string
	JWTSecret   string
	JWTTTLHours int
}

func Load() *Config {
	return &Config{
		AppPort:     env("APP_PORT", "8081"),
		DBHost:      env("DB_HOST", "localhost"),
		DBPort:      env("DB_PORT", "5432"),
		DBUser:      env("DB_USER", "auth"),
		DBPassword:  env("DB_PASSWORD", "authpass"),
		DBName:      env("DB_NAME", "auth_db"),
		JWTSecret:   env("JWT_SECRET", "dev-secret-change-me"),
		JWTTTLHours: envInt("JWT_TTL_HOURS", 24),
	}
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func envInt(k string, def int) int {
	if v := os.Getenv(k); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
