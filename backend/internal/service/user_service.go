// Package service provides business logic implementation for the application.
package service

import (
	"time"

	"github.com/Jacke/downsum/internal/model"
	"go.uber.org/zap"
)

// UserService implements user-related business logic.
// It handles user creation, retrieval, updates, and deletion operations.
type UserService struct {
	logger *zap.Logger
	repo   model.UserRepository
}

// NewUserService creates a new instance of UserService.
// It requires a logger for logging operations and a repository for data access.
func NewUserService(logger *zap.Logger, repo model.UserRepository) *UserService {
	return &UserService{
		logger: logger,
		repo:   repo,
	}
}

// GetOrCreateUser retrieves an existing user or creates a new one if not found.
// It first tries to find a user by Google ID, then by email.
// If a user is found by email but doesn't have a Google ID, it updates the user with Google information.
// If no user is found, it creates a new user with the provided information.
//
// Parameters:
//   - email: The user's email address
//   - name: The user's display name
//   - picture: URL to the user's profile picture
//   - googleID: The user's Google ID
//
// Returns:
//   - *model.User: The found or created user
//   - error: Any error that occurred during the operation
func (s *UserService) GetOrCreateUser(email, name, picture, googleID string) (*model.User, error) {
	// Try to find user by Google ID first
	user, err := s.repo.GetByGoogleID(googleID)
	if err != nil {
		return nil, err
	}

	if user != nil {
		return user, nil
	}

	// Try to find user by email
	user, err = s.repo.GetByEmail(email)
	if err != nil {
		return nil, err
	}

	if user != nil {
		// Update existing user with Google ID
		user.GoogleID = googleID
		user.Name = name
		user.Picture = picture

		if err := s.repo.Update(user); err != nil {
			return nil, err
		}

		return user, nil
	}

	// Create new user
	// Note: Role is kept for backward compatibility, but actual permissions
	// are now managed via the user_roles table in the RBAC system.
	// The migration automatically assigns the 'user' role to new users.
	user = &model.User{
		Email:    email,
		Name:     name,
		Picture:  picture,
		GoogleID: googleID,
		Role:     "user",
	}
	if err := s.repo.Create(user); err != nil {
		return nil, err
	}

	s.logger.Info("Created new user", zap.Int64("userID", user.ID), zap.String("email", email))

	return user, nil
}

// GetUserByID retrieves a user by their ID.
//
// Parameters:
//   - id: The user's ID
//
// Returns:
//   - *model.User: The found user
//   - error: Any error that occurred during the operation
func (s *UserService) GetUserByID(id int64) (*model.User, error) {
	return s.repo.GetByID(id)
}

// GetUserByEmail retrieves a user by their email address.
//
// Parameters:
//   - email: The user's email address
//
// Returns:
//   - *model.User: The found user
//   - error: Any error that occurred during the operation
func (s *UserService) GetUserByEmail(email string) (*model.User, error) {
	return s.repo.GetByEmail(email)
}

// UpdateUser updates an existing user's information.
// It automatically sets the UpdatedAt timestamp.
//
// Parameters:
//   - user: The user object containing updated information
//
// Returns:
//   - error: Any error that occurred during the operation
func (s *UserService) UpdateUser(user *model.User) error {
	user.UpdatedAt = time.Now()
	return s.repo.Update(user)
}

// DeleteUser removes a user from the system.
//
// Parameters:
//   - id: The ID of the user to delete
//
// Returns:
//   - error: Any error that occurred during the operation
func (s *UserService) DeleteUser(id int64) error {
	return s.repo.Delete(id)
}

// SetRefreshToken stores the refresh token for a user
func (s *UserService) SetRefreshToken(userID int64, token string) error {
	return s.repo.SetRefreshToken(userID, token)
}

// GetRefreshToken returns the refresh token for a user
func (s *UserService) GetRefreshToken(userID int64) (string, error) {
	return s.repo.GetRefreshToken(userID)
}

// CompareAndSwapRefreshToken atomically replaces oldToken with newToken.
// Returns (true, nil) on success, (false, nil) if oldToken didn't match.
func (s *UserService) CompareAndSwapRefreshToken(userID int64, oldToken, newToken string) (bool, error) {
	return s.repo.CompareAndSwapRefreshToken(userID, oldToken, newToken)
}
