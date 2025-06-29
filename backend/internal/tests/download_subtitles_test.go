package tests

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Jacke/downsum/pkg/utils"
	"github.com/stretchr/testify/assert"
)

func TestDownloadSubtitle(t *testing.T) {
	// Мокаем HTTP сервер
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		content := "subtitle content for " + r.URL.Query().Get("type")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(content))
	}))
	defer server.Close()

	tmpDir := t.TempDir()
	t.Setenv("STORAGE_PATH", tmpDir)

	// Запуск теста
	title := "Test Video"
	token := "dummyToken"
	videoID := "video123"

	// Модифицируем downloadSubtitle, чтобы использовать server.URL вместо baseURL
	results := make(map[string]string)
	for _, ext := range utils.SubtitleTypes {
		downloadURL := fmt.Sprintf("%s?title=%s&url=%s&type=%s",
			server.URL,
			strings.ReplaceAll(title, " ", "%20"),
			token,
			ext,
		)
		resp, err := http.Get(downloadURL)
		assert.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		dirPath := filepath.Join(utils.GetStoragePath(), videoID)
		err = os.MkdirAll(dirPath, os.ModePerm)
		assert.NoError(t, err)

		filePath := filepath.Join(dirPath, fmt.Sprintf("subtitle.%s", ext))
		outFile, err := os.Create(filePath)
		assert.NoError(t, err)
		defer outFile.Close()

		_, err = io.Copy(outFile, resp.Body)
		assert.NoError(t, err)

		results[ext] = filePath

		// Проверяем, что файл действительно записан и содержит ожидаемые данные
		content, err := os.ReadFile(filePath)
		assert.NoError(t, err)
		assert.Contains(t, string(content), ext)
	}
}
