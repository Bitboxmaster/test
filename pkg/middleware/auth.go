package middleware

import (
	"context"
	"net/http"
	"strings"

	"backend/pkg/jwt"
)

type contextKey string

const ContextEmailKey contextKey = "email"

func IsAuthed(jwtService *jwt.JWT) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if !strings.HasPrefix(authHeader, "Bearer ") {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			token := strings.TrimPrefix(authHeader, "Bearer ")
			data, err := jwtService.Parse(token)
			if err != nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			ctx := context.WithValue(r.Context(), ContextEmailKey, data)
			req := r.WithContext(ctx)
			next.ServeHTTP(w, req)
		})
	}
}
