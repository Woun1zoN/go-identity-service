package main

import (
	"context"
	"log"
	"time"

	"github.com/Woun1zoN/go-identity-service/internal/app"
	"github.com/Woun1zoN/go-identity-service/internal/db"
	"github.com/Woun1zoN/go-identity-service/internal/server"
	"github.com/Woun1zoN/go-identity-service/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
    	log.Fatal(err)
	}

	dbURL, err := db.BuildDSN(cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName, cfg.DBSSLMode)
	if err != nil {
		log.Fatal(err)
	}

	router, dbServer, err := app.InitApp(dbURL, []byte(cfg.JWTSecret), cfg.RedisAddr, cfg.RedisPassword)
	if err != nil {
		log.Fatal(err)
	}
	defer dbServer.DB.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()

	server.Run(ctx, router, cfg.HTTPAddr)
}
