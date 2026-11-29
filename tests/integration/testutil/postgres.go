package testutil

import (
	"context"
	"testing"
	"log"
	"time"
	"fmt"

	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	testpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

func StartPostgres(ctx context.Context) (*testpostgres.PostgresContainer, string, func(), error) {
	container, err := testpostgres.Run(
		ctx,
		"postgres:18",
		testpostgres.WithDatabase("testdb"),
		testpostgres.WithUsername("testuser"),
		testpostgres.WithPassword("testpass"),
		testpostgres.BasicWaitStrategies(),
	)
	if err != nil {
		return nil, "", nil, fmt.Errorf("failed to start postgres container: %v", err)
	}

	cleanup := func() {
		termCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := container.Terminate(termCtx); err != nil {
			log.Printf("failed to terminate container: %v", err)
		}
	}

	dbURL, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		cleanup()
		return nil, "", nil, fmt.Errorf("failed to get connection string: %v", err)
    }

	return container, dbURL, cleanup, nil
}

func SetupPostgres(t *testing.T) (*testpostgres.PostgresContainer, string) {
	t.Helper()

	container, dbURL, cleanup, err := StartPostgres(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(cleanup)

	return container, dbURL
}