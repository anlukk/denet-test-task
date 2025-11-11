package config

import (
	"fmt"
	"log"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	//DB
	DBPassword string `required:"true" envconfig:"DB_PASSWORD"`
	DBUser     string `required:"true" envconfig:"DB_USER"`
	DBName     string `required:"true" envconfig:"DB_NAME"`
	DBHost     string `required:"true" envconfig:"DB_HOST"`
	DBPort     string `required:"true" envconfig:"DB_PORT"`

	//Server
	ServerPort string `required:"true" envconfig:"SERVER_PORT"`

	//JWT
	JWTSecret string `required:"true" envconfig:"JWT_SECRET"`

	//Logger
	LoggerLevel string `required:"true" envconfig:"LOG_LEVEL"`
}

func NewConfig() (*Config, error) {
	var cfg Config

	if err := godotenv.Load("/app/.env"); err != nil {
		log.Printf("Warning: .env file not found or could not be loaded: %v", err)
	}

	if err := envconfig.Process("", &cfg); err != nil {
		return nil, fmt.Errorf("failed to process env variables: %w", err)
	}

	return &cfg, nil
}

