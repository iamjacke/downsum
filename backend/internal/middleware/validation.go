package middleware

import (
	"encoding/json"
	"net/http"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"go.uber.org/zap"
)

// Validator defines the interface for request validation
type Validator interface {
	Validate() error
}

// ValidationMiddleware validates the incoming request
func ValidationMiddleware(logger *zap.Logger, validator Validator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Decode the request body
			if err := json.NewDecoder(r.Body).Decode(validator); err != nil {
				logger.Error("failed to decode request body",
					zap.Error(err),
					zap.String("path", r.URL.Path),
				)

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(ErrorResponse{
					Error:   "Bad Request",
					Code:    http.StatusBadRequest,
					Message: "Invalid request body",
				})

				return
			}

			// Validate the request
			if err := validator.Validate(); err != nil {
				logger.Error("validation failed",
					zap.Error(err),
					zap.String("path", r.URL.Path),
				)

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(ErrorResponse{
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

// FetchRequest represents the request structure for fetching subtitles
type FetchRequest struct {
	VideoID string `json:"video_id"`
}

// Validate checks the validity of the request
func (r *FetchRequest) Validate() error {
	return validation.ValidateStruct(r,
		validation.Field(&r.VideoID,
			validation.Required.Error("video_id is required"),
			validation.Length(5, 64).Error("video_id must be between 5 and 64 characters"),
		),
	)
}
