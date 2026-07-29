package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultEnvironment          = "development"
	defaultHTTPPort             = 8080
	defaultDBHost               = "localhost"
	defaultDBPort               = 5432
	defaultDBUser               = "expense_tracker"
	defaultDBPassword           = "expense_tracker_dev"
	defaultDBName               = "expense_tracker"
	defaultDBSSLMode            = "disable"
	defaultDBMaxOpen            = 25
	defaultDBMaxIdle            = 5
	defaultDBLifetime           = 30 * time.Minute
	defaultDBIdleTime           = 5 * time.Minute
	defaultDBAutoMigrate        = true
	defaultJWTSecret            = "development-secret-change-me"
	defaultJWTTTL               = 15 * time.Minute
	defaultJWTRefreshTTL        = 7 * 24 * time.Hour
	defaultRedisHost            = "localhost"
	defaultRedisPort            = 6379
	defaultRedisDB              = 0
	defaultDashboardCacheTTL    = 5 * time.Minute
	defaultProfileCacheTTL      = 10 * time.Minute
	defaultLoginRateLimitMax    = 5
	defaultLoginRateLimitWindow = 5 * time.Minute
	defaultCORSAllowedOrigins   = "http://localhost:3000,http://localhost:5173"
)

// Config contains the application settings loaded from environment variables.
type Config struct {
	App      AppConfig
	HTTP     HTTPConfig
	Database DatabaseConfig
	JWT      JWTConfig
	Redis    RedisConfig
	CORS     CORSConfig
}

type AppConfig struct {
	Environment string
}

type HTTPConfig struct {
	Port int
}

type DatabaseConfig struct {
	Host        string
	Port        int
	User        string
	Password    string
	Name        string
	SSLMode     string
	AutoMigrate bool
	Pool        DatabasePoolConfig
}

