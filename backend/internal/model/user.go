package model

import (
	"time"
)

// User represents a user in the system
type User struct {
	ID           int64     `db:"id" json:"-"`
	Email        string    `db:"email" json:"email"`
	Name         string    `db:"name" json:"name"`
	Picture      string    `db:"picture" json:"picture"`
	GoogleID     string    `db:"google_id" json:"google_id"`
	Role         string    `db:"role" json:"-"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
	RefreshToken string    `db:"refresh_token" json:"-"`
}

// UserRepository defines the interface for user data access
type UserRepository interface {
	Create(user *User) error
	GetByID(id int64) (*User, error)
	GetByEmail(email string) (*User, error)
	GetByGoogleID(googleID string) (*User, error)
	Update(user *User) error
	Delete(id int64) error
	SetRefreshToken(userID int64, token string) error
	GetRefreshToken(userID int64) (string, error)
	// CompareAndSwapRefreshToken atomically replaces oldToken with newToken.
	// Returns (true, nil) on success, (false, nil) if oldToken didn't match.
	CompareAndSwapRefreshToken(userID int64, oldToken, newToken string) (bool, error)
}

// UserService defines the interface for user business logic
type UserService interface {
	GetOrCreateUser(email, name, picture, googleID string) (*User, error)
	GetUserByID(id int64) (*User, error)
	GetUserByEmail(email string) (*User, error)
	UpdateUser(user *User) error
	DeleteUser(id int64) error
	SetRefreshToken(userID int64, token string) error
	GetRefreshToken(userID int64) (string, error)
	// CompareAndSwapRefreshToken atomically replaces oldToken with newToken.
	// Returns (true, nil) on success, (false, nil) if oldToken didn't match.
	CompareAndSwapRefreshToken(userID int64, oldToken, newToken string) (bool, error)
}

// UserStats represents statistics about user activity
// @Description User statistics including subtitles and summaries counts
type UserStats struct {
	TotalSubtitles    int `json:"total_subtitles" example:"42"`
	TotalSummaries    int `json:"total_summaries" example:"15"`
	PendingSubtitles  int `json:"pending_subtitles" example:"2"`
	CompletedToday    int `json:"completed_today" example:"5"`
	LastActivityAt    *time.Time `json:"last_activity_at,omitempty" example:"2024-01-10T15:04:05Z"`
}

// UserProfileResponse represents a user profile with statistics
// @Description User profile information with activity statistics
type UserProfileResponse struct {
	ID        int64      `json:"id" example:"1"`
	Email     string     `json:"email" example:"user@example.com"`
	Name      string     `json:"name" example:"John Doe"`
	Picture   string     `json:"picture" example:"https://example.com/avatar.jpg"`
	Role      string     `json:"role" example:"user"`
	CreatedAt time.Time  `json:"created_at" example:"2024-01-01T00:00:00Z"`
	UpdatedAt time.Time  `json:"updated_at" example:"2024-01-10T15:04:05Z"`
	Stats     UserStats  `json:"stats"`
}
