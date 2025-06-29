package repository

import (
	"database/sql"
	"os"
	"time"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/utils"
	"github.com/jmoiron/sqlx"
)

var refreshTokenKey = []byte(os.Getenv("REFRESH_TOKEN_SECRET"))

// UserRepository implements model.UserRepository
type UserRepository struct {
	db *sqlx.DB
}

// NewUserRepository creates a new UserRepository
func NewUserRepository(db *sqlx.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create creates a new user
func (r *UserRepository) Create(user *model.User) error {
	query := `
		INSERT INTO users (email, name, picture, google_id, role, created_at, updated_at, refresh_token)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`
	result, err := r.db.Exec(query,
		user.Email,
		user.Name,
		user.Picture,
		user.GoogleID,
		user.Role,
		time.Now(),
		time.Now(),
		user.RefreshToken,
	)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	user.ID = id
	return nil
}

// GetByID gets a user by ID
func (r *UserRepository) GetByID(id int64) (*model.User, error) {
	var user model.User
	err := r.db.Get(&user, "SELECT * FROM users WHERE id = ?", id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetByEmail gets a user by email
func (r *UserRepository) GetByEmail(email string) (*model.User, error) {
	var user model.User
	err := r.db.Get(&user, "SELECT * FROM users WHERE email = ?", email)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetByGoogleID gets a user by Google ID
func (r *UserRepository) GetByGoogleID(googleID string) (*model.User, error) {
	var user model.User
	err := r.db.Get(&user, "SELECT * FROM users WHERE google_id = ?", googleID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// Update updates a user
func (r *UserRepository) Update(user *model.User) error {
	query := `
		UPDATE users
		SET email = ?, name = ?, picture = ?, google_id = ?, role = ?, updated_at = ?, refresh_token = ?
		WHERE id = ?
	`
	_, err := r.db.Exec(query,
		user.Email,
		user.Name,
		user.Picture,
		user.GoogleID,
		user.Role,
		time.Now(),
		user.RefreshToken,
		user.ID,
	)
	return err
}

// Delete deletes a user
func (r *UserRepository) Delete(id int64) error {
	_, err := r.db.Exec("DELETE FROM users WHERE id = ?", id)
	return err
}

// SetRefreshToken сохраняет refresh токен пользователя
func (r *UserRepository) SetRefreshToken(userID int64, token string) error {
	enc, err := utils.EncryptAES(refreshTokenKey, token)
	if err != nil {
		return err
	}
	_, err = r.db.Exec("UPDATE users SET refresh_token = ?, updated_at = ? WHERE id = ?", enc, time.Now(), userID)
	return err
}

// GetRefreshToken возвращает refresh токен пользователя
func (r *UserRepository) GetRefreshToken(userID int64) (string, error) {
	var token sql.NullString
	err := r.db.Get(&token, "SELECT refresh_token FROM users WHERE id = ?", userID)
	if err != nil {
		return "", err
	}
	if !token.Valid {
		return "", nil
	}
	plain, err := utils.DecryptAES(refreshTokenKey, token.String)
	if err != nil {
		return "", err
	}
	return plain, nil
}
