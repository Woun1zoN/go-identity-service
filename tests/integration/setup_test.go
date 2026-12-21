package integration_test

import (
	"context"
	"log"
	"os"
	"testing"
	"time"

	"github.com/Woun1zoN/go-identity-service/internal/auth"
	"github.com/Woun1zoN/go-identity-service/internal/db/migrations"
	"github.com/Woun1zoN/go-identity-service/internal/handlers"
	"github.com/Woun1zoN/go-identity-service/internal/middleware"
	"github.com/Woun1zoN/go-identity-service/internal/repository"
	"github.com/Woun1zoN/go-identity-service/internal/service"
	"github.com/Woun1zoN/go-identity-service/tests/testutil"

	"github.com/go-chi/chi"
	chiMiddleware "github.com/go-chi/chi/middleware"
	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

var (
	testDB     *pgxpool.Pool
	TestRouter *chi.Mux
)

func TestMain(m *testing.M) {
	os.Exit(runTests(m))
}

func runTests(m *testing.M) int {
	ctx := context.Background()

	_, dbURL, postgresCleanup, err := testutil.StartPostgres(ctx)
	if err != nil {
		log.Printf("failed to start postgres: %v", err)
		return 1
	}
	defer postgresCleanup()

	_, redisAddr, redisCleanup, err := testutil.StartRedis(ctx)
	if err != nil {
		log.Printf("failed to start redis: %v", err)
		return 1
	}
	defer redisCleanup()

	if err := migrations.RunMigrations(dbURL, migrations.FS); err != nil {
		log.Printf("failed to run migrations: %v", err)
		return 1
	}

	testDB, err = pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Printf("failed to connect to db: %v", err)
		return 1
	}
	defer testDB.Close()

	if err := testDB.Ping(ctx); err != nil {
		log.Printf("failed to ping db: %v", err)
		return 1
	}

	rdb := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})
	defer rdb.Close()

	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Printf("failed to ping redis: %v", err)
		return 1
	}

	TestRouter = setupRouter(testDB, rdb)

	return m.Run()
}

func setupRouter(dbPool *pgxpool.Pool, rdb *redis.Client) *chi.Mux {
	r := chi.NewRouter()
	validate := validator.New()

	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.Recoverer)
	r.Use(middleware.Logger)
	r.Use(chiMiddleware.Timeout(5 * time.Second))

	jwtKey := []byte("testkey")

	authService := &auth.AuthConfig{JWTKey: jwtKey}

	userRepo := repository.NewUserRepository(dbPool)
	svc := service.NewService(userRepo, authService)
	handler := handlers.NewHandler(svc, validate)

	r.Post("/logout", handler.Logout)
	r.With(middleware.RateLimiter(3, 0, rdb)).Post("/register", handler.Registration)
	r.With(middleware.RateLimiter(5, 0, rdb)).Post("/login", handler.Login)
	r.With(middleware.RateLimiter(10, 0, rdb)).Post("/refresh", handler.Refresh)
	r.With(middleware.RateLimiter(1, 0, rdb)).With(middleware.Auth(authService)).With(middleware.RequireRole("admin")).Post("/admin/promote", handler.PromoteUser)
	r.With(middleware.Auth(authService)).Get("/profile", handler.Profile)

	return r
}

func CleanDB(t *testing.T) {
	_, err := testDB.Exec(context.Background(),
		`TRUNCATE TABLE refresh_tokens CASCADE;
		TRUNCATE TABLE users CASCADE;`,
	)
	if err != nil {
		t.Fatalf("Failed to clean DB: %v", err)
	}
}
