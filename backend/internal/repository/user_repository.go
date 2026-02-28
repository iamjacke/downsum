package repository

import (
	"database/sql"
	"time"

	"github.com/Jacke/downsum/internal/model"
	"github.com/jmoiron/sqlx"
)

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

// SetRefreshToken stores the refresh token for a user
func (r *UserRepository) SetRefreshToken(userID int64, token string) error {
	// Store the token without encryption for debugging simplicity
	_, err := r.db.Exec("UPDATE users SET refresh_token = ?, updated_at = ? WHERE id = ?", token, time.Now(), userID)
	return err
}

// CompareAndSwapRefreshToken atomically replaces oldToken with newToken.
// Returns (true, nil) on success, (false, nil) if oldToken didn't match (concurrent rotation).
func (r *UserRepository) CompareAndSwapRefreshToken(userID int64, oldToken, newToken string) (bool, error) {
	res, err := r.db.Exec(
		"UPDATE users SET refresh_token = ?, updated_at = ? WHERE id = ? AND refresh_token = ?",
		newToken, time.Now(), userID, oldToken,
	)
	if err != nil {
		return false, err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}

	return n > 0, nil
}

// GetRefreshToken returns the refresh token for a user
func (r *UserRepository) GetRefreshToken(userID int64) (string, error) {
	var token sql.NullString

	err := r.db.Get(&token, "SELECT refresh_token FROM users WHERE id = ?", userID)
	if err != nil {
		return "", err
	}

	if !token.Valid {
		return "", nil
	}

	return token.String, nil
}

// ListAll returns all users with pagination
func (r *UserRepository) ListAll(limit, offset int) ([]*model.User, error) {
	var users []*model.User

	query := "SELECT * FROM users ORDER BY id LIMIT ? OFFSET ?"

	err := r.db.Select(&users, query, limit, offset)
	if err != nil {
		return nil, err
	}

	return users, nil
}

// Count returns the total number of users
func (r *UserRepository) Count() (int, error) {
	var count int

	err := r.db.Get(&count, "SELECT COUNT(*) FROM users")
	if err != nil {
		return 0, err
	}

	return count, nil
}
