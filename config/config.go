package config

import (
	"fmt"
	"os"
	"strconv"
)

const (
	defaultEnvironment = "development"
	defaultHTTPPort    = 8080
	defaultDBHost      = "localhost"
	defaultDBPort      = 5432
	defaultDBUser      = "expense_tracker"
	defaultDBPassword  = "expense_tracker_dev"
	defaultDBName      = "expense_tracker"
	defaultDBSSLMode   = "disable"
)

// Config contains the application settings loaded from environment variables.
type Config struct {
	App      AppConfig
	HTTP     HTTPConfig
	Database DatabaseConfig
}

type AppConfig struct {
	Environment string
}

type HTTPConfig struct {
	Port int
}

type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	SSLMode  string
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

	databasePort, err := getIntEnv("DB_PORT", defaultDBPort)
	if err != nil {
		return Config{}, err
	}
	if databasePort < 1 || databasePort > 65535 {
		return Config{}, fmt.Errorf("DB_PORT must be between 1 and 65535")
	}

	sslMode := getEnv("DB_SSL_MODE", defaultDBSSLMode)
	if err := validateSSLMode(sslMode); err != nil {
		return Config{}, err
	}

	return Config{
		App: AppConfig{
			Environment: environment,
		},
		HTTP: HTTPConfig{
			Port: port,
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", defaultDBHost),
			Port:     databasePort,
			User:     getEnv("DB_USER", defaultDBUser),
			Password: getEnv("DB_PASSWORD", defaultDBPassword),
			Name:     getEnv("DB_NAME", defaultDBName),
			SSLMode:  sslMode,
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

func validateSSLMode(sslMode string) error {
	switch sslMode {
	case "disable", "allow", "prefer", "require", "verify-ca", "verify-full":
		return nil
	default:
		return fmt.Errorf("DB_SSL_MODE has an unsupported value")
	}
}
