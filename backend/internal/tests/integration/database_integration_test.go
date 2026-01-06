//go:build integration

// Package integration contains integration tests for the DownSum backend.
// These tests verify end-to-end functionality with real dependencies like databases and HTTP servers.
//
// Run integration tests:
//
//	go test -tags=integration ./internal/tests/integration/...
//
// Run all tests including integration:
//
//	go test -tags=integration ./...
package integration

import (
	"fmt"
	"testing"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestIntegrationDatabaseSetup verifies that the test database setup works correctly
func TestIntegrationDatabaseSetup(t *testing.T) {
	// Arrange
	testDB := SetupTestDB(t)

	// Act - Query database schema
	var count int
	err := testDB.DB.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table'").Scan(&count)

	// Assert
	require.NoError(t, err)
	assert.Greater(t, count, 0, "Database should have tables after migrations")
}

// TestIntegrationDatabaseMigrations verifies all migrations run successfully
func TestIntegrationDatabaseMigrations(t *testing.T) {
	// Arrange
	testDB := SetupTestDB(t)

	// Act - Check that all expected tables exist
	expectedTables := []string{
		"subtitles",
		"summaries",
		"users",
		"prompt_templates",
		"user_settings",
		"subtitle_files",
		"subtitle_progress",
	}

	// Assert
	for _, table := range expectedTables {
		var exists int
		err := testDB.DB.QueryRow(
			"SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?",
			table,
		).Scan(&exists)
		require.NoError(t, err)
		assert.Equal(t, 1, exists, "Table %s should exist", table)
	}
}

// TestIntegrationSubtitleRepository_CreateAndGet tests creating and retrieving subtitles
func TestIntegrationSubtitleRepository_CreateAndGet(t *testing.T) {
	// Arrange
	testDB := SetupTestDB(t)
	ctx := TestContext(t)
	repo := repository.NewSQLiteSubtitleRepository(testDB.DB)

	metadata := &model.SubtitleMetadata{
		VideoID:   "test-video-123",
		Title:     "Test Video Title",
		Author:    "Test Author",
		AuthorURL: "https://example.com/author",
		URL:       "https://youtube.com/watch?v=test-video-123",
		Thumbnail: "https://example.com/thumb.jpg",
	}

	// Act - Save subtitle metadata
	err := repo.SaveSubtitleMetadata(ctx, metadata)
	require.NoError(t, err)

	// Assert - Retrieve subtitle
	retrieved, err := repo.GetSubtitle(ctx, "test-video-123")
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, "test-video-123", retrieved.VideoID)
	assert.Equal(t, "Test Video Title", retrieved.Title)
	assert.Equal(t, "Test Author", retrieved.Author)
}

// TestIntegrationSubtitleRepository_UpdateSubtitle tests updating subtitle metadata
func TestIntegrationSubtitleRepository_UpdateSubtitle(t *testing.T) {
	// Arrange
	testDB := SetupTestDB(t)
	ctx := TestContext(t)
	repo := repository.NewSQLiteSubtitleRepository(testDB.DB)

	metadata := &model.SubtitleMetadata{
		VideoID: "test-video-456",
		Title:   "Original Title",
		Author:  "Original Author",
	}

	err := repo.SaveSubtitleMetadata(ctx, metadata)
	require.NoError(t, err)

	// Act - Update subtitle
	metadata.Title = "Updated Title"
	metadata.Author = "Updated Author"
	err = repo.SaveSubtitleMetadata(ctx, metadata)
	require.NoError(t, err)

	// Assert - Verify update
	retrieved, err := repo.GetSubtitle(ctx, "test-video-456")
	require.NoError(t, err)
	assert.Equal(t, "Updated Title", retrieved.Title)
	assert.Equal(t, "Updated Author", retrieved.Author)
}

