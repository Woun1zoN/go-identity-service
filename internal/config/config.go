package config

import (
	"os"
	"fmt"
)

type Config struct {
	HTTPAddr 	  string

	JWTSecret     string

	DBHost        string
    DBPort        string
    DBUser        string
    DBPassword    string
    DBName        string
	DBSSLMode  	  string

	RedisAddr	  string
	RedisPassword string
}

func Load() (*Config, error) {
	cfg := &Config{
		HTTPAddr: os.Getenv("HTTP_ADDR"),

		JWTSecret: os.Getenv("JWT_SECRET"),

		DBHost: 	os.Getenv("DB_HOST"),
		DBPort: 	os.Getenv("DB_PORT"),
		DBUser: 	os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),
		DBSSLMode:  os.Getenv("DB_SSLMODE"),

		RedisAddr: 	   os.Getenv("REDIS_ADDR"),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),
	}

	if cfg.HTTPAddr == "" {
		cfg.HTTPAddr = ":8080"
	}

	if cfg.JWTSecret == "" {
    	return nil, fmt.Errorf("JWT_SECRET is required")
	}

	if cfg.DBHost == "" {
		cfg.DBHost = "postgres"
	}
	if cfg.DBPort == "" {
		cfg.DBPort = "5432"
	}
	if cfg.DBSSLMode == "" {
		cfg.DBSSLMode = "disable"
	}
	if cfg.DBUser == "" {
		return nil, fmt.Errorf("DB_USER is required")
	}
	if cfg.DBPassword == "" {
    	return nil, fmt.Errorf("DB_PASSWORD is required")
	}
	if cfg.DBName == "" {
    	return nil, fmt.Errorf("DB_NAME is required")
	}

	if cfg.RedisAddr == "" {
		cfg.RedisAddr = "redis:6379"
	}

	return cfg, nil
}