package config

import (
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name            string
		environment     string
		port            string
		wantEnvironment string
		wantPort        int
		wantErr         bool
	}{
		{
			name:            "uses defaults when variables are empty",
			wantEnvironment: "development",
			wantPort:        8080,
		},
		{
			name:            "loads valid variables",
			environment:     "production",
			port:            "9090",
			wantEnvironment: "production",
			wantPort:        9090,
		},
		{
			name:        "rejects invalid environment",
			environment: "staging",
			wantErr:     true,
		},
		{
			name:    "rejects non-numeric port",
			port:    "not-a-port",
			wantErr: true,
		},
		{
			name:    "rejects port outside valid range",
			port:    "70000",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("APP_ENV", tt.environment)
			t.Setenv("HTTP_PORT", tt.port)

			cfg, err := Load()
			if tt.wantErr {
				if err == nil {
					t.Fatal("Load() expected an error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("Load() unexpected error: %v", err)
			}
			if cfg.App.Environment != tt.wantEnvironment {
				t.Errorf("Environment = %q, want %q", cfg.App.Environment, tt.wantEnvironment)
			}
			if cfg.HTTP.Port != tt.wantPort {
				t.Errorf("Port = %d, want %d", cfg.HTTP.Port, tt.wantPort)
			}
		})
	}
}

func TestLoadDatabaseConfig(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		want    DatabaseConfig
		wantErr bool
	}{
		{
			name: "uses database defaults",
			want: DatabaseConfig{
				Host:        "localhost",
				Port:        5432,
				User:        "expense_tracker",
				Password:    "expense_tracker_dev",
				Name:        "expense_tracker",
				SSLMode:     "disable",
				AutoMigrate: true,
				Pool: DatabasePoolConfig{
					MaxOpenConns:    25,
					MaxIdleConns:    5,
					ConnMaxLifetime: 30 * time.Minute,
					ConnMaxIdleTime: 5 * time.Minute,
				},
			},
		},
		{
			name: "loads custom database variables",
			env: map[string]string{
				"DB_HOST":               "postgres.internal",
				"DB_PORT":               "5433",
				"DB_USER":               "api_user",
				"DB_PASSWORD":           "secret",
				"DB_NAME":               "finance",
				"DB_SSL_MODE":           "require",
				"DB_MAX_OPEN_CONNS":     "40",
				"DB_MAX_IDLE_CONNS":     "10",
				"DB_CONN_MAX_LIFETIME":  "1h",
				"DB_CONN_MAX_IDLE_TIME": "10m",
				"DB_AUTO_MIGRATE":       "false",
			},
			want: DatabaseConfig{
				Host:        "postgres.internal",
				Port:        5433,
				User:        "api_user",
				Password:    "secret",
				Name:        "finance",
				SSLMode:     "require",
				AutoMigrate: false,
				Pool: DatabasePoolConfig{
					MaxOpenConns:    40,
					MaxIdleConns:    10,
					ConnMaxLifetime: time.Hour,
					ConnMaxIdleTime: 10 * time.Minute,
				},
			},
		},
		{
			name: "rejects invalid database port",
			env: map[string]string{
				"DB_PORT": "70000",
			},
			wantErr: true,
		},
		{
			name: "rejects unsupported SSL mode",
			env: map[string]string{
				"DB_SSL_MODE": "sometimes",
			},
			wantErr: true,
		},
		{
			name: "rejects zero maximum open connections",
			env: map[string]string{
				"DB_MAX_OPEN_CONNS": "0",
			},
			wantErr: true,
		},
		{
			name: "rejects idle connections above open limit",
			env: map[string]string{
				"DB_MAX_OPEN_CONNS": "5",
				"DB_MAX_IDLE_CONNS": "6",
			},
			wantErr: true,
		},
		{
			name: "rejects invalid connection lifetime",
			env: map[string]string{
				"DB_CONN_MAX_LIFETIME": "forever",
			},
			wantErr: true,
		},
		{
			name: "rejects invalid auto migrate flag",
			env: map[string]string{
				"DB_AUTO_MIGRATE": "sometimes",
			},
			wantErr: true,
		},
	}

	keys := []string{
		"DB_HOST",
		"DB_PORT",
		"DB_USER",
		"DB_PASSWORD",
		"DB_NAME",
		"DB_SSL_MODE",
		"DB_MAX_OPEN_CONNS",
		"DB_MAX_IDLE_CONNS",
		"DB_CONN_MAX_LIFETIME",
		"DB_CONN_MAX_IDLE_TIME",
		"DB_AUTO_MIGRATE",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, key := range keys {
				t.Setenv(key, tt.env[key])
			}

			cfg, err := Load()
			if tt.wantErr {
				if err == nil {
					t.Fatal("Load() expected an error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("Load() unexpected error: %v", err)
			}
			if cfg.Database != tt.want {
				t.Errorf("Database = %#v, want %#v", cfg.Database, tt.want)
			}
		})
	}
}

