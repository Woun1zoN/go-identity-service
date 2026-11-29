package migrations

import (
	"fmt"
    "context"
	"time"
	"embed"
	"os"

	"github.com/golang-migrate/migrate/v4"
    _ "github.com/golang-migrate/migrate/v4/database/postgres"
    "github.com/jackc/pgx/v5/pgxpool"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

func RunMigrations(dbURL string, fs embed.FS) error {
	if err := WaitForDB(dbURL, 30*time.Second); err != nil {
		return fmt.Errorf("database not ready: %w", err)
	}

    driver, err := iofs.New(fs, ".")
    if err != nil {
        return fmt.Errorf("create migration source: %w", err)
    }

    m, err := migrate.NewWithSourceInstance("iofs", driver, dbURL)
    if err != nil {
        return fmt.Errorf("create migrate instance: %w", err)
    }

    defer m.Close()

    if err := m.Up(); err != nil && err != migrate.ErrNoChange {
        return err
    }

    return nil
}

func BuildDBURL() (string, error) {
    user := os.Getenv("DB_USER")
    password := os.Getenv("DB_PASSWORD")
    dbname := os.Getenv("DB_NAME")

    host := os.Getenv("DB_HOST")
    port := os.Getenv("DB_PORT")

    if host == "" {
        host = "localhost"
    }

    if port == "" {
        port = "5432"
    }

    if user == "" || password == "" || dbname == "" {
        return "", fmt.Errorf("database environment variables not set")
    }

    return fmt.Sprintf(
        "postgres://%s:%s@%s:%s/%s?sslmode=disable",
        user, password, host, port, dbname,
    ), nil
}

func WaitForDB(dbURL string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		return fmt.Errorf("create pool: %w", err)
	}
	defer pool.Close()

	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	var lastErr error

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("timeout waiting for db: %w", lastErr)
		case <-ticker.C:
			pingCtx, cancelPing := context.WithTimeout(context.Background(), time.Second)
			lastErr = pool.Ping(pingCtx)
			cancelPing()

			if lastErr == nil {
				return nil
			}
		}
	}
}