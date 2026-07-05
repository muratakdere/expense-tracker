package database

import (
	"net"
	"net/url"
	"strconv"

	"github.com/muratakdere/expense-tracker/config"
)

// BuildDSN creates a PostgreSQL connection URL from database configuration.
func BuildDSN(cfg config.DatabaseConfig) string {
	connectionURL := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.User, cfg.Password),
		Host:   net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
		Path:   "/" + cfg.Name,
	}

	query := connectionURL.Query()
	query.Set("sslmode", cfg.SSLMode)
	query.Set("TimeZone", "UTC")
	connectionURL.RawQuery = query.Encode()

	return connectionURL.String()
}
