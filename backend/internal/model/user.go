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
}
