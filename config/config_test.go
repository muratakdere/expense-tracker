package config

import "testing"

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
				Host:     "localhost",
				Port:     5432,
				User:     "expense_tracker",
				Password: "expense_tracker_dev",
				Name:     "expense_tracker",
				SSLMode:  "disable",
			},
		},
		{
			name: "loads custom database variables",
			env: map[string]string{
				"DB_HOST":     "postgres.internal",
				"DB_PORT":     "5433",
				"DB_USER":     "api_user",
				"DB_PASSWORD": "secret",
				"DB_NAME":     "finance",
				"DB_SSL_MODE": "require",
			},
			want: DatabaseConfig{
				Host:     "postgres.internal",
				Port:     5433,
				User:     "api_user",
				Password: "secret",
				Name:     "finance",
				SSLMode:  "require",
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
	}

	keys := []string{
		"DB_HOST",
		"DB_PORT",
		"DB_USER",
		"DB_PASSWORD",
		"DB_NAME",
		"DB_SSL_MODE",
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