// TestIntegrationSubtitleRepository_DeleteSubtitle tests deleting subtitles
func TestIntegrationSubtitleRepository_DeleteSubtitle(t *testing.T) {
	// Arrange
	testDB := SetupTestDB(t)
	ctx := TestContext(t)
	repo := repository.NewSQLiteSubtitleRepository(testDB.DB)

	metadata := &model.SubtitleMetadata{
		VideoID: "test-video-789",
		Title:   "To Be Deleted",
	}

	err := repo.SaveSubtitleMetadata(ctx, metadata)
	require.NoError(t, err)

	// Verify it exists
	AssertSubtitleExists(t, testDB.DB, "test-video-789")

	// Act - Delete subtitle
	err = repo.DeleteSubtitle(ctx, "test-video-789")
	require.NoError(t, err)

	// Assert - Verify deletion
	AssertSubtitleNotExists(t, testDB.DB, "test-video-789")
}

// TestIntegrationSubtitleRepository_GetSubtitles tests listing all subtitles
func TestIntegrationSubtitleRepository_GetSubtitles(t *testing.T) {
	// Arrange
	testDB := SetupTestDB(t)
	ctx := TestContext(t)
	repo := repository.NewSQLiteSubtitleRepository(testDB.DB)

	// Create multiple subtitles
	for i := 1; i <= 5; i++ {
		metadata := &model.SubtitleMetadata{
			VideoID: fmt.Sprintf("video-%d", i),
			Title:   fmt.Sprintf("Video Title %d", i),
		}
		err := repo.SaveSubtitleMetadata(ctx, metadata)
		require.NoError(t, err)
	}

	// Act - Get all subtitles
	subtitles, err := repo.GetSubtitles(ctx)

	// Assert
	require.NoError(t, err)
	require.Len(t, subtitles, 5)
	assert.Equal(t, "video-1", subtitles[0].VideoID)
	assert.Equal(t, "Video Title 1", subtitles[0].Title)
}

// TestIntegrationSubtitleRepository_GetSubtitleNotFound tests error handling for non-existent subtitle
func TestIntegrationSubtitleRepository_GetSubtitleNotFound(t *testing.T) {
	// Arrange
	testDB := SetupTestDB(t)
	ctx := TestContext(t)
	repo := repository.NewSQLiteSubtitleRepository(testDB.DB)

	// Act - Try to get non-existent subtitle
	subtitle, err := repo.GetSubtitle(ctx, "non-existent-video")

	// Assert
	require.Error(t, err)
	assert.Nil(t, subtitle)
}

// TestIntegrationUserRepository_CreateAndGet tests user creation and retrieval
func TestIntegrationUserRepository_CreateAndGet(t *testing.T) {
	// Arrange
	testDB := SetupTestDB(t)
	repo := repository.NewUserRepository(testDB.DB)

	user := &model.User{
		Email:    "test@example.com",
		Name:     "Test User",
		Picture:  "https://example.com/pic.jpg",
		GoogleID: "google-123",
	}

	// Act - Create user
	err := repo.Create(user)
	require.NoError(t, err)
	assert.NotZero(t, user.ID, "User ID should be set after creation")

	// Assert - Get user
	retrieved, err := repo.GetByEmail("test@example.com")
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, "test@example.com", retrieved.Email)
	assert.Equal(t, "Test User", retrieved.Name)
}

// TestIntegrationUserRepository_GetUserByID tests retrieving user by ID
func TestIntegrationUserRepository_GetUserByID(t *testing.T) {
	// Arrange
	testDB := SetupTestDB(t)
	repo := repository.NewUserRepository(testDB.DB)

	userID := SeedTestUser(t, testDB.DB, "user@example.com", "User Name")

	// Act - Get user by ID
	user, err := repo.GetByID(userID)

	// Assert
	require.NoError(t, err)
	require.NotNil(t, user)
	assert.Equal(t, userID, user.ID)
	assert.Equal(t, "user@example.com", user.Email)
}

