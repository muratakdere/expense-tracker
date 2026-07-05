package config

import (
	"fmt"
	"os"
	"strconv"
)

const (
	defaultEnvironment = "development"
	defaultHTTPPort    = 8080
)

// Config contains the application settings loaded from environment variables.
type Config struct {
	App  AppConfig
	HTTP HTTPConfig
}

type AppConfig struct {
	Environment string
}

type HTTPConfig struct {
	Port int
}

// Load reads and validates the application configuration.
func Load() (Config, error) {
	environment := getEnv("APP_ENV", defaultEnvironment)
	if err := validateEnvironment(environment); err != nil {
		return Config{}, err
	}

	port, err := getIntEnv("HTTP_PORT", defaultHTTPPort)
	if err != nil {
		return Config{}, err
	}
	if port < 1 || port > 65535 {
		return Config{}, fmt.Errorf("HTTP_PORT must be between 1 and 65535")
	}

	return Config{
		App: AppConfig{
			Environment: environment,
		},
		HTTP: HTTPConfig{
			Port: port,
		},
	}, nil
}

func getEnv(key, fallback string) string {
	value, exists := os.LookupEnv(key)
	if !exists || value == "" {
		return fallback
	}

	return value
}

func getIntEnv(key string, fallback int) (int, error) {
	value := getEnv(key, strconv.Itoa(fallback))

	parsedValue, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be a valid integer: %w", key, err)
	}

	return parsedValue, nil
}

func validateEnvironment(environment string) error {
	switch environment {
	case "development", "test", "production":
		return nil
	default:
		return fmt.Errorf("APP_ENV must be development, test, or production")
	}
}
