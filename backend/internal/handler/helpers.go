package handler

import (
	"context"
	"errors"
)

// ErrUserIDNotFound возвращается когда user_id отсутствует в контексте.
var ErrUserIDNotFound = errors.New("user_id not found in context")

// ErrInvalidUserID возвращается когда user_id имеет неправильный тип.
var ErrInvalidUserID = errors.New("user_id has invalid type")

// GetUserIDFromContext безопасно извлекает user_id из контекста.
// Возвращает ошибку если user_id отсутствует или имеет неправильный тип.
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
