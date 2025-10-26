package main

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	GoogleMapsAPIKey string
	Port             string
}

func LoadConfig() *Config {
	// Load .env file (ignore error if it doesn't exist)
	godotenv.Load()

	return &Config{
		GoogleMapsAPIKey: getEnv("GOOGLE_MAPS_API_KEY", ""),
		Port:             getEnv("PORT", "8080"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
