package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port           string
	DatabasePath   string
	JWTSecret      string
	JWTExpiry      time.Duration
	AdminEmail     string
	AdminPassword  string
	GinMode        string
}

func Load() Config {
	expiryHours, _ := strconv.Atoi(getEnv("JWT_EXPIRY_HOURS", "72"))
	if expiryHours <= 0 {
		expiryHours = 72
	}
	return Config{
		Port:          getEnv("PORT", "8080"),
		DatabasePath:  getEnv("DATABASE_PATH", "./data/football.db"),
		JWTSecret:     getEnv("JWT_SECRET", "change-me-in-production-min-32-chars!!"),
		JWTExpiry:     time.Duration(expiryHours) * time.Hour,
		AdminEmail:    getEnv("ADMIN_EMAIL", "admin@xyz.id"),
		AdminPassword: getEnv("ADMIN_PASSWORD", "AdminXYZ!ChangeMe"),
		GinMode:       getEnv("GIN_MODE", "debug"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
