//go:build integration

package integration

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/Jacke/downsum/config"
	"github.com/Jacke/downsum/internal/db"
	"github.com/jmoiron/sqlx"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest"

	_ "github.com/mattn/go-sqlite3"
)

// TestDB provides a test database connection with automatic cleanup
type TestDB struct {
	DB       *sqlx.DB
	Path     string
	t        *testing.T
	cleanups []func()
}

// SetupTestDB creates a new SQLite test database with all migrations applied
// Use in-memory database by default for speed, or pass dbPath for file-based DB
func SetupTestDB(t *testing.T, dbPath ...string) *TestDB {
	t.Helper()

	var path string
	if len(dbPath) > 0 && dbPath[0] != "" {
		path = dbPath[0]
	} else {
		// Use in-memory database for speed
		path = ":memory:"
	}

	// Open database connection
	sqlDB, err := sql.Open("sqlite3", path)
	require.NoError(t, err, "Failed to open test database")
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)

	// Wrap with sqlx
	dbx := sqlx.NewDb(sqlDB, "sqlite3")
	require.NoError(t, dbx.Ping(), "Failed to ping test database")

	testDB := &TestDB{
		DB:   dbx,
		Path: path,
		t:    t,
	}

	// Register cleanup
	t.Cleanup(func() {
		testDB.Close()
	})

	// Run migrations
	testDB.RunMigrations()

	return testDB
}

// SetupTestDBWithFile creates a test database using a temporary file
func SetupTestDBWithFile(t *testing.T) *TestDB {
	t.Helper()

	// Create temporary directory for DB file
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	return SetupTestDB(t, dbPath)
}

// RunMigrations runs all goose migrations on the test database
func (tdb *TestDB) RunMigrations() {
	tdb.t.Helper()

	// Find migrations directory
	migrationsDir := findMigrationsDir(tdb.t)

	// Set goose dialect
	err := goose.SetDialect("sqlite3")
	require.NoError(tdb.t, err, "Failed to set goose dialect")

	// Run migrations
	err = goose.Up(tdb.DB.DB, migrationsDir)
	require.NoError(tdb.t, err, "Failed to run migrations")
}

// Close closes the database connection and performs cleanup
func (tdb *TestDB) Close() {
	// Run cleanup functions in reverse order
	for i := len(tdb.cleanups) - 1; i >= 0; i-- {
		tdb.cleanups[i]()
	}

	if tdb.DB != nil {
		_ = tdb.DB.Close()
	}
}

// AddCleanup registers a cleanup function to be called when the database is closed
func (tdb *TestDB) AddCleanup(fn func()) {
	tdb.cleanups = append(tdb.cleanups, fn)
}

// Truncate truncates all tables in the database (useful for test isolation)
func (tdb *TestDB) Truncate(tables ...string) {
	tdb.t.Helper()

	for _, table := range tables {
		_, err := tdb.DB.Exec(fmt.Sprintf("DELETE FROM %s", table))
		require.NoError(tdb.t, err, "Failed to truncate table: %s", table)
	}
}

// findMigrationsDir locates the migrations directory relative to the test
func findMigrationsDir(t *testing.T) string {
	t.Helper()

	// Try multiple possible paths
	candidates := []string{
		"../../../../db/migrations",
		"../../../db/migrations",
		"../../db/migrations",
		"../db/migrations",
		"db/migrations",
		"./backend/db/migrations",
	}

	for _, candidate := range candidates {
		absPath, err := filepath.Abs(candidate)
		if err != nil {
			continue
		}

		if info, err := os.Stat(absPath); err == nil && info.IsDir() {
			return absPath
		}
	}

	t.Fatal("Could not find migrations directory")
	return ""
}

// TestConfig provides a test configuration with sensible defaults
type TestConfig struct {
	*config.Config
}

