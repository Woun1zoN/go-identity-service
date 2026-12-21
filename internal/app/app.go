package app

import (
	"context"
	"time"

	"github.com/Woun1zoN/go-identity-service/internal/auth"
	"github.com/Woun1zoN/go-identity-service/internal/db"
	"github.com/Woun1zoN/go-identity-service/internal/db/migrations"
	"github.com/Woun1zoN/go-identity-service/internal/handlers"
	"github.com/Woun1zoN/go-identity-service/internal/middleware"
	"github.com/Woun1zoN/go-identity-service/internal/repository"
	"github.com/Woun1zoN/go-identity-service/internal/service"

	"github.com/go-chi/chi"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-playground/validator/v10"
	"github.com/redis/go-redis/v9"
)

func InitApp(dbURL string, jwtKey []byte, redisAddr, redisPass string) (*chi.Mux, *db.DBServer, error) {
	r := chi.NewRouter()
	validate := validator.New()

	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.Recoverer)
	r.Use(middleware.Logger)
	r.Use(chiMiddleware.Timeout(5 * time.Second))

	dbServer, err := db.InitDB(context.Background(), dbURL)
	if err != nil {
		return nil, nil, err
	}

	if err := migrations.RunMigrations(dbURL, migrations.FS); err != nil {
		return nil, nil, err
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: redisPass,
	})

	authService := &auth.AuthConfig{JWTKey: jwtKey}

	userRepo := repository.NewUserRepository(dbServer.DB)
	svc := service.NewService(userRepo, authService)
	handler := handlers.NewHandler(svc, validate)

	r.Post("/logout", handler.Logout)
	r.With(middleware.RateLimiter(3, 0, rdb)).Post("/register", handler.Registration)
	r.With(middleware.RateLimiter(5, 0, rdb)).Post("/login", handler.Login)
	r.With(middleware.RateLimiter(10, 0, rdb)).Post("/refresh", handler.Refresh)
	r.With(middleware.RateLimiter(1, 0, rdb)).With(middleware.Auth(authService)).With(middleware.RequireRole("admin")).Post("/admin/promote", handler.PromoteUser)
	r.With(middleware.Auth(authService)).Get("/profile", handler.Profile)

	return r, dbServer, nil
}
