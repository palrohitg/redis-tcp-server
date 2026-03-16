package config

import (
	"os"
	"strconv"
)

// Config holds all application configuration.
type Config struct {
	RedisAddr     string
	TCPPort       string
	RateLimit     int
	WindowSeconds int
}

// Load reads configuration from environment variables with sensible defaults.
func Load() *Config {
	return &Config{
		RedisAddr:     getEnv("REDIS_ADDR", "localhost:6379"),
		TCPPort:       getEnv("TCP_PORT", "9736"),
		RateLimit:     getEnvInt("RATE_LIMIT", 100),
		WindowSeconds: getEnvInt("WINDOW_SECONDS", 60),
	}
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return defaultVal
}