// NewTestConfig creates a new test configuration
func NewTestConfig(t *testing.T) *TestConfig {
	t.Helper()

	cfg := &config.Config{}

	// Server config
	cfg.Server.Port = 0 // Random port for testing
	cfg.Server.ReadTimeout = 30
	cfg.Server.WriteTimeout = 30
	cfg.Server.ShutdownTimeout = 5

	// Database config
	cfg.Database.Path = ":memory:"

	// Storage config
	cfg.Storage.Path = t.TempDir()
	cfg.Storage.CacheTTL = 300
	cfg.Storage.Cache.Capacity = 100
	cfg.Storage.Cache.MaxSizeMB = 10

	// Auth config
	cfg.Auth.SecretKey = "test-secret-key-32-characters-long!!!!!"
	cfg.Auth.RefreshSecret = "test-refresh-secret-32-chars-long!!"
	cfg.Auth.TokenTTL = 900

	// Worker config
	cfg.Worker.PoolSize = 2
	cfg.Worker.MaxRetries = 3

	// S3 config (disabled by default)
	cfg.S3.Region = "us-east-1"
	cfg.S3.Bucket = "test-bucket"
	cfg.S3.Endpoint = ""
	cfg.S3.AccessKeyID = ""
	cfg.S3.SecretKey = ""

	// OpenAI config (disabled by default)
	cfg.OpenAI.APIKey = ""

	// Google OAuth config (mock)
	cfg.Google.ClientID = "test-client-id"
	cfg.Google.ClientSecret = "test-client-secret"
	cfg.Google.RedirectURL = "http://localhost/auth/callback"

	return &TestConfig{Config: cfg}
}

// TestLogger creates a test logger that outputs to test logs
func TestLogger(t *testing.T) *zap.Logger {
	return zaptest.NewLogger(t)
}

// TestContext creates a context for testing with optional timeout
func TestContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	return ctx
}

// SeedTestSubtitle creates a test subtitle in the database
func SeedTestSubtitle(t *testing.T, dbConn db.DBTX, videoID, title string) {
	t.Helper()

	query := `
		INSERT INTO subtitles (video_id, title, author, author_url, url, thumbnail, added_at, user_id)
		VALUES (?, ?, ?, ?, ?, ?, datetime('now'), 1)
	`
	_, err := dbConn.ExecContext(context.Background(), query, videoID, title, "Test Author", "https://example.com/author", "https://youtube.com/watch?v="+videoID, "https://example.com/thumb.jpg")
	require.NoError(t, err, "Failed to seed test subtitle")
}

// SeedTestUser creates a test user in the database
func SeedTestUser(t *testing.T, dbConn db.DBTX, email, name string) int64 {
	t.Helper()

	query := `
		INSERT INTO users (email, name, picture, google_id, role, refresh_token, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, datetime('now'), datetime('now'))
	`
	result, err := dbConn.ExecContext(context.Background(), query, email, name, "https://example.com/pic.jpg", "google-"+email, "user", "")
	require.NoError(t, err, "Failed to seed test user")

	id, err := result.LastInsertId()
	require.NoError(t, err, "Failed to get user ID")

	return id
}

// SeedTestPromptTemplate creates a test prompt template in the database
func SeedTestPromptTemplate(t *testing.T, dbConn db.DBTX, name, promptText string) int64 {
	t.Helper()

	query := `
		INSERT INTO prompt_templates (name, template, created_at, updated_at)
		VALUES (?, ?, datetime('now'), datetime('now'))
	`
	result, err := dbConn.ExecContext(context.Background(), query, name, promptText)
	require.NoError(t, err, "Failed to seed test prompt template")

	id, err := result.LastInsertId()
	require.NoError(t, err, "Failed to get prompt template ID")

	return id
}

// AssertSubtitleExists checks if a subtitle exists in the database
func AssertSubtitleExists(t *testing.T, dbConn db.DBTX, videoID string) {
	t.Helper()

	var count int
	err := dbConn.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM subtitles WHERE video_id = ?", videoID).Scan(&count)
	require.NoError(t, err)
	require.Equal(t, 1, count, "Subtitle should exist for video ID: %s", videoID)
}

// AssertSubtitleNotExists checks if a subtitle does not exist in the database
func AssertSubtitleNotExists(t *testing.T, dbConn db.DBTX, videoID string) {
	t.Helper()

	var count int
	err := dbConn.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM subtitles WHERE video_id = ?", videoID).Scan(&count)
	require.NoError(t, err)
	require.Equal(t, 0, count, "Subtitle should not exist for video ID: %s", videoID)
}

// AssertUserExists checks if a user exists in the database
func AssertUserExists(t *testing.T, dbConn db.DBTX, email string) int64 {
	t.Helper()

	var id int64
	err := dbConn.QueryRowContext(context.Background(), "SELECT id FROM users WHERE email = ?", email).Scan(&id)
	require.NoError(t, err, "User should exist with email: %s", email)
	return id
}
