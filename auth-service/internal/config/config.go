package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Config stores application configuration
type Config struct {
	TwilioAccountSID string
	TwilioAuthToken  string
	TwilioServiceSID string
	JWTSecret        string
	Port             string
	Host             string
	Dbport           string
	Dbname           string
	Dbuser           string
	Dbpassword       string
}

// LoadConfig loads environment variables and parses them into the Config struct
func LoadConfig() *Config {
	// Attempt to load .env from the current directory or the parent directory
	// In some cases (like running from auth-service/), .env is at ../.env
	if err := godotenv.Load(".env"); err != nil {
		if err := godotenv.Load("../.env"); err != nil {
			log.Println("No .env file found via standard paths, relying on environment variables.")
		}
	}

	return &Config{
		TwilioAccountSID: os.Getenv("ACCOUNT_SID"),
		TwilioAuthToken:  os.Getenv("AUTH_TOKEN"),
		TwilioServiceSID: os.Getenv("SERVICE_SID"),
		JWTSecret:        os.Getenv("JWT_SECRET"),
		Port:             os.Getenv("AUTH_PORT"),
		Host:             os.Getenv("DB_HOST"),
		Dbport:           os.Getenv("DB_PORT"),
		Dbname:           os.Getenv("DB_NAME"),
		Dbuser:           os.Getenv("DB_USER"),
		Dbpassword:       os.Getenv("DB_PASSWORD"),
	}
}
