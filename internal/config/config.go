package config

import (
	"os"
	"strconv"
)

type Settings struct {
	TFEAddress       string
	TFEToken          string
	TFESkipTLSVerify bool
	LogLevel         string
	TransportPort    int
	TransportHost    string
}

func Load() *Settings {
	return &Settings{
		TFEAddress:       getEnv("TFE_ADDRESS", "https://app.terraform.io"),
		TFEToken:          os.Getenv("TFE_TOKEN"),
		TFESkipTLSVerify: getEnvBool("TFE_SKIP_TLS_VERIFY", false),
		LogLevel:         getEnv("LOG_LEVEL", "INFO"),
		TransportPort:    getEnvInt("TRANSPORT_PORT", 8080),
		TransportHost:    getEnv("TRANSPORT_HOST", "127.0.0.1"),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if value, ok := os.LookupEnv(key); ok {
		b, err := strconv.ParseBool(value)
		if err != nil {
			return fallback
		}
		return b
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if value, ok := os.LookupEnv(key); ok {
		i, err := strconv.Atoi(value)
		if err != nil {
			return fallback
		}
		return i
	}
	return fallback
}