// TestIntegrationUserRepository_UpdateUser tests updating user information
func TestIntegrationUserRepository_UpdateUser(t *testing.T) {
	// Arrange
	testDB := SetupTestDB(t)
	repo := repository.NewUserRepository(testDB.DB)

	user := &model.User{
		Email:   "update@example.com",
		Name:    "Original Name",
		Picture: "https://example.com/old.jpg",
	}

	err := repo.Create(user)
	require.NoError(t, err)

	// Act - Update user
	user.Name = "Updated Name"
	user.Picture = "https://example.com/new.jpg"
	err = repo.Update(user)
	require.NoError(t, err)

	// Assert - Verify update
	retrieved, err := repo.GetByID(user.ID)
	require.NoError(t, err)
	assert.Equal(t, "Updated Name", retrieved.Name)
	assert.Equal(t, "https://example.com/new.jpg", retrieved.Picture)
}

// TestIntegrationPromptTemplateRepository_CreateAndGet tests prompt template operations
func TestIntegrationPromptTemplateRepository_CreateAndGet(t *testing.T) {
	// Arrange
	testDB := SetupTestDB(t)
	ctx := TestContext(t)
	repo := repository.NewPromptTemplateRepository(testDB.DB)

	template := &model.PromptTemplate{
		Name:    "test-template",
		Content: "Summarize this text: {{.Content}}",
	}

	// Act - Create template
	err := repo.Create(ctx, template)
	require.NoError(t, err)
	assert.NotZero(t, template.ID, "Template ID should be set after creation")

	// Assert - Get template
	retrieved, err := repo.Get(ctx, template.ID)
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, "test-template", retrieved.Name)
	assert.Equal(t, "Summarize this text: {{.Content}}", retrieved.Content)
}

// TestIntegrationPromptTemplateRepository_List tests retrieving templates list
func TestIntegrationPromptTemplateRepository_List(t *testing.T) {
	// Arrange
	testDB := SetupTestDB(t)
	ctx := TestContext(t)
	repo := repository.NewPromptTemplateRepository(testDB.DB)

	templateID := SeedTestPromptTemplate(t, testDB.DB, "common", "Common summary prompt")

	// Act - List templates
	templates, err := repo.List(ctx)

	// Assert
	require.NoError(t, err)
	require.NotEmpty(t, templates)
	found := false
	for _, template := range templates {
		if template.ID == templateID {
			found = true
			assert.Equal(t, "common", template.Name)
			break
		}
	}
	assert.True(t, found, "Template should be found in list")
}

// TestIntegrationTransactions tests database transaction handling
func TestIntegrationTransactions(t *testing.T) {
	// Arrange
	testDB := SetupTestDB(t)
	ctx := TestContext(t)

	// Act - Start transaction
	tx, err := testDB.DB.BeginTxx(ctx, nil)
	require.NoError(t, err)

	// Insert data
	_, err = tx.Exec("INSERT INTO subtitles (video_id, title, user_id) VALUES (?, ?, ?)", "tx-video", "TX Test", 1)
	require.NoError(t, err)

	// Rollback
	err = tx.Rollback()
	require.NoError(t, err)

	// Assert - Data should not exist after rollback
	AssertSubtitleNotExists(t, testDB.DB, "tx-video")
}

// TestIntegrationConcurrentAccess tests concurrent database access
func TestIntegrationConcurrentAccess(t *testing.T) {
	// Arrange
	testDB := SetupTestDB(t)
	ctx := TestContext(t)
	repo := repository.NewSQLiteSubtitleRepository(testDB.DB)

	// Act - Create subtitles concurrently
	const numGoroutines = 10
	done := make(chan bool, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func(index int) {
			metadata := &model.SubtitleMetadata{
				VideoID: fmt.Sprintf("concurrent-%d", index),
				Title:   fmt.Sprintf("Concurrent Video %d", index),
			}
			err := repo.SaveSubtitleMetadata(ctx, metadata)
			require.NoError(t, err)
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < numGoroutines; i++ {
		<-done
	}

	// Assert - All subtitles should exist
	subtitles, err := repo.GetSubtitles(ctx)
	require.NoError(t, err)
	assert.Len(t, subtitles, numGoroutines)
}
