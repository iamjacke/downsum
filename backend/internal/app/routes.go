package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	config "github.com/Jacke/downsum/config"
	"github.com/Jacke/downsum/internal/middleware"
	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger"
)

// registerRoutes registers all application routes.
func registerRoutes(app *App) {
	r := app.router

	// Health check endpoint (for Docker/K8s probes)
	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	// API routes v1
	r.Route("/api/v1", func(r chi.Router) {
		// Public routes with optional auth (guests can view, authenticated users get full data)
		r.With(app.authConfig.OptionalAuth()).Group(func(r chi.Router) {
			r.Get("/list2", app.listHandler.Handle)
			r.Get("/list", app.listHandler.HandleWithPagination)
			r.Get("/search", app.listHandler.SearchHandler)
			r.Get("/view/{videoID}", app.listHandler.GetByVideoIDHandler)
			r.Get("/view/{videoID}/{filename}", app.subtitleHandler.ViewHandler)
			r.Get("/view/{videoID}/summary", app.subtitleHandler.ViewSummaryHandler)
			r.Get("/view/{videoID}/status", app.statusHandler.Handle)
		})

		// Protected legacy routes - require authentication
		r.With(app.authConfig.AuthMiddleware(), app.authConfig.RequireAuth()).Group(func(r chi.Router) {
			r.Get("/fetch/{url}", app.subtitleHandler.FetchHandler)
		})

		// RESTful endpoints - require authentication
		r.With(app.authConfig.AuthMiddleware(), app.authConfig.RequireAuth()).Route("/subtitles", func(r chi.Router) {
			r.Get("/", app.listHandler.Handle)

			// Rate limit for the fetch endpoint
			cfgRL := config.AppConfig.RateLimit.SubtitlesFetch
			app.rateLimiter = middleware.NewRateLimiter(&middleware.RateLimiterConfig{
				RequestsPerSecond: float64(cfgRL.Requests) / float64(cfgRL.PerSeconds),
				BurstSize:         cfgRL.Burst,
				IPBased:           true,
				PathBased:         false,
				CleanupInterval:   15 * time.Minute,
			})
			limiter := middleware.RateLimitMiddlewareWithInstance(app.rateLimiter)

			r.With(limiter).Post("/fetch", func(w http.ResponseWriter, req *http.Request) {
				type fetchReq struct {
					URL         string  `json:"url"`
					TemplateID  *int64  `json:"template_id,omitempty"`  // Optional template for auto-summary
					Language    *string `json:"language,omitempty"`     // Optional language for summary
					SkipSummary *bool   `json:"skip_summary,omitempty"` // Skip auto-summary generation
				}
	
			var fr fetchReq
				if err := json.NewDecoder(req.Body).Decode(&fr); err != nil || fr.URL == "" {
					http.Error(w, "invalid request", http.StatusBadRequest)
					return
				}

				// Override the url path parameter and add query parameters
				ctx := chi.NewRouteContext()
				ctx.URLParams.Add("url", fr.URL)

				// Build query string with optional parameters
				values := req.URL.Query()
				if fr.TemplateID != nil {
					values.Set("template_id", fmt.Sprintf("%d", *fr.TemplateID))
				}
	
				if fr.Language != nil {
					values.Set("language", *fr.Language)
				}

				if fr.SkipSummary != nil && *fr.SkipSummary {
					values.Set("skip_summary", "true")
				}

				req.URL.RawQuery = values.Encode()

				req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, ctx))
				app.subtitleHandler.FetchHandler(w, req)
			})
			r.With(limiter).Post("/bulk", app.subtitleHandler.BulkFetchHandler)

			r.Get("/{videoID}/files/{filename}", app.subtitleHandler.ViewHandler)
			r.Get("/{videoID}/summary", app.subtitleHandler.ViewSummaryHandler)
			r.Get("/{videoID}/status", app.statusHandler.Handle)
			r.Get("/{videoID}/actionable-status", app.subtitleHandler.GetVideoStatusHandler)
			r.Post("/{videoID}/retry", app.subtitleHandler.RetryHandler)

			// Failed videos management
			r.Get("/failed", app.subtitleHandler.GetFailedVideosHandler)
		})

		// Auth routes
		app.authHandler.RegisterRoutes(r)

		// /me endpoint - authenticated user profile with statistics
		app.authHandler.RegisterMeRoute(r)

		// Admin routes - require admin role (legacy)
		r.With(app.authConfig.AuthMiddleware(), app.authConfig.RequireAuth(), app.authConfig.RequireAdmin()).Group(func(r chi.Router) {
			app.adminHandler.RegisterRoutes(r)
		})

		// RBAC management routes - require roles.manage permission
		r.With(app.authConfig.AuthMiddleware(), app.authConfig.RequireAuth(), app.authConfig.RequirePermission("roles.manage")).Route("/admin", func(r chi.Router) {
			app.rbacHandler.RegisterRoutes(r)
		})

		// User settings routes
		app.userSettingsHandler.RegisterRoutes(r)

		// Summary routes - require authentication
		r.With(app.authConfig.AuthMiddleware(), app.authConfig.RequireAuth()).Group(func(r chi.Router) {
			app.summaryHandler.RegisterRoutes(r)
		})

		// Prompt template routes (authenticated users)
		r.With(app.authConfig.AuthMiddleware(), app.authConfig.RequireAuth()).Group(func(r chi.Router) {
			app.promptTemplateHandler.RegisterRoutes(r)
		})

		// API Usage routes - NEW
		app.apiUsageHandler.RegisterRoutes(r)

		// YouTube Playlists routes - require authentication
		r.With(app.authConfig.AuthMiddleware(), app.authConfig.RequireAuth()).Group(func(r chi.Router) {
			app.playlistHandler.RegisterRoutes(r)
		})

		// Browser tabs sync - require authentication
		r.With(app.authConfig.AuthMiddleware(), app.authConfig.RequireAuth()).Group(func(r chi.Router) {
			r.Post("/browser-tabs/sync", app.browserTabsHandler.Sync)
			r.Get("/browser-tabs/latest", app.browserTabsHandler.GetLatest)
		})

		// RAG routes - require authentication (if RAG is enabled)
		if app.ragHandler != nil {
			r.With(app.authConfig.AuthMiddleware(), app.authConfig.RequireAuth()).Group(func(r chi.Router) {
				// RAG handler registers routes under /rag
				app.ragHandler.RegisterRoutes(r)
			})
			// Chat routes (part of RAG) - register under /rag/chat
			if app.chatHandler != nil {
				r.With(app.authConfig.AuthMiddleware(), app.authConfig.RequireAuth()).Route("/rag/chat", func(r chi.Router) {
					app.chatHandler.RegisterRoutes(r)
				})
			}
		}

		// SSE streaming routes - require authentication
		if app.sseHandler != nil {
			r.With(app.authConfig.AuthMiddleware(), app.authConfig.RequireAuth()).Group(func(r chi.Router) {
				app.sseHandler.RegisterRoutes(r)
			})
		}

		// Workflow routes - require authentication (if workflows are enabled)
		if app.workflowHandler != nil {
			r.With(app.authConfig.AuthMiddleware(), app.authConfig.RequireAuth()).Route("/workflows", func(r chi.Router) {
				r.Post("/youtube", app.workflowHandler.ProcessYouTube)
				r.Post("/pdf", app.workflowHandler.ProcessPDF)
				r.Post("/url", app.workflowHandler.ProcessURL)
				r.Post("/notebook/add", app.workflowHandler.AddToNotebook)
				r.Get("/{instanceID}", app.workflowHandler.GetWorkflowStatus)
				r.Get("/{instanceID}/result", app.workflowHandler.GetWorkflowResult)
				r.Delete("/{instanceID}", app.workflowHandler.CancelWorkflow)
				r.Get("/stats", app.workflowHandler.GetStats)
			})
		}

		// Notebook routes - require authentication
		r.With(app.authConfig.AuthMiddleware(), app.authConfig.RequireAuth()).Route("/notebooks", func(r chi.Router) {
			r.Post("/", app.notebookHandler.CreateNotebook)
			r.Get("/", app.notebookHandler.ListNotebooks)
			r.Get("/{notebookID}", app.notebookHandler.GetNotebook)
			r.Put("/{notebookID}", app.notebookHandler.UpdateNotebook)
			r.Delete("/{notebookID}", app.notebookHandler.DeleteNotebook)

			// Sources within a notebook
			r.Post("/{notebookID}/sources", app.notebookHandler.AddSource)
			r.Get("/{notebookID}/sources", app.notebookHandler.ListSources)
			r.Get("/{notebookID}/sources/{sourceID}", app.notebookHandler.GetSource)
			r.Delete("/{notebookID}/sources/{sourceID}", app.notebookHandler.DeleteSource)

			// Content and chunks
			r.Get("/{notebookID}/content", app.notebookHandler.ListContent)
			r.Get("/{notebookID}/chunks", app.notebookHandler.ListChunks)
			r.Get("/{notebookID}/summaries", app.notebookHandler.ListSummaries)

			// Workflow instances for notebook
			r.Get("/{notebookID}/workflows", app.notebookHandler.ListWorkflowInstances)

			// Sessions
			r.Post("/{notebookID}/sessions", app.notebookHandler.CreateSession)
			r.Get("/{notebookID}/sessions", app.notebookHandler.ListSessions)
			r.Get("/{notebookID}/sessions/{sessionID}", app.notebookHandler.GetSession)
			r.Delete("/{notebookID}/sessions/{sessionID}", app.notebookHandler.DeleteSession)

			// RAG query
			r.Post("/{notebookID}/query", app.notebookHandler.QueryNotebook)
			r.Post("/{notebookID}/query/stream", app.notebookHandler.StreamQueryNotebook)
		})

		// Worker pool status - require admin role
		r.With(app.authConfig.AuthMiddleware(), app.authConfig.RequireAuth(), app.authConfig.RequireAdmin()).Get("/pool", func(w http.ResponseWriter, _ *http.Request) {
			queue := app.pool.GetQueueSnapshot()

			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"queue": queue,
			})
		})
	})

	// Swagger UI
	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("http://localhost:8080/swagger/doc.json"),
	))

	// Legacy auth callback route (for backward compatibility with Google OAuth redirect URL)
	// This allows /auth/callback to work alongside /api/v1/auth/callback
	r.Route("/auth", func(r chi.Router) {
		r.Get("/callback", app.authHandler.Callback)
	})
}
