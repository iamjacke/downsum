package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"testing"

	"github.com/Jacke/downsub/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFetchHandler_success(t *testing.T) {
	// --- Setup ---
	videoID := "dQw4w9WgXcQ"
	token := "mocked-token"
	title := "Sample Title"

	// Mock exec.Command to simulate python script output
	oldCommand := execCommand
	execCommand = func(name string, args ...string) *exec.Cmd {
		return fakeCmd(`{"title":"` + title + `", "status":"200", "token":"` + token + `"}`)
	}
	defer func() { execCommand = oldCommand }()

	// Prepare request
	req := httptest.NewRequest(http.MethodGet, "/api/v1/fetch/"+videoID, nil)
	rec := httptest.NewRecorder()

	// --- Execute handler ---
	fetchHandler(rec, req)

	// --- Validate response ---
	res := rec.Result()
	defer res.Body.Close()
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var output models.SubtitleInfo
	err := json.NewDecoder(res.Body).Decode(&output)
	require.NoError(t, err)

	assert.Equal(t, videoID, output.VideoID)
	assert.Equal(t, title, output.Title)
	assert.Contains(t, output.Files, "subtitle.txt")
	assert.Contains(t, output.Files, "subtitle.srt")
}

// --- Helpers below ---

var execCommand = exec.Command

func fakeCmd(output string) *exec.Cmd {
	script := `
		import sys, json
		sys.stdout.write("""` + output + `""")
	`
	return exec.Command("python3", "-c", script)
}
