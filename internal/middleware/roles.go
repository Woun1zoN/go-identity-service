package middleware

import (
	"net/http"

	"github.com/Woun1zoN/go-identity-service/internal/error_handling"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
)

func RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			role, ok := r.Context().Value(RoleKey).(string)
			if !ok {
				errorhandling.Unauthorized(w, r, chiMiddleware.GetReqID(ctx))
				return
			}

			for _, allowed := range roles {
				if role == allowed {
					next.ServeHTTP(w, r)
					return
				}
			}

			errorhandling.Forbidden(w, r, chiMiddleware.GetReqID(ctx))
		})
	}
}
