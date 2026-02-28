package middleware

import (
	"encoding/json"
	"net/http"
	"runtime/debug"

	"go.uber.org/zap"
)

// ErrorResponse represents the structure of an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
	Message string `json:"message,omitempty"`
}

// RecoveryMiddleware handles panics and returns a 500 error
func RecoveryMiddleware(logger *zap.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					logger.Error("panic recovered",
						zap.Any("error", err),
						zap.String("stack", string(debug.Stack())),
					)

					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusInternalServerError)
					_ = json.NewEncoder(w).Encode(ErrorResponse{
						Error:   "Internal Server Error",
						Code:    http.StatusInternalServerError,
						Message: "An unexpected error occurred",
					})
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}

// ErrorHandlerMiddleware handles errors and returns them in JSON format
func ErrorHandlerMiddleware(_ *zap.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Create a ResponseWriter that intercepts the status code
			rw := &responseWriter{ResponseWriter: w}

			next.ServeHTTP(rw, r)

			// If status code >= 400, return the error in JSON format
			if rw.status >= 400 {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(rw.status)

				response := ErrorResponse{
					Error: http.StatusText(rw.status),
					Code:  rw.status,
				}

				// If a response body exists, use it as the message
				if rw.body != nil {
					response.Message = string(rw.body)
				}

				_ = json.NewEncoder(w).Encode(response)
			}
		})
	}
}

// responseWriter intercepts the status code and response body
type responseWriter struct {
	http.ResponseWriter
	status int
	body   []byte
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	rw.body = b
	return rw.ResponseWriter.Write(b)
}
