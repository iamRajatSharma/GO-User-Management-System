package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort     string
	DatabaseUrl string
}

func LoadConfig() (Config, error) {
	err := godotenv.Load()
	if err != nil {
		fmt.Println(".env file not found, using system environment variables")
	}

	config := Config{
		AppPort:     os.Getenv("APP_PORT"),
		DatabaseUrl: os.Getenv("DATABASE_URL"),
	}

	if config.AppPort == "" {
		config.AppPort = "8080"
	}

	if config.DatabaseUrl == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}

	return config, nil
}
