package middleware

import (
	"encoding/json"
	"net/http"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"go.uber.org/zap"
)

// Validator определяет интерфейс для валидации
type Validator interface {
	Validate() error
}

// ValidationMiddleware проверяет валидность запроса
func ValidationMiddleware(logger *zap.Logger, validator Validator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Декодируем тело запроса
			if err := json.NewDecoder(r.Body).Decode(validator); err != nil {
				logger.Error("failed to decode request body",
					zap.Error(err),
					zap.String("path", r.URL.Path),
				)

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(ErrorResponse{
					Error:   "Bad Request",
					Code:    http.StatusBadRequest,
					Message: "Invalid request body",
				})
				return
			}

			// Валидируем запрос
			if err := validator.Validate(); err != nil {
				logger.Error("validation failed",
					zap.Error(err),
					zap.String("path", r.URL.Path),
				)

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(ErrorResponse{
					Error:   "Validation Error",
					Code:    http.StatusBadRequest,
					Message: err.Error(),
				})
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// FetchRequest представляет структуру запроса для получения субтитров
type FetchRequest struct {
	VideoID string `json:"video_id"`
}

// Validate проверяет валидность запроса
func (r *FetchRequest) Validate() error {
	return validation.ValidateStruct(r,
		validation.Field(&r.VideoID,
			validation.Required.Error("video_id is required"),
			validation.Length(5, 64).Error("video_id must be between 5 and 64 characters"),
		),
	)
}
