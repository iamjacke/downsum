package e2e

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Jacke/downsum/internal/model"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

var (
	MockExecPython           func(url string) ([]byte, error)
	MockDownloadSubtitle     func(title, token, videoID string) (map[string]string, error)
	MockFetchAndSaveMetadata func(ctx context.Context, videoID string, force bool) (model.SubtitleInfo, error)
	MockUploadToS3           func(dir, prefix string) error
)

func TestFetchHandler_E2E(t *testing.T) {
	// mock environment
	t.Setenv("STORAGE_PATH", t.TempDir())

	// mock Python subprocess output
	mockScriptOutput := model.PyOutput{
		Title:  "My Video",
		Status: "200",
		Token:  "mock-token",
	}
	jsonOut, _ := json.Marshal(mockScriptOutput)

	MockExecPython = func(url string) ([]byte, error) {
		return jsonOut, nil
	}
	MockDownloadSubtitle = func(title, token, videoID string) (map[string]string, error) {
		return map[string]string{"txt": "mock.txt"}, nil
	}
	MockFetchAndSaveMetadata = func(ctx context.Context, videoID string, force bool) (model.SubtitleInfo, error) {
		return model.SubtitleInfo{
			VideoID: videoID,
			Title:   "My Video",
			Files:   []string{"txt"},
		}, nil
	}
	MockUploadToS3 = func(dir, prefix string) error {
		return nil
	}

	// setup logger
	logger, _ := zap.NewDevelopment()
	zap.ReplaceGlobals(logger)

	// create test server
	ts := httptest.NewServer(http.HandlerFunc(FetchHandler))
	defer ts.Close()

	// execute real request
	resp, err := http.Get(ts.URL + "/api/v1/fetch/https://youtube.com/watch?v=abc123")
	require.NoError(t, err)
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	t.Logf("Response: %s", body)

	// validate
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Contains(t, string(body), "abc123")
}
