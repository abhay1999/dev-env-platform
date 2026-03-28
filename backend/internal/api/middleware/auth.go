package middleware

import (
	"net/http"
	"os"
	"strings"
)

// Auth validates a static Bearer token from the DEVCTL_TOKEN env var.
// In production, replace with JWT/OIDC validation.
func Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := os.Getenv("DEVCTL_TOKEN")
		if token == "" {
			// No token configured — allow all (dev mode)
			next.ServeHTTP(w, r)
			return
		}

		authHeader := r.Header.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			http.Error(w, "missing or invalid Authorization header", http.StatusUnauthorized)
			return
		}

		provided := strings.TrimPrefix(authHeader, "Bearer ")
		if provided != token {
			http.Error(w, "invalid token", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}
