package middleware

import (
	"net/http"
	"os"
)

// AdminAuthMiddleware создает middleware для базовой HTTP-авторизации админки
func AdminAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		username := os.Getenv("ADMIN_USERNAME")
		password := os.Getenv("ADMIN_PASSWORD")

		if username == "" {
			username = "admin" // дефолтное значение для разработки
		}
		if password == "" {
			password = "admin" // дефолтное значение для разработки
		}

		u, p, ok := r.BasicAuth()
		if !ok || u != username || p != password {
			w.Header().Set("WWW-Authenticate", `Basic realm="Admin Area"`)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}
