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
