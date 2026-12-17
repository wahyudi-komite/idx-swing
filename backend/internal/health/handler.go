package health

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/wahyudi-komite/idx-swing/backend/internal/instruments"
	"github.com/wahyudi-komite/idx-swing/backend/internal/sync"
)

// Handler exposes Phase 1 HTTP endpoints over a Chi router.
type Handler struct {
	svc         *Service
	instruments instruments.Repository
	syncRepo    sync.Repository
	logger      *slog.Logger
}

func NewHandler(svc *Service, instRepo instruments.Repository, syncRepo sync.Repository, logger *slog.Logger) *Handler {
	if logger == nil {
		logger = slog.Default()
	}
	return &Handler{
		svc:         svc,
		instruments: instRepo,
		syncRepo:    syncRepo,
		logger:      logger,
	}
}

// Router builds the Chi HTTP router with security headers, request timeouts, and structured logging.
func (h *Handler) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(15 * time.Second))
	r.Use(securityHeadersMiddleware)
	r.Use(maxBodyMiddleware(1 << 20)) // 1 MiB body limit
	r.Use(h.requestLogMiddleware)

	r.Get("/api/health", h.handleSystemHealth)
	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/data-health", h.handleDataHealth)
		r.Get("/instruments", h.handleListInstruments)
		r.Get("/sync-logs", h.handleListSyncLogs)
	})
	return r
}

func (h *Handler) handleSystemHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	resp, ok := h.svc.SystemHealth(ctx)
	status := http.StatusOK
	if !ok {
		status = http.StatusServiceUnavailable
	}
	writeJSON(w, status, resp)
}

func (h *Handler) handleDataHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	resp, ok := h.svc.DataHealth(ctx)
	status := http.StatusOK
	if !ok {
		status = http.StatusServiceUnavailable
	}
	writeJSON(w, status, resp)
}

func (h *Handler) handleListInstruments(w http.ResponseWriter, r *http.Request) {
	if h.instruments == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "instrument repository unavailable"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	activeOnly := r.URL.Query().Get("active_only") == "true"
	q := r.URL.Query().Get("q")

	items, total, err := h.instruments.List(ctx, instruments.ListFilter{
		Query:      q,
		ActiveOnly: activeOnly,
		Limit:      limit,
		Offset:     offset,
	})
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "unable to query instruments"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items":  items,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

func (h *Handler) handleListSyncLogs(w http.ResponseWriter, r *http.Request) {
	if h.syncRepo == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "sync repository unavailable"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	provider := r.URL.Query().Get("provider")

	logs, err := h.syncRepo.ListRecentLogs(ctx, limit, provider)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "unable to query sync logs"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": logs,
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func securityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}

func maxBodyMiddleware(limit int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Body != nil {
				r.Body = http.MaxBytesReader(w, r.Body, limit)
			}
			next.ServeHTTP(w, r)
		})
	}
}

func (h *Handler) requestLogMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		h.logger.Info("http_request",
			"request_id", middleware.GetReqID(r.Context()),
			"method", r.Method,
			"path", r.URL.Path,
			"status", ww.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}