func TestLoadJWTConfig(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		want    JWTConfig
		wantErr bool
	}{
		{
			name: "uses jwt defaults",
			want: JWTConfig{
				Secret:          "development-secret-change-me",
				AccessTokenTTL:  15 * time.Minute,
				RefreshTokenTTL: 7 * 24 * time.Hour,
			},
		},
		{
			name: "loads custom jwt variables",
			env: map[string]string{
				"JWT_SECRET":            "custom-secret",
				"JWT_ACCESS_TOKEN_TTL":  "30m",
				"JWT_REFRESH_TOKEN_TTL": "720h",
			},
			want: JWTConfig{
				Secret:          "custom-secret",
				AccessTokenTTL:  30 * time.Minute,
				RefreshTokenTTL: 30 * 24 * time.Hour,
			},
		},
		{
			name: "rejects invalid access token ttl",
			env: map[string]string{
				"JWT_ACCESS_TOKEN_TTL": "forever",
			},
			wantErr: true,
		},
		{
			name: "rejects non-positive access token ttl",
			env: map[string]string{
				"JWT_ACCESS_TOKEN_TTL": "0s",
			},
			wantErr: true,
		},
		{
			name: "rejects invalid refresh token ttl",
			env: map[string]string{
				"JWT_REFRESH_TOKEN_TTL": "forever",
			},
			wantErr: true,
		},
		{
			name: "rejects non-positive refresh token ttl",
			env: map[string]string{
				"JWT_REFRESH_TOKEN_TTL": "0s",
			},
			wantErr: true,
		},
	}

	keys := []string{
		"JWT_SECRET",
		"JWT_ACCESS_TOKEN_TTL",
		"JWT_REFRESH_TOKEN_TTL",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, key := range keys {
				t.Setenv(key, tt.env[key])
			}

			cfg, err := Load()
			if tt.wantErr {
				if err == nil {
					t.Fatal("Load() expected an error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("Load() unexpected error: %v", err)
			}
			if cfg.JWT != tt.want {
				t.Errorf("JWT = %#v, want %#v", cfg.JWT, tt.want)
			}
		})
	}
}

