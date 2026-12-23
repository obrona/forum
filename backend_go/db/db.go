package db

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

var pool *pgxpool.Pool

// InitDB initializes the shared PostgreSQL pool before serving requests.
func InitDB(ctx context.Context) error {
	if pool != nil {
		return nil
	}

	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL is required")
	}

	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		return fmt.Errorf("parse DATABASE_URL: %w", err)
	}
	config.MinConns = 1
	config.MaxConns = 8

	p, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return fmt.Errorf("create PostgreSQL pool: %w", err)
	}
	if err := p.Ping(ctx); err != nil {
		p.Close()
		return fmt.Errorf("ping PostgreSQL: %w", err)
	}

	pool = p
	return nil
}

// CloseDB releases the pool after all requests have finished.
func CloseDB() {
	if pool != nil {
		pool.Close()
		pool = nil
	}
}

func initCheck[T any]() (T, error) {
	var zero T

	if pool == nil {
		return zero, errors.New("database is not initialised")
	}

	return zero, nil
}
