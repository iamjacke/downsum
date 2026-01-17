package model

import (
	"context"
	"time"

	"golang.org/x/oauth2"
)

// YouTubeToken represents YouTube OAuth tokens for a user
type YouTubeToken struct {
	ID           int64     `db:"id" json:"id"`
	UserID       int64     `db:"user_id" json:"user_id"`
	AccessToken  string    `db:"access_token" json:"-"` // Never expose in JSON
	RefreshToken string    `db:"refresh_token" json:"-"` // Never expose in JSON
	TokenType    string    `db:"token_type" json:"token_type"`
	Expiry       time.Time `db:"expiry" json:"expiry"`
	Scopes       string    `db:"scopes" json:"scopes"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
}

// ToOAuth2Token converts YouTubeToken to oauth2.Token
func (t *YouTubeToken) ToOAuth2Token() *oauth2.Token {
	return &oauth2.Token{
		AccessToken:  t.AccessToken,
		RefreshToken: t.RefreshToken,
		TokenType:    t.TokenType,
		Expiry:       t.Expiry,
	}
}

// FromOAuth2Token creates YouTubeToken from oauth2.Token
func FromOAuth2Token(userID int64, token *oauth2.Token, scopes string) *YouTubeToken {
	return &YouTubeToken{
		UserID:       userID,
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		TokenType:    token.TokenType,
		Expiry:       token.Expiry,
		Scopes:       scopes,
	}
}

// IsExpired checks if the token is expired
func (t *YouTubeToken) IsExpired() bool {
	return time.Now().After(t.Expiry)
}

// YouTubeTokenRepository defines the interface for YouTube token data access
type YouTubeTokenRepository interface {
	Create(ctx context.Context, token *YouTubeToken) error
	GetByUserID(ctx context.Context, userID int64) (*YouTubeToken, error)
	Update(ctx context.Context, token *YouTubeToken) error
	Upsert(ctx context.Context, token *YouTubeToken) error
	Delete(ctx context.Context, userID int64) error
}

// YouTubeTokenService defines the interface for YouTube token business logic
type YouTubeTokenService interface {
	SaveToken(ctx context.Context, userID int64, token *oauth2.Token, scopes string) error
	GetToken(ctx context.Context, userID int64) (*oauth2.Token, error)
	GetValidToken(ctx context.Context, userID int64) (*oauth2.Token, error)
	RefreshToken(ctx context.Context, userID int64) (*oauth2.Token, error)
	DeleteToken(ctx context.Context, userID int64) error
	HasValidToken(ctx context.Context, userID int64) bool
}
