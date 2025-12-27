package middleware

import (
	"net/http"
)

// AuthMiddleware is a stub authentication middleware
// In production, this would validate JWT tokens
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Stub implementation - in production, validate JWT token
		// For now, just pass through
		next.ServeHTTP(w, r)
	})
}

