package database

import (
	"net/url"
	"strconv"
	"testing"

	"github.com/muratakdere/expense-tracker/config"
)

func TestBuildDSN(t *testing.T) {
	tests := []struct {
		name string
		cfg  config.DatabaseConfig
	}{
		{
			name: "builds standard connection URL",
			cfg: config.DatabaseConfig{
				Host:     "localhost",
				Port:     5432,
				User:     "expense_tracker",
				Password: "expense_tracker_dev",
				Name:     "expense_tracker",
				SSLMode:  "disable",
			},
		},
		{
			name: "escapes special characters",
			cfg: config.DatabaseConfig{
				Host:     "postgres.internal",
				Port:     5433,
				User:     "api@user",
				Password: "p@ss word:/?#",
				Name:     "finance data",
				SSLMode:  "require",
			},
		},
		{
			name: "supports IPv6 host",
			cfg: config.DatabaseConfig{
				Host:     "::1",
				Port:     5432,
				User:     "api",
				Password: "secret",
				Name:     "finance",
				SSLMode:  "verify-full",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsedURL, err := url.Parse(BuildDSN(tt.cfg))
			if err != nil {
				t.Fatalf("url.Parse() unexpected error: %v", err)
			}

			password, hasPassword := parsedURL.User.Password()
			if !hasPassword {
				t.Fatal("DSN does not contain a password")
			}

			assertEqual(t, "scheme", parsedURL.Scheme, "postgres")
			assertEqual(t, "host", parsedURL.Hostname(), tt.cfg.Host)
			assertEqual(t, "port", parsedURL.Port(), strconv.Itoa(tt.cfg.Port))
			assertEqual(t, "user", parsedURL.User.Username(), tt.cfg.User)
			assertEqual(t, "password", password, tt.cfg.Password)
			assertEqual(t, "database", parsedURL.Path, "/"+tt.cfg.Name)
			assertEqual(t, "sslmode", parsedURL.Query().Get("sslmode"), tt.cfg.SSLMode)
			assertEqual(t, "timezone", parsedURL.Query().Get("TimeZone"), "UTC")
		})
	}
}

func assertEqual(t *testing.T, field, got, want string) {
	t.Helper()

	if got != want {
		t.Errorf("%s = %q, want %q", field, got, want)
	}
}