func TestLoadRedisConfig(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		want    RedisConfig
		wantErr bool
	}{
		{
			name: "uses redis defaults",
			want: RedisConfig{
				Host:                      "localhost",
				Port:                      6379,
				DB:                        0,
				DashboardCacheTTL:         5 * time.Minute,
				ProfileCacheTTL:           10 * time.Minute,
				LoginRateLimitMaxAttempts: 5,
				LoginRateLimitWindow:      5 * time.Minute,
			},
		},
		{
			name: "loads custom redis variables",
			env: map[string]string{
				"REDIS_HOST":                    "redis.internal",
				"REDIS_PORT":                    "6380",
				"REDIS_PASSWORD":                "secret",
				"REDIS_DB":                      "2",
				"DASHBOARD_CACHE_TTL":           "10m",
				"PROFILE_CACHE_TTL":             "15m",
				"LOGIN_RATE_LIMIT_MAX_ATTEMPTS": "7",
				"LOGIN_RATE_LIMIT_WINDOW":       "2m",
			},
			want: RedisConfig{
				Host:                      "redis.internal",
				Port:                      6380,
				Password:                  "secret",
				DB:                        2,
				DashboardCacheTTL:         10 * time.Minute,
				ProfileCacheTTL:           15 * time.Minute,
				LoginRateLimitMaxAttempts: 7,
				LoginRateLimitWindow:      2 * time.Minute,
			},
		},
		{
			name: "rejects invalid redis port",
			env: map[string]string{
				"REDIS_PORT": "abc",
			},
			wantErr: true,
		},
		{
			name: "rejects negative redis db",
			env: map[string]string{
				"REDIS_DB": "-1",
			},
			wantErr: true,
		},
		{
			name: "rejects invalid dashboard cache ttl",
			env: map[string]string{
				"DASHBOARD_CACHE_TTL": "forever",
			},
			wantErr: true,
		},
		{
			name: "rejects non-positive dashboard cache ttl",
			env: map[string]string{
				"DASHBOARD_CACHE_TTL": "0s",
			},
			wantErr: true,
		},
		{
			name: "rejects invalid profile cache ttl",
			env: map[string]string{
				"PROFILE_CACHE_TTL": "forever",
			},
			wantErr: true,
		},
		{
			name: "rejects non-positive profile cache ttl",
			env: map[string]string{
				"PROFILE_CACHE_TTL": "0s",
			},
			wantErr: true,
		},
		{
			name: "rejects zero login rate limit max attempts",
			env: map[string]string{
				"LOGIN_RATE_LIMIT_MAX_ATTEMPTS": "0",
			},
			wantErr: true,
		},
		{
			name: "rejects invalid login rate limit window",
			env: map[string]string{
				"LOGIN_RATE_LIMIT_WINDOW": "forever",
			},
			wantErr: true,
		},
		{
			name: "rejects non-positive login rate limit window",
			env: map[string]string{
				"LOGIN_RATE_LIMIT_WINDOW": "0s",
			},
			wantErr: true,
		},
	}

	keys := []string{
		"REDIS_HOST",
		"REDIS_PORT",
		"REDIS_PASSWORD",
		"REDIS_DB",
		"DASHBOARD_CACHE_TTL",
		"PROFILE_CACHE_TTL",
		"LOGIN_RATE_LIMIT_MAX_ATTEMPTS",
		"LOGIN_RATE_LIMIT_WINDOW",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, key := range keys {
				t.Setenv(key, tt.env[key])
			}

			cfg, err := Load()
			if tt.wantErr {
				if err == nil {
					t.Fatal("Load() expected an error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("Load() unexpected error: %v", err)
			}
			if cfg.Redis != tt.want {
				t.Errorf("Redis = %#v, want %#v", cfg.Redis, tt.want)
			}
		})
	}
}

func TestLoadCORSConfig(t *testing.T) {
	tests := []struct {
		name string
		env  string
		want CORSConfig
	}{
		{
			name: "uses cors defaults",
			want: CORSConfig{
				AllowedOrigins: []string{"http://localhost:3000", "http://localhost:5173"},
			},
		},
		{
			name: "loads custom cors origins",
			env:  "https://app.example.com, http://localhost:3000 ,",
			want: CORSConfig{
				AllowedOrigins: []string{"https://app.example.com", "http://localhost:3000"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("CORS_ALLOWED_ORIGINS", tt.env)

			cfg, err := Load()
			if err != nil {
				t.Fatalf("Load() unexpected error: %v", err)
			}
			if len(cfg.CORS.AllowedOrigins) != len(tt.want.AllowedOrigins) {
				t.Fatalf("AllowedOrigins = %#v, want %#v", cfg.CORS.AllowedOrigins, tt.want.AllowedOrigins)
			}
			for i := range tt.want.AllowedOrigins {
				if cfg.CORS.AllowedOrigins[i] != tt.want.AllowedOrigins[i] {
					t.Fatalf("AllowedOrigins = %#v, want %#v", cfg.CORS.AllowedOrigins, tt.want.AllowedOrigins)
				}
			}
		})
	}
}
