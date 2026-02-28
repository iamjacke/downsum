// Package handler provides HTTP request handlers.
package handler

import (
	"encoding/json"
	"html/template"
	"net/http"
	"time"

	"github.com/Jacke/downsum/internal/service"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// AdminHandler handles admin-related HTTP requests
type AdminHandler struct {
	subtitleService service.SubtitleServiceInterface
	summaryService  service.SummaryServiceInterface
	statusService   *service.StatusService
	logger          *zap.Logger
}

// NewAdminHandler creates a new AdminHandler instance
func NewAdminHandler(
	subtitleService service.SubtitleServiceInterface,
	summaryService service.SummaryServiceInterface,
	statusService *service.StatusService,
	logger *zap.Logger,
) *AdminHandler {
	return &AdminHandler{
		subtitleService: subtitleService,
		summaryService:  summaryService,
		statusService:   statusService,
		logger:          logger,
	}
}

// RegisterRoutes registers the admin routes
func (h *AdminHandler) RegisterRoutes(r chi.Router) {
	r.Get("/admin", h.AdminPage)
	r.Post("/admin/subtitles/{videoID}/download", h.DownloadSubtitles)
	r.Post("/admin/subtitles/{videoID}/summarize", h.Summarize)
	r.Get("/admin/status/{videoID}", h.GetStatus)
}

// AdminPage renders the admin panel HTML page
func (h *AdminHandler) AdminPage(w http.ResponseWriter, _ *http.Request) {
	tmpl := template.Must(template.New("admin").Parse(`
<!DOCTYPE html>
<html>
<head>
    <title>DownSum Admin Panel</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 20px; }
        .container { max-width: 800px; margin: 0 auto; }
        .form-group { margin-bottom: 15px; }
        input[type="text"] { width: 300px; padding: 5px; }
        button { padding: 8px 15px; margin-right: 10px; cursor: pointer; }
        #status { margin-top: 20px; padding: 10px; background: #f5f5f5; }
        .error { color: red; }
        .success { color: green; }
    </style>
</head>
<body>
    <div class="container">
        <h1>DownSum Admin Panel</h1>
        <div class="form-group">
            <input type="text" id="videoID" placeholder="Enter Video ID" required>
            <button onclick="downloadSubtitles()">Download Subtitles</button>
            <button onclick="summarize()">Generate Summary</button>
            <button onclick="redownloadSubtitles()">Re-Download Subtitles</button>
            <button onclick="regenerateSummary()">Regenerate Summary</button>
        </div>
        <div id="status"></div>
    </div>

    <script>
        function showMessage(message, isError = false) {
            const status = document.getElementById('status');
            status.textContent = message;
            status.className = isError ? 'error' : 'success';
        }

        async function action(url, method = 'POST') {
            const videoID = document.getElementById('videoID').value;
            if (!videoID) {
                showMessage('Please enter Video ID', true);
                return;
            }

            try {
                const response = await fetch(url.replace('{videoID}', videoID), {
                    method: method,
                    credentials: 'include'
                });
                const text = await response.text();
                showMessage(text);
                updateStatus();
            } catch (error) {
                showMessage('Error: ' + error.message, true);
            }
        }

        function downloadSubtitles() {
            action('/admin/subtitles/{videoID}/download');
        }

        function summarize() {
            action('/admin/subtitles/{videoID}/summarize');
        }

        function redownloadSubtitles() {
            action('/admin/subtitles/{videoID}/download?force=1');
        }

        function regenerateSummary() {
            action('/admin/subtitles/{videoID}/summarize?force=1');
        }

        async function updateStatus() {
            const videoID = document.getElementById('videoID').value;
            if (!videoID) return;

            try {
                const response = await fetch('/admin/status/' + videoID, {
                    credentials: 'include'
                });
                const status = await response.json();
                document.getElementById('status').textContent = 
                    JSON.stringify(status, null, 2);
            } catch (error) {
                console.error('Error fetching status:', error);
            }
        }

        // Update status every 2 seconds
        setInterval(updateStatus, 2000);
    </script>
</body>
</html>
`))

	if err := tmpl.Execute(w, nil); err != nil {
		h.logger.Error("failed to render admin page",
			zap.Error(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// DownloadSubtitles handles subtitle download requests
func (h *AdminHandler) DownloadSubtitles(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "videoID")
	_ = r.URL.Query().Get("force") == "1" // TODO: Use force parameter when implementing actual download

	// Update status to "processing"
	h.statusService.UpdateSubtitleStatus(videoID, "processing", 0, "")

	// Start download in a goroutine
	go func() {
		// TODO: Implement actual subtitle download
		// For now, just simulate success
		time.Sleep(2 * time.Second)
		h.statusService.UpdateSubtitleStatus(videoID, "completed", 100, "")
	}()

	_, _ = w.Write([]byte("Download started for " + videoID))
}

// Summarize handles summary generation requests
func (h *AdminHandler) Summarize(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "videoID")
	_ = r.URL.Query().Get("force") == "1" // TODO: Use force parameter when implementing actual summary generation

	// Get subtitleID for the video
	subtitle, err := h.subtitleService.GetSubtitle(r.Context(), videoID)
	if err != nil {
		h.logger.Error("failed to get subtitle",
			zap.String("video_id", videoID),
			zap.Error(err))
		http.Error(w, "Failed to get subtitle", http.StatusInternalServerError)

		return
	}

	// Update status to "processing"
	h.statusService.UpdateSummaryStatus(subtitle.ID, "processing", 0, "")

	// Start generation in a goroutine
	go func() {
		// Generate summary
		_, err = h.summaryService.GenerateSummaryByVideoID(r.Context(), subtitle.VideoID)
		if err != nil {
			h.logger.Error("failed to generate summary",
				zap.Int64("subtitle_id", subtitle.ID),
				zap.Error(err))
			h.statusService.UpdateSummaryStatus(subtitle.ID, "error", 0, err.Error())

			return
		}

		h.statusService.UpdateSummaryStatus(subtitle.ID, "completed", 100, "")
	}()

	_, _ = w.Write([]byte("Summary generation started for " + videoID))
}

// GetStatus returns the current status for a video
func (h *AdminHandler) GetStatus(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "videoID")

	// Get subtitle status
	subtitleStatus := h.statusService.GetSubtitleStatus(videoID)

	// Get subtitleID for the video
	subtitle, err := h.subtitleService.GetSubtitle(r.Context(), videoID)

	var summaryStatus interface{}

	if err == nil {
		// Get summary status
		summaryStatus = h.statusService.GetSummaryStatus(subtitle.ID)
	}

	// Build the full status response
	status := struct {
		VideoID        string      `json:"video_id"`
		SubtitleStatus interface{} `json:"subtitle_status"`
		SummaryStatus  interface{} `json:"summary_status"`
		Timestamp      time.Time   `json:"timestamp"`
	}{
		VideoID:        videoID,
		SubtitleStatus: subtitleStatus,
		SummaryStatus:  summaryStatus,
		Timestamp:      time.Now(),
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(status); err != nil {
		h.logger.Error("failed to encode status",
			zap.String("video_id", videoID),
			zap.Error(err))
		http.Error(w, "Failed to encode status", http.StatusInternalServerError)
	}
}
