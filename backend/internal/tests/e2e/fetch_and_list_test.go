package e2e

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/Jacke/downsum/internal/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- TEST STUBS FOR MAIN ---

// Dummy S3 client stub

type dummyS3Client struct{}

// Dummy Setup function for main.go compatibility
func Setup(s3Client interface{}, dryRun bool, openaiClient interface{}, cfg interface{}) error {
	return nil
}

func TestFetchAndListIntegration(t *testing.T) {
	// Setup test environment
	tempDir := t.TempDir()
	testDBPath := filepath.Join(tempDir, "test.db")
	os.Setenv("DB_PATH", testDBPath)
	os.Setenv("STORAGE_PATH", tempDir)

	// Copy config.yaml to backend dir for server
	backendConfigDst := "../../../config.yaml"
	backendConfigBackup := backendConfigDst + ".bak"
	// Backup original config.yaml if exists
	if _, err := os.Stat(backendConfigDst); err == nil {
		orig, err := os.ReadFile(backendConfigDst)
		require.NoError(t, err)
		err = os.WriteFile(backendConfigBackup, orig, 0644)
		require.NoError(t, err)
	}
	// Write test config
	configSrc := "../../../config.yaml"
	configData, err := os.ReadFile(configSrc)
	require.NoError(t, err)
	err = os.WriteFile(backendConfigDst, configData, 0644)
	require.NoError(t, err)
	defer func() {
		// Restore original config.yaml if backup exists
		if _, err := os.Stat(backendConfigBackup); err == nil {
			bak, _ := os.ReadFile(backendConfigBackup)
			_ = os.WriteFile(backendConfigDst, bak, 0644)
			_ = os.Remove(backendConfigBackup)
		} else {
			_ = os.Remove(backendConfigDst)
		}
	}()

	// Initialize database
	database, err := db.InitDB(db.DatabaseConfig{
		Path: testDBPath,
	})
	require.NoError(t, err)
	defer database.Close()

	// Initialize schema
	schemaSQL, err := os.ReadFile("../../../sql/schema.sql")
	require.NoError(t, err)
	_, err = database.ExecContext(context.Background(), string(schemaSQL))
	require.NoError(t, err)

	// Try to drop NOT NULL from added_at (SQLite does not support ALTER COLUMN, so recreate table if needed)
	_, _ = database.ExecContext(context.Background(), `
		CREATE TABLE IF NOT EXISTS subtitles_new AS SELECT * FROM subtitles;
		DROP TABLE subtitles;
		CREATE TABLE subtitles (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			video_id TEXT NOT NULL UNIQUE,
			title TEXT NOT NULL,
			added_at TEXT DEFAULT '',
			author TEXT,
			author_url TEXT,
			url TEXT NOT NULL,
			thumbnail TEXT,
			user_id INTEGER DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
		INSERT INTO subtitles (id, video_id, title, added_at, author, author_url, url, thumbnail, user_id, created_at, updated_at)
		SELECT id, video_id, title, added_at, author, author_url, url, thumbnail, user_id, created_at, updated_at FROM subtitles_new;
		DROP TABLE subtitles_new;
	`)

	// Get absolute path to main.go
	backendRoot, err := filepath.Abs("../../../")
	require.NoError(t, err)
	mainBinPath := filepath.Join(backendRoot, "tmp", "main")

	// Start the server in a retry loop
	var cmd *exec.Cmd
	serverStarted := false
	for i := 0; i < 10; i++ {
		cmd = exec.Command(mainBinPath)
		cmd.Env = append(os.Environ(), "DB_PATH="+testDBPath, "STORAGE_PATH="+tempDir)
		cmd.Dir = backendRoot
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		err = cmd.Start()
		if err == nil {
			time.Sleep(5 * time.Second) // give server time to start
			// Check if port is open
			resp, pingErr := http.Get("http://localhost:8080/api/v1/list")
			if pingErr == nil && resp.StatusCode == 200 {
				serverStarted = true
				resp.Body.Close()
				break
			}
			if resp != nil {
				resp.Body.Close()
			}
			cmd.Process.Kill()
			cmd.Wait()
		}
		time.Sleep(2 * time.Second)
	}
	require.True(t, serverStarted, "Server did not start after multiple attempts")

	t.Cleanup(func() {
		if cmd.Process != nil {
			// Kill entire process group
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
			done := make(chan error, 1)
			go func() { done <- cmd.Wait() }()
			select {
			case <-time.After(2 * time.Second):
				t.Log("server process did not exit in time")
			case <-done:
			}
		}
		time.Sleep(2 * time.Second) // wait for port to be released
	})

	// Wait for server to start
	time.Sleep(5 * time.Second)

	// Test video ID
	videoID := "NqAZQ1WByf4"
	encodedURL := "https%3A%2F%2Fwww.youtube.com%2Fwatch%3Fv%3DNqAZQ1WByf4"

	// Test list endpoint before fetch
	t.Run("List before fetch", func(t *testing.T) {
		resp, err := http.Get("http://localhost:8080/api/v1/list")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var listResponse []map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&listResponse)
		require.NoError(t, err)

		// Should be empty before fetch
		assert.Empty(t, listResponse)
	})

	// Test fetch endpoint
	t.Run("Fetch video", func(t *testing.T) {
		resp, err := http.Get(fmt.Sprintf("http://localhost:8080/api/v1/fetch/%s", encodedURL))
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var fetchResponse map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&fetchResponse)
		require.NoError(t, err)

		// Check response structure
		assert.Contains(t, fetchResponse, "videoId")
		assert.Equal(t, videoID, fetchResponse["videoId"])
		assert.Contains(t, fetchResponse, "title")
		assert.Contains(t, fetchResponse, "status")
	})

	// Wait for processing to complete
	time.Sleep(5 * time.Second)

	// Test list endpoint after fetch
	t.Run("List after fetch", func(t *testing.T) {
		resp, err := http.Get("http://localhost:8080/api/v1/list")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var listResponse []map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&listResponse)
		require.NoError(t, err)

		// Should contain our video
		require.NotEmpty(t, listResponse)
		found := false
		for _, item := range listResponse {
			if item["videoId"] == videoID {
				found = true
				break
			}
		}
		assert.True(t, found, "Video not found in list response")
	})

	// Clean up: delete the video from database
	t.Run("Cleanup", func(t *testing.T) {
		// Delete the video
		_, err = database.ExecContext(context.Background(), "DELETE FROM subtitles WHERE video_id = ?", videoID)
		require.NoError(t, err)

		// Verify deletion
		var count int
		err = database.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM subtitles WHERE video_id = ?", videoID).Scan(&count)
		require.NoError(t, err)
		assert.Equal(t, 0, count)
	})
}
