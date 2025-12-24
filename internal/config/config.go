package config

import (
	"os"
)

type ServerConfig struct {
	Port           string
	ServerRegistry *ServerRegistry
}

func NewServerConfig() *ServerConfig {
	return &ServerConfig{
		Port:           getEnv("SERVER_PORT", "8000"),
		ServerRegistry: NewServerRegistry(),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