type DatabasePoolConfig struct {
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

type JWTConfig struct {
	Secret          string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
}

type RedisConfig struct {
	Host                      string
	Port                      int
	Password                  string
	DB                        int
	DashboardCacheTTL         time.Duration
	ProfileCacheTTL           time.Duration
	LoginRateLimitMaxAttempts int
	LoginRateLimitWindow      time.Duration
}

type CORSConfig struct {
	AllowedOrigins []string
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

	databasePool, err := loadDatabasePoolConfig()
	if err != nil {
		return Config{}, err
	}

	databaseAutoMigrate, err := getBoolEnv("DB_AUTO_MIGRATE", defaultDBAutoMigrate)
	if err != nil {
		return Config{}, err
	}

	jwtConfig, err := loadJWTConfig()
	if err != nil {
		return Config{}, err
	}

	redisConfig, err := loadRedisConfig()
	if err != nil {
		return Config{}, err
	}

	corsConfig := loadCORSConfig()

	return Config{
		App: AppConfig{
			Environment: environment,
		},
		HTTP: HTTPConfig{
			Port: port,
		},
		Database: DatabaseConfig{
			Host:        getEnv("DB_HOST", defaultDBHost),
			Port:        databasePort,
			User:        getEnv("DB_USER", defaultDBUser),
			Password:    getEnv("DB_PASSWORD", defaultDBPassword),
			Name:        getEnv("DB_NAME", defaultDBName),
			SSLMode:     sslMode,
			AutoMigrate: databaseAutoMigrate,
			Pool:        databasePool,
		},
		JWT:   jwtConfig,
		Redis: redisConfig,
		CORS:  corsConfig,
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

func getBoolEnv(key string, fallback bool) (bool, error) {
	value := getEnv(key, strconv.FormatBool(fallback))

	parsedValue, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s must be a valid boolean: %w", key, err)
	}

	return parsedValue, nil
}

func getDurationEnv(key string, fallback time.Duration) (time.Duration, error) {
	value := getEnv(key, fallback.String())

	parsedValue, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be a valid duration: %w", key, err)
	}

	return parsedValue, nil
}

func loadDatabasePoolConfig() (DatabasePoolConfig, error) {
	maxOpenConns, err := getIntEnv("DB_MAX_OPEN_CONNS", defaultDBMaxOpen)
	if err != nil {
		return DatabasePoolConfig{}, err
	}

	maxIdleConns, err := getIntEnv("DB_MAX_IDLE_CONNS", defaultDBMaxIdle)
	if err != nil {
		return DatabasePoolConfig{}, err
	}

	connMaxLifetime, err := getDurationEnv("DB_CONN_MAX_LIFETIME", defaultDBLifetime)
	if err != nil {
		return DatabasePoolConfig{}, err
	}

	connMaxIdleTime, err := getDurationEnv("DB_CONN_MAX_IDLE_TIME", defaultDBIdleTime)
	if err != nil {
		return DatabasePoolConfig{}, err
	}

	pool := DatabasePoolConfig{
		MaxOpenConns:    maxOpenConns,
		MaxIdleConns:    maxIdleConns,
		ConnMaxLifetime: connMaxLifetime,
		ConnMaxIdleTime: connMaxIdleTime,
	}

	if err := validateDatabasePool(pool); err != nil {
		return DatabasePoolConfig{}, err
	}

	return pool, nil
}

func validateDatabasePool(pool DatabasePoolConfig) error {
	if pool.MaxOpenConns < 1 {
		return fmt.Errorf("DB_MAX_OPEN_CONNS must be at least 1")
	}
	if pool.MaxIdleConns < 0 {
		return fmt.Errorf("DB_MAX_IDLE_CONNS cannot be negative")
	}
	if pool.MaxIdleConns > pool.MaxOpenConns {
		return fmt.Errorf("DB_MAX_IDLE_CONNS cannot exceed DB_MAX_OPEN_CONNS")
	}
	if pool.ConnMaxLifetime < 0 {
		return fmt.Errorf("DB_CONN_MAX_LIFETIME cannot be negative")
	}
	if pool.ConnMaxIdleTime < 0 {
		return fmt.Errorf("DB_CONN_MAX_IDLE_TIME cannot be negative")
	}

	return nil
}

func loadJWTConfig() (JWTConfig, error) {
	accessTokenTTL, err := getDurationEnv("JWT_ACCESS_TOKEN_TTL", defaultJWTTTL)
	if err != nil {
		return JWTConfig{}, err
	}

	refreshTokenTTL, err := getDurationEnv("JWT_REFRESH_TOKEN_TTL", defaultJWTRefreshTTL)
	if err != nil {
		return JWTConfig{}, err
	}

	config := JWTConfig{
		Secret:          getEnv("JWT_SECRET", defaultJWTSecret),
		AccessTokenTTL:  accessTokenTTL,
		RefreshTokenTTL: refreshTokenTTL,
	}

	if err := validateJWTConfig(config); err != nil {
		return JWTConfig{}, err
	}

	return config, nil
}

func loadRedisConfig() (RedisConfig, error) {
	redisPort, err := getIntEnv("REDIS_PORT", defaultRedisPort)
	if err != nil {
		return RedisConfig{}, err
	}
	if redisPort < 1 || redisPort > 65535 {
		return RedisConfig{}, fmt.Errorf("REDIS_PORT must be between 1 and 65535")
	}

	redisDB, err := getIntEnv("REDIS_DB", defaultRedisDB)
	if err != nil {
		return RedisConfig{}, err
	}
	if redisDB < 0 {
		return RedisConfig{}, fmt.Errorf("REDIS_DB cannot be negative")
	}

	dashboardCacheTTL, err := getDurationEnv("DASHBOARD_CACHE_TTL", defaultDashboardCacheTTL)
	if err != nil {
		return RedisConfig{}, err
	}
	if dashboardCacheTTL <= 0 {
		return RedisConfig{}, fmt.Errorf("DASHBOARD_CACHE_TTL must be greater than zero")
	}

	profileCacheTTL, err := getDurationEnv("PROFILE_CACHE_TTL", defaultProfileCacheTTL)
	if err != nil {
		return RedisConfig{}, err
	}
	if profileCacheTTL <= 0 {
		return RedisConfig{}, fmt.Errorf("PROFILE_CACHE_TTL must be greater than zero")
	}

	loginRateLimitMaxAttempts, err := getIntEnv("LOGIN_RATE_LIMIT_MAX_ATTEMPTS", defaultLoginRateLimitMax)
	if err != nil {
		return RedisConfig{}, err
	}
	if loginRateLimitMaxAttempts < 1 {
		return RedisConfig{}, fmt.Errorf("LOGIN_RATE_LIMIT_MAX_ATTEMPTS must be at least 1")
	}

	loginRateLimitWindow, err := getDurationEnv("LOGIN_RATE_LIMIT_WINDOW", defaultLoginRateLimitWindow)
	if err != nil {
		return RedisConfig{}, err
	}
	if loginRateLimitWindow <= 0 {
		return RedisConfig{}, fmt.Errorf("LOGIN_RATE_LIMIT_WINDOW must be greater than zero")
	}

	return RedisConfig{
		Host:                      getEnv("REDIS_HOST", defaultRedisHost),
		Port:                      redisPort,
		Password:                  getEnv("REDIS_PASSWORD", ""),
		DB:                        redisDB,
		DashboardCacheTTL:         dashboardCacheTTL,
		ProfileCacheTTL:           profileCacheTTL,
		LoginRateLimitMaxAttempts: loginRateLimitMaxAttempts,
		LoginRateLimitWindow:      loginRateLimitWindow,
	}, nil
}

func loadCORSConfig() CORSConfig {
	rawOrigins := strings.Split(getEnv("CORS_ALLOWED_ORIGINS", defaultCORSAllowedOrigins), ",")
	origins := make([]string, 0, len(rawOrigins))

	for _, origin := range rawOrigins {
		origin = strings.TrimSpace(origin)
		if origin == "" {
			continue
		}

		origins = append(origins, origin)
	}

	return CORSConfig{
		AllowedOrigins: origins,
	}
}

func validateJWTConfig(config JWTConfig) error {
	if config.Secret == "" {
		return fmt.Errorf("JWT_SECRET cannot be empty")
	}
	if config.AccessTokenTTL <= 0 {
		return fmt.Errorf("JWT_ACCESS_TOKEN_TTL must be greater than zero")
	}
	if config.RefreshTokenTTL <= 0 {
		return fmt.Errorf("JWT_REFRESH_TOKEN_TTL must be greater than zero")
	}

	return nil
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
