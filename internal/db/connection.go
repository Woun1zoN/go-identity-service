package db

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

type DBServer struct {
	DB *pgxpool.Pool
}

func InitDB(ctx context.Context, dbURL string) (*DBServer, error) {
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return nil, fmt.Errorf("no connection to db: %w", err)
	}

	err = pool.Ping(ctx)
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return &DBServer{
		DB: pool,
	}, nil
}

func BuildDSN() (string, error) {
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")

	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")

	dbname := os.Getenv("DB_NAME")

	sslmode := os.Getenv("DB_SSLMODE")

	if host == "" {
		host = "localhost"
	}

	if port == "" {
		port = "5432"
	}

	if sslmode == "" {
		sslmode = "disable"
	}

	if user == "" || password == "" || dbname == "" {
		return "", errors.New("database environment variables not set")
	}

	dsn := url.URL{
		Scheme: "postgres",
		User: url.UserPassword(
			user,
			password,
		),
		Host: net.JoinHostPort(
			host,
			port,
		),
		Path: dbname,
	}

	q := dsn.Query()
	q.Set("sslmode", sslmode)
	dsn.RawQuery = q.Encode()

	return dsn.String(), nil
}
