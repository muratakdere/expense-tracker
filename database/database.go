package database

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/muratakdere/expense-tracker/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Connection owns the GORM database handle and its underlying connection pool.
type Connection struct {
	GORM  *gorm.DB
	sqlDB *sql.DB
}

// Open creates a GORM connection and verifies that PostgreSQL is reachable.
func Open(ctx context.Context, cfg config.DatabaseConfig) (*Connection, error) {
	gormDB, err := gorm.Open(postgres.Open(BuildDSN(cfg)), &gorm.Config{
		DisableAutomaticPing: true,
	})
	if err != nil {
		return nil, fmt.Errorf("initialize GORM: %w", err)
	}

	sqlDB, err := gormDB.DB()
	if err != nil {
		return nil, fmt.Errorf("get database connection pool: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.Pool.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.Pool.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.Pool.ConnMaxLifetime)
	sqlDB.SetConnMaxIdleTime(cfg.Pool.ConnMaxIdleTime)

	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("ping PostgreSQL: %w", err)
	}

	return &Connection{
		GORM:  gormDB,
		sqlDB: sqlDB,
	}, nil
}

// Close releases all connections held by the underlying connection pool.
func (c *Connection) Close() error {
	return c.sqlDB.Close()
}
