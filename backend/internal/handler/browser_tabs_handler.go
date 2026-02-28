package handler

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Jacke/downsum/internal/middleware"
	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/repository"
	"go.uber.org/zap"
)

// BrowserTabsHandler handles browser tab snapshot HTTP requests.
type BrowserTabsHandler struct {
	repo   *repository.BrowserTabSnapshotRepository
	logger *zap.Logger
}

// NewBrowserTabsHandler creates a new BrowserTabsHandler.
func NewBrowserTabsHandler(repo *repository.BrowserTabSnapshotRepository, logger *zap.Logger) *BrowserTabsHandler {
	return &BrowserTabsHandler{
		repo:   repo,
		logger: logger,
	}
}

// BrowserTab represents a single browser tab.
type BrowserTab struct {
	ID           int64        `json:"id"`
	URL          string       `json:"url"`
	Title        *string      `json:"title"`
	Active       bool         `json:"active"`
	WindowID     int64        `json:"window_id"`
	Index        int          `json:"index"`
	Pinned       bool         `json:"pinned"`
	LastAccessed *json.Number `json:"last_accessed" swaggertype:"number"`
	FavIconURL   *string      `json:"fav_icon_url"`
	Audible      *bool        `json:"audible"`
	Muted        *bool        `json:"muted"`
	Incognito    *bool        `json:"incognito"`
}

// BrowserTabsSyncRequest is the request body for syncing browser tabs.
type BrowserTabsSyncRequest struct {
	CapturedAt string       `json:"captured_at"`
	Source     string       `json:"source"`
	Tabs       []BrowserTab `json:"tabs"`
}

// BrowserTabsSyncResponse is the response for a browser tabs sync request.
type BrowserTabsSyncResponse struct {
	Success  bool `json:"success"`
	Received int  `json:"received"`
}

// BrowserTabsSnapshotResponse is the response containing a browser tabs snapshot.
type BrowserTabsSnapshotResponse struct {
	CapturedAt time.Time    `json:"captured_at"`
	Source     string       `json:"source"`
	Tabs       []BrowserTab `json:"tabs"`
}

