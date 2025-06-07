package service

import (
	"time"

	"github.com/Jacke/downsub/internal/models"
	"go.uber.org/zap"
)

// UserService implements models.UserService
type UserService struct {
	logger *zap.Logger
	repo   models.UserRepository
}

// NewUserService creates a new UserService
func NewUserService(logger *zap.Logger, repo models.UserRepository) *UserService {
	return &UserService{
		logger: logger,
		repo:   repo,
	}
}

// GetOrCreateUser gets an existing user or creates a new one
func (s *UserService) GetOrCreateUser(email, name, picture, googleID string) (*models.User, error) {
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
	user = &models.User{
		Email:    email,
		Name:     name,
		Picture:  picture,
		GoogleID: googleID,
		Role:     "user",
	}
	if err := s.repo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

// GetUserByID gets a user by ID
func (s *UserService) GetUserByID(id int64) (*models.User, error) {
	return s.repo.GetByID(id)
}

// GetUserByEmail gets a user by email
func (s *UserService) GetUserByEmail(email string) (*models.User, error) {
	return s.repo.GetByEmail(email)
}

// UpdateUser updates a user
func (s *UserService) UpdateUser(user *models.User) error {
	user.UpdatedAt = time.Now()
	return s.repo.Update(user)
}

// DeleteUser deletes a user
func (s *UserService) DeleteUser(id int64) error {
	return s.repo.Delete(id)
}
