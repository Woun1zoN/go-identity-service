package db

import (
	"context"
	"fmt"
	"net"
	"net/url"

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

func BuildDSN(user, password, host, port, dbname, sslmode string) (string, error) {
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