// Sync handles POST /api/v1/browser-tabs/sync
// @Summary Sync browser tabs snapshot
// @Description Stores the latest browser tabs snapshot for the authenticated user
// @Tags browser-tabs
// @Accept json
// @Produce json
// @Param request body BrowserTabsSyncRequest true "Browser tabs snapshot"
// @Success 200 {object} BrowserTabsSyncResponse
// @Failure 400 {object} model.ErrorResponse
// @Failure 401 {object} model.ErrorResponse
// @Router /browser-tabs/sync [post]
func (h *BrowserTabsHandler) Sync(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		h.logger.Warn("browser tabs sync unauthorized")
		http.Error(w, "unauthorized", http.StatusUnauthorized)

		return
	}

	var req BrowserTabsSyncRequest

	decoder := json.NewDecoder(r.Body)
	decoder.UseNumber()

	if err := decoder.Decode(&req); err != nil {
		h.logger.Warn("browser tabs sync invalid request body", zap.Error(err))
		http.Error(w, "invalid request body", http.StatusBadRequest)

		return
	}

	if strings.TrimSpace(req.CapturedAt) == "" {
		h.logger.Warn("browser tabs sync missing captured_at")
		http.Error(w, "captured_at is required", http.StatusBadRequest)

		return
	}

	capturedAt, err := time.Parse(time.RFC3339, req.CapturedAt)
	if err != nil {
		h.logger.Warn("browser tabs sync invalid captured_at", zap.String("captured_at", req.CapturedAt), zap.Error(err))
		http.Error(w, "captured_at must be RFC3339", http.StatusBadRequest)

		return
	}

	if strings.TrimSpace(req.Source) == "" {
		h.logger.Warn("browser tabs sync missing source")
		http.Error(w, "source is required", http.StatusBadRequest)

		return
	}

	if req.Source != "extension" {
		h.logger.Warn("browser tabs sync invalid source", zap.String("source", req.Source))
		http.Error(w, "source must be 'extension'", http.StatusBadRequest)

		return
	}

	for i, tab := range req.Tabs {
		index := strconv.Itoa(i)
		if tab.ID <= 0 {
			h.logger.Warn("browser tabs sync invalid tab id", zap.Int("index", i), zap.Int64("tab_id", tab.ID))
			http.Error(w, "tabs["+index+"].id must be positive", http.StatusBadRequest)

			return
		}

		if strings.TrimSpace(tab.URL) == "" {
			h.logger.Warn("browser tabs sync missing tab url", zap.Int("index", i))
			http.Error(w, "tabs["+index+"].url is required", http.StatusBadRequest)

			return
		}

		if tab.WindowID <= 0 {
			h.logger.Warn("browser tabs sync invalid window id", zap.Int("index", i), zap.Int64("window_id", tab.WindowID))
			http.Error(w, "tabs["+index+"].window_id must be positive", http.StatusBadRequest)

			return
		}

		if tab.Index < 0 {
			h.logger.Warn("browser tabs sync invalid tab index", zap.Int("index", i), zap.Int("tab_index", tab.Index))
			http.Error(w, "tabs["+index+"].index must be non-negative", http.StatusBadRequest)

			return
		}

		if tab.LastAccessed != nil {
			if _, err := tab.LastAccessed.Float64(); err != nil {
				h.logger.Warn("browser tabs sync invalid last_accessed", zap.Int("index", i), zap.String("last_accessed", tab.LastAccessed.String()), zap.Error(err))
				http.Error(w, "tabs["+index+"].last_accessed must be numeric", http.StatusBadRequest)

				return
			}
		}
	}

	tabsJSON, err := json.Marshal(req.Tabs)
	if err != nil {
		h.logger.Error("browser tabs sync failed to encode tabs", zap.Error(err))
		http.Error(w, "failed to encode tabs", http.StatusInternalServerError)

		return
	}

	snapshot := &model.BrowserTabSnapshot{
		UserID:     user.ID,
		CapturedAt: capturedAt,
		Source:     req.Source,
		TabsJSON:   string(tabsJSON),
	}

	if err := h.repo.UpsertLatest(r.Context(), snapshot); err != nil {
		h.logger.Error("failed to upsert browser tabs snapshot", zap.Error(err))
		http.Error(w, "failed to store snapshot", http.StatusInternalServerError)

		return
	}

	h.logger.Info("browser tabs sync stored",
		zap.Int64("user_id", user.ID),
		zap.Time("captured_at", capturedAt),
		zap.String("source", req.Source),
		zap.Int("tabs", len(req.Tabs)),
	)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(BrowserTabsSyncResponse{
		Success:  true,
		Received: len(req.Tabs),
	})
}

// GetLatest handles GET /api/v1/browser-tabs/latest
// @Summary Get latest browser tabs snapshot
// @Description Returns the latest browser tabs snapshot for the authenticated user
// @Tags browser-tabs
// @Produce json
// @Success 200 {object} BrowserTabsSnapshotResponse
// @Failure 401 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /browser-tabs/latest [get]
func (h *BrowserTabsHandler) GetLatest(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		h.logger.Warn("browser tabs latest unauthorized")
		http.Error(w, "unauthorized", http.StatusUnauthorized)

		return
	}

	snapshot, err := h.repo.GetLatestByUserID(r.Context(), user.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "snapshot not found", http.StatusNotFound)
			return
		}

		h.logger.Error("browser tabs latest fetch failed", zap.Error(err))
		http.Error(w, "failed to load snapshot", http.StatusInternalServerError)

		return
	}

	var tabs []BrowserTab

	decoder := json.NewDecoder(bytes.NewBufferString(snapshot.TabsJSON))
	decoder.UseNumber()

	if err := decoder.Decode(&tabs); err != nil {
		h.logger.Error("browser tabs latest decode failed", zap.Error(err))
		http.Error(w, "failed to decode snapshot", http.StatusInternalServerError)

		return
	}

	response := BrowserTabsSnapshotResponse{
		CapturedAt: snapshot.CapturedAt,
		Source:     snapshot.Source,
		Tabs:       tabs,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}
