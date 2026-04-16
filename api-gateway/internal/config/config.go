package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	JWTSecret      string
	AuthServiceURL string
	Port           string
}

func LoadConfig() *Config {
	// Look for .env in current, then parent dir (since gateway might be at amt/api-gateway)
	if err := godotenv.Load(".env"); err != nil {
		if err := godotenv.Load("../.env"); err != nil {
			if err := godotenv.Load("../../.env"); err != nil {
				log.Println("No .env file found via standard paths, relying on environment variables.")
			}
		}
	}

	authServiceURL := os.Getenv("AUTH_SERVICE_URL")
	if authServiceURL == "" {
		authServiceURL = "http://localhost:8080"
	}

	port := os.Getenv("GATEWAY_PORT")
	if port == "" {
		port = "8000"
	}

	return &Config{
		JWTSecret:      os.Getenv("JWT_SECRET"),
		AuthServiceURL: authServiceURL,
		Port:           port,
	}
}
