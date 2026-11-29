package migrations_test

import (
	"context"
	"fmt"
	"testing"

	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Woun1zoN/go-identity-service/internal/db"
	"github.com/Woun1zoN/go-identity-service/internal/db/migrations"
	"github.com/Woun1zoN/go-identity-service/tests/integration/testutil"
)

func CheckTables(db *pgxpool.Pool) error {
	ctx := context.Background()
	var exists bool

	err := db.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name=$1)", "users").Scan(&exists)
    if err != nil {
        return fmt.Errorf("query failed for table users: %w", err)
    }
    if !exists {
        return fmt.Errorf("table users does not exist")
    }

	err = db.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name=$1)", "refresh_tokens").Scan(&exists)
	if err != nil {
        return fmt.Errorf("query failed for table refresh_tokens: %w", err)
    }
    if !exists {
        return fmt.Errorf("table refresh_tokens does not exist")
    }

	return nil
}

func TestMigrations(t *testing.T) {
	_, dbURL := testutil.SetupPostgres(t)

	if err := migrations.RunMigrations(dbURL, migrations.FS); err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}

	server, err := db.InitDB(context.Background(), dbURL)
	if err != nil {
		t.Fatalf("failed to connect to DB: %v", err)
	}
	defer server.DB.Close()

	if err := CheckTables(server.DB); err != nil {
		t.Fatalf("tables check failed: %v", err)
	}
}