package middleware

import (
	"encoding/json"
	"net/http"
	"runtime/debug"

	"go.uber.org/zap"
)

// ErrorResponse представляет структуру ответа с ошибкой
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
	Message string `json:"message,omitempty"`
}

// RecoveryMiddleware обрабатывает паники и возвращает ошибку 500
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
					json.NewEncoder(w).Encode(ErrorResponse{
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

// ErrorHandlerMiddleware обрабатывает ошибки и возвращает их в формате JSON
func ErrorHandlerMiddleware(logger *zap.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Создаем ResponseWriter, который перехватывает статус код
			rw := &responseWriter{ResponseWriter: w}

			next.ServeHTTP(rw, r)

			// Если статус код >= 400, возвращаем ошибку в формате JSON
			if rw.status >= 400 {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(rw.status)

				response := ErrorResponse{
					Error: http.StatusText(rw.status),
					Code:  rw.status,
				}

				// Если есть тело ответа, используем его как сообщение
				if rw.body != nil {
					response.Message = string(rw.body)
				}

				json.NewEncoder(w).Encode(response)
			}
		})
	}
}

// responseWriter перехватывает статус код и тело ответа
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
