package handler

import (
	"context"
	"errors"
)

// ErrUserIDNotFound is returned when user_id is not found in context.
var ErrUserIDNotFound = errors.New("user_id not found in context")

// ErrInvalidUserID is returned when user_id has an invalid type.
var ErrInvalidUserID = errors.New("user_id has invalid type")

// GetUserIDFromContext safely extracts user_id from context.
// Returns an error if user_id is missing or has an invalid type.
func GetUserIDFromContext(ctx context.Context) (int64, error) {
	value := ctx.Value("user_id")
	if value == nil {
		return 0, ErrUserIDNotFound
	}

	userID, ok := value.(int64)
	if !ok {
		return 0, ErrInvalidUserID
	}

	return userID, nil
}
