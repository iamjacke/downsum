package service

import (
	"context"
	"fmt"

	"go.uber.org/zap"
	"golang.org/x/oauth2"
	"google.golang.org/api/option"
	"google.golang.org/api/youtube/v3"
)

// PlaylistService handles YouTube playlist operations
type PlaylistService struct {
	tokenService *YouTubeTokenService
	logger       *zap.Logger
}

// NewPlaylistService creates a new PlaylistService
func NewPlaylistService(tokenService *YouTubeTokenService, logger *zap.Logger) *PlaylistService {
	return &PlaylistService{
		tokenService: tokenService,
		logger:       logger,
	}
}

// Playlist represents a YouTube playlist
type Playlist struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	ThumbnailURL string `json:"thumbnail_url"`
	VideoCount   int64  `json:"video_count"`
	PrivacyStatus string `json:"privacy_status"`
}

// PlaylistItem represents a video in a playlist
type PlaylistItem struct {
	ID           string `json:"id"`
	VideoID      string `json:"video_id"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	ThumbnailURL string `json:"thumbnail_url"`
	Position     int64  `json:"position"`
	ChannelTitle string `json:"channel_title"`
	PublishedAt  string `json:"published_at"`
}

// PlaylistsResponse represents a paginated list of playlists
type PlaylistsResponse struct {
	Items         []Playlist `json:"items"`
	NextPageToken string     `json:"next_page_token,omitempty"`
	TotalResults  int64      `json:"total_results"`
}

// PlaylistItemsResponse represents a paginated list of playlist items
type PlaylistItemsResponse struct {
	Items         []PlaylistItem `json:"items"`
	NextPageToken string         `json:"next_page_token,omitempty"`
	TotalResults  int64          `json:"total_results"`
}

// getYouTubeClient creates a YouTube client using user's OAuth token
func (s *PlaylistService) getYouTubeClient(ctx context.Context, userID int64) (*youtube.Service, error) {
	token, err := s.tokenService.GetValidToken(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get YouTube token: %w", err)
	}

	if token == nil {
		return nil, fmt.Errorf("no YouTube token found for user %d", userID)
	}

	// Create OAuth2 token source
	tokenSource := oauth2.StaticTokenSource(token)
	httpClient := oauth2.NewClient(ctx, tokenSource)

	// Create YouTube service with user's token
	ytService, err := youtube.NewService(ctx, option.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("failed to create YouTube service: %w", err)
	}

	return ytService, nil
}

// GetUserPlaylists retrieves playlists for the authenticated user
func (s *PlaylistService) GetUserPlaylists(ctx context.Context, userID int64, pageToken string, maxResults int64) (*PlaylistsResponse, error) {
	ytService, err := s.getYouTubeClient(ctx, userID)
	if err != nil {
		return nil, err
	}

	if maxResults <= 0 || maxResults > 50 {
		maxResults = 25
	}

	call := ytService.Playlists.List([]string{"snippet", "contentDetails", "status"}).
		Mine(true).
		MaxResults(maxResults)

	if pageToken != "" {
		call = call.PageToken(pageToken)
	}

	response, err := call.Do()
	if err != nil {
		s.logger.Error("Failed to get user playlists", zap.Error(err), zap.Int64("userID", userID))
		return nil, fmt.Errorf("failed to get playlists: %w", err)
	}

	playlists := make([]Playlist, 0, len(response.Items))
	for _, item := range response.Items {
		thumbnailURL := ""

		if item.Snippet.Thumbnails != nil {
			if item.Snippet.Thumbnails.Medium != nil {
				thumbnailURL = item.Snippet.Thumbnails.Medium.Url
			} else if item.Snippet.Thumbnails.Default != nil {
				thumbnailURL = item.Snippet.Thumbnails.Default.Url
			}
		}

		playlists = append(playlists, Playlist{
			ID:            item.Id,
			Title:         item.Snippet.Title,
			Description:   item.Snippet.Description,
			ThumbnailURL:  thumbnailURL,
			VideoCount:    item.ContentDetails.ItemCount,
			PrivacyStatus: item.Status.PrivacyStatus,
		})
	}

	return &PlaylistsResponse{
		Items:         playlists,
		NextPageToken: response.NextPageToken,
		TotalResults:  response.PageInfo.TotalResults,
	}, nil
}

// GetPlaylistItems retrieves items from a specific playlist
func (s *PlaylistService) GetPlaylistItems(ctx context.Context, userID int64, playlistID string, pageToken string, maxResults int64) (*PlaylistItemsResponse, error) {
	ytService, err := s.getYouTubeClient(ctx, userID)
	if err != nil {
		return nil, err
	}

	if maxResults <= 0 || maxResults > 50 {
		maxResults = 20
	}

	s.logger.Debug("Fetching playlist items",
		zap.String("playlistID", playlistID),
		zap.Int64("maxResults", maxResults),
		zap.String("pageToken", pageToken))

	call := ytService.PlaylistItems.List([]string{"snippet", "contentDetails"}).
		PlaylistId(playlistID).
		MaxResults(maxResults)

	if pageToken != "" {
		call = call.PageToken(pageToken)
	}

	response, err := call.Do()
	if err != nil {
		s.logger.Error("Failed to get playlist items",
			zap.Error(err),
			zap.Int64("userID", userID),
			zap.String("playlistID", playlistID))

		return nil, fmt.Errorf("failed to get playlist items: %w", err)
	}

	s.logger.Info("Playlist items API response",
		zap.String("playlistID", playlistID),
		zap.Int("itemsCount", len(response.Items)),
		zap.Int64("totalResults", response.PageInfo.TotalResults),
		zap.String("nextPageToken", response.NextPageToken))

	items := make([]PlaylistItem, 0, len(response.Items))
	for _, item := range response.Items {
		thumbnailURL := ""

		if item.Snippet.Thumbnails != nil {
			if item.Snippet.Thumbnails.Medium != nil {
				thumbnailURL = item.Snippet.Thumbnails.Medium.Url
			} else if item.Snippet.Thumbnails.Default != nil {
				thumbnailURL = item.Snippet.Thumbnails.Default.Url
			}
		}

		items = append(items, PlaylistItem{
			ID:           item.Id,
			VideoID:      item.ContentDetails.VideoId,
			Title:        item.Snippet.Title,
			Description:  item.Snippet.Description,
			ThumbnailURL: thumbnailURL,
			Position:     item.Snippet.Position,
			ChannelTitle: item.Snippet.ChannelTitle,
			PublishedAt:  item.ContentDetails.VideoPublishedAt,
		})
	}

	return &PlaylistItemsResponse{
		Items:         items,
		NextPageToken: response.NextPageToken,
		TotalResults:  response.PageInfo.TotalResults,
	}, nil
}

// GetWatchLater retrieves items from user's Watch Later playlist
// NOTE: YouTube deprecated Watch Later API access in 2016. This may not work.
func (s *PlaylistService) GetWatchLater(ctx context.Context, userID int64, maxResults int64) (*PlaylistItemsResponse, error) {
	ytService, err := s.getYouTubeClient(ctx, userID)
	if err != nil {
		return nil, err
	}

	// First, get the user's channel to find Watch Later playlist ID
	channelCall := ytService.Channels.List([]string{"contentDetails"}).Mine(true)

	channelResponse, err := channelCall.Do()
	if err != nil {
		s.logger.Error("Failed to get user channel", zap.Error(err), zap.Int64("userID", userID))
		return nil, fmt.Errorf("failed to get user channel: %w", err)
	}

	if len(channelResponse.Items) == 0 {
		s.logger.Warn("No channel found for user", zap.Int64("userID", userID))
		return nil, fmt.Errorf("no channel found for user")
	}

	channel := channelResponse.Items[0]
	relatedPlaylists := channel.ContentDetails.RelatedPlaylists

	// Log all related playlists for debugging
	s.logger.Info("Channel related playlists",
		zap.Int64("userID", userID),
		zap.String("channelID", channel.Id),
		zap.String("likes", relatedPlaylists.Likes),
		zap.String("uploads", relatedPlaylists.Uploads),
		zap.String("watchHistory", relatedPlaylists.WatchHistory),
		zap.String("watchLater", relatedPlaylists.WatchLater),
	)

	// Get Watch Later playlist ID
	watchLaterID := relatedPlaylists.WatchLater
	if watchLaterID == "" {
		// YouTube deprecated Watch Later API in 2016
		// Try using "WL" as fallback (special playlist ID)
		s.logger.Warn("Watch Later playlist ID is empty, trying WL fallback",
			zap.Int64("userID", userID))

		watchLaterID = "WL"
	}

	s.logger.Info("Fetching Watch Later playlist",
		zap.String("playlistID", watchLaterID),
		zap.Int64("userID", userID),
		zap.Int64("maxResults", maxResults))

	items, err := s.GetPlaylistItems(ctx, userID, watchLaterID, "", maxResults)
	if err != nil {
		s.logger.Error("Failed to get Watch Later items",
			zap.Error(err),
			zap.String("playlistID", watchLaterID),
			zap.Int64("userID", userID))

		return nil, err
	}

	s.logger.Info("Watch Later items fetched",
		zap.Int("itemCount", len(items.Items)),
		zap.Int64("totalResults", items.TotalResults))

	return items, nil
}

// GetLikedVideos retrieves user's liked videos
func (s *PlaylistService) GetLikedVideos(ctx context.Context, userID int64, pageToken string, maxResults int64) (*PlaylistItemsResponse, error) {
	ytService, err := s.getYouTubeClient(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Get the user's channel to find Liked Videos playlist ID
	channelCall := ytService.Channels.List([]string{"contentDetails"}).Mine(true)

	channelResponse, err := channelCall.Do()
	if err != nil {
		s.logger.Error("Failed to get user channel", zap.Error(err), zap.Int64("userID", userID))
		return nil, fmt.Errorf("failed to get user channel: %w", err)
	}

	if len(channelResponse.Items) == 0 {
		return nil, fmt.Errorf("no channel found for user")
	}

	likedID := channelResponse.Items[0].ContentDetails.RelatedPlaylists.Likes
	if likedID == "" {
		likedID = "LL" // Special playlist ID for Liked Videos
	}

	return s.GetPlaylistItems(ctx, userID, likedID, pageToken, maxResults)
}

// HasYouTubeAccess checks if user has valid YouTube token
func (s *PlaylistService) HasYouTubeAccess(ctx context.Context, userID int64) bool {
	return s.tokenService.HasValidToken(ctx, userID)
}
