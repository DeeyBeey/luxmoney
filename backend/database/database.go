// Package database connects to Postgres, runs migrations, and holds the
// queries for each table (one file per table).
package database

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// migrationsFS holds the .sql files, compiled into the binary.
//
//go:embed migrations/*.sql
var migrationsFS embed.FS

// DB is the app's database handle. Build it once at startup with New.
type DB struct {
	pool *pgxpool.Pool
}

// New connects to Postgres, checks the connection, and applies any
// pending migrations.
func New(ctx context.Context, databaseURL string) (*DB, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	if err := migrate(ctx, pool); err != nil {
		pool.Close()
		return nil, err
	}

	return &DB{pool: pool}, nil
}

// Close closes every connection in the pool.
func (db *DB) Close() {
	db.pool.Close()
}

// migrate runs every migration that has not been applied yet.
func migrate(ctx context.Context, pool *pgxpool.Pool) (err error) {
	// goose works with database/sql, so wrap the pool in a *sql.DB.
	// Closing sqlDB does not close the pool.
	sqlDB := stdlib.OpenDBFromPool(pool)
	defer func() {
		err = errors.Join(err, sqlDB.Close())
	}()

	migrationFiles, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		return fmt.Errorf("open migrations: %w", err)
	}

	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrationFiles)
	if err != nil {
		return fmt.Errorf("create migration provider: %w", err)
	}

	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}
	return nil
}
