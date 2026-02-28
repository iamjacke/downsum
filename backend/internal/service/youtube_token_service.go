package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Jacke/downsum/internal/model"
	"go.uber.org/zap"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

// YouTubeTokenService handles YouTube OAuth token management
type YouTubeTokenService struct {
	repo         model.YouTubeTokenRepository
	oauth2Config *oauth2.Config
	logger       *zap.Logger
}

// NewYouTubeTokenService creates a new YouTubeTokenService
func NewYouTubeTokenService(
	repo model.YouTubeTokenRepository,
	clientID, clientSecret, redirectURL string,
	logger *zap.Logger,
) *YouTubeTokenService {
	return &YouTubeTokenService{
		repo: repo,
		oauth2Config: &oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURL,
			Scopes: []string{
				"https://www.googleapis.com/auth/youtube",
			},
			Endpoint: google.Endpoint,
		},
		logger: logger,
	}
}

// SaveToken saves YouTube OAuth token for a user
func (s *YouTubeTokenService) SaveToken(ctx context.Context, userID int64, token *oauth2.Token, scopes string) error {
	ytToken := model.FromOAuth2Token(userID, token, scopes)
	return s.repo.Upsert(ctx, ytToken)
}

// GetToken retrieves YouTube OAuth token for a user (may be expired)
func (s *YouTubeTokenService) GetToken(ctx context.Context, userID int64) (*oauth2.Token, error) {
	ytToken, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get YouTube token: %w", err)
	}

	if ytToken == nil {
		return nil, nil
	}

	return ytToken.ToOAuth2Token(), nil
}

// GetValidToken retrieves a valid (non-expired) YouTube OAuth token, refreshing if needed
func (s *YouTubeTokenService) GetValidToken(ctx context.Context, userID int64) (*oauth2.Token, error) {
	ytToken, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get YouTube token: %w", err)
	}

	if ytToken == nil {
		return nil, fmt.Errorf("no YouTube token found for user %d", userID)
	}

	oauth2Token := ytToken.ToOAuth2Token()

	// Check if token is expired or about to expire (within 5 minutes)
	if time.Now().Add(5 * time.Minute).After(ytToken.Expiry) {
		s.logger.Debug("YouTube token expired or expiring soon, refreshing",
			zap.Int64("userID", userID),
			zap.Time("expiry", ytToken.Expiry))

		refreshedToken, err := s.refreshTokenInternal(ctx, userID, oauth2Token, ytToken.Scopes)
		if err != nil {
			return nil, fmt.Errorf("failed to refresh YouTube token: %w", err)
		}

		return refreshedToken, nil
	}

	return oauth2Token, nil
}

// RefreshToken refreshes the YouTube OAuth token for a user
func (s *YouTubeTokenService) RefreshToken(ctx context.Context, userID int64) (*oauth2.Token, error) {
	ytToken, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get YouTube token: %w", err)
	}

	if ytToken == nil {
		return nil, fmt.Errorf("no YouTube token found for user %d", userID)
	}

	return s.refreshTokenInternal(ctx, userID, ytToken.ToOAuth2Token(), ytToken.Scopes)
}

// refreshTokenInternal handles the actual token refresh
func (s *YouTubeTokenService) refreshTokenInternal(ctx context.Context, userID int64, token *oauth2.Token, scopes string) (*oauth2.Token, error) {
	tokenSource := s.oauth2Config.TokenSource(ctx, token)

	newToken, err := tokenSource.Token()
	if err != nil {
		return nil, fmt.Errorf("failed to refresh token: %w", err)
	}

	// Save the new token
	if err := s.SaveToken(ctx, userID, newToken, scopes); err != nil {
		s.logger.Error("Failed to save refreshed YouTube token",
			zap.Int64("userID", userID),
			zap.Error(err))
		// Don't return error - token is still valid for this request
	}

	s.logger.Debug("YouTube token refreshed successfully",
		zap.Int64("userID", userID),
		zap.Time("newExpiry", newToken.Expiry))

	return newToken, nil
}

// DeleteToken deletes the YouTube OAuth token for a user
func (s *YouTubeTokenService) DeleteToken(ctx context.Context, userID int64) error {
	return s.repo.Delete(ctx, userID)
}

// HasValidToken checks if user has a valid YouTube token
func (s *YouTubeTokenService) HasValidToken(ctx context.Context, userID int64) bool {
	ytToken, err := s.repo.GetByUserID(ctx, userID)
	if err != nil || ytToken == nil {
		return false
	}
	// Consider token valid if it has a refresh token (can be refreshed) or is not expired
	return ytToken.RefreshToken != "" || !ytToken.IsExpired()
}

// GetOAuth2Config returns the OAuth2 config for YouTube
func (s *YouTubeTokenService) GetOAuth2Config() *oauth2.Config {
	return s.oauth2Config
}

// GetScopesString returns the scopes as a space-separated string
func (s *YouTubeTokenService) GetScopesString() string {
	return strings.Join(s.oauth2Config.Scopes, " ")
}
