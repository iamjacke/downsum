package e2e

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Jacke/downsum/internal/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- TEST STUBS FOR MAIN ---

// Dummy Setup function for main.go compatibility
func Setup(_ interface{}, _ bool, _ interface{}, _ interface{}) error {
	return nil
}

func TestFetchAndListIntegration(t *testing.T) {
	if os.Getenv("E2E_FULL_SERVER") != "1" {
		t.Skip("Skipping full-server integration test (set E2E_FULL_SERVER=1 to enable)")
	}

	// Setup test environment
	tempDir := t.TempDir()
	testDBPath := filepath.Join(tempDir, "test.db")
	t.Setenv("DB_PATH", testDBPath)
	t.Setenv("STORAGE_PATH", tempDir)
	t.Setenv("APP_ENV", "dev")
	t.Setenv("DOWNSUB_STUB", "1")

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

	// Get absolute path to main.go
	backendRoot, err := filepath.Abs("../../../")
	require.NoError(t, err)

	mainBinPath := ensureServerBinary(t, backendRoot)
	serverPort := reservePort(t)
	startServer(t, mainBinPath, backendRoot, testDBPath, tempDir, serverPort)
	waitForServer(t, serverPort)

	baseURL := fmt.Sprintf("http://localhost:%d", serverPort)

	// Test video ID
	videoID := "NqAZQ1WByf4"
	encodedURL := "https%3A%2F%2Fwww.youtube.com%2Fwatch%3Fv%3DNqAZQ1WByf4"

	// Test list endpoint before fetch
	t.Run("List before fetch", func(t *testing.T) {
		resp, err := http.Get(baseURL + "/api/v1/list")
		require.NoError(t, err)

		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var listResponse struct {
			Results []map[string]interface{} `json:"results"`
		}

		err = json.NewDecoder(resp.Body).Decode(&listResponse)
		require.NoError(t, err)

		// Should be empty before fetch
		assert.Empty(t, listResponse.Results)
	})

	// Test fetch endpoint
	t.Run("Fetch video", func(t *testing.T) {
		resp, err := http.Get(fmt.Sprintf("%s/api/v1/fetch/%s", baseURL, encodedURL))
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
		resp, err := http.Get(baseURL + "/api/v1/list")
		require.NoError(t, err)

		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var listResponse struct {
			Results []map[string]interface{} `json:"results"`
		}

		err = json.NewDecoder(resp.Body).Decode(&listResponse)
		require.NoError(t, err)

		// Should contain our video
		require.NotEmpty(t, listResponse.Results)

		found := false

		for _, item := range listResponse.Results {
			id, ok := item["videoId"].(string)
			if ok && id == videoID {
				found = true

				break
			}
		}

		assert.True(t, found, "Video not found in list response")
	})

	// Clean up: delete the video from database
	t.Run("Cleanup", func(t *testing.T) {
		database, err := db.InitDB(db.DatabaseConfig{
			Path: testDBPath,
		})
		require.NoError(t, err)

		defer func() { _ = database.Close() }()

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
