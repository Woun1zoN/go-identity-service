package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/Woun1zoN/go-identity-service/internal/auth"
	"github.com/Woun1zoN/go-identity-service/internal/error_handling"

	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const (
	UserIDKey contextKey = "user_id"
	RoleKey   contextKey = "role"
)

func Auth(auth *auth.AuthConfig) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			requestID := chiMiddleware.GetReqID(ctx)

			authHeader := r.Header.Get("Authorization")
			if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
				errorhandling.Unauthorized(w, r, requestID)
				return
			}

			tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

			token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("unexpected signing method")
				}
				return auth.JWTKey, nil
			})

			if err != nil || !token.Valid {
				errorhandling.Unauthorized(w, r, requestID)
				return
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok || claims["user_id"] == nil {
				errorhandling.Unauthorized(w, r, requestID)
				return
			}

			iss, _ := claims["iss"].(string)
			aud, _ := claims["aud"].(string)

			if iss != "go-identity-service" || aud != "go-api-users" {
				errorhandling.Unauthorized(w, r, requestID)
				return
			}

			userID := fmt.Sprintf("%v", claims["user_id"])

			ctx = context.WithValue(ctx, UserIDKey, userID)
			ctx = context.WithValue(ctx, RoleKey, claims["role"])

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
