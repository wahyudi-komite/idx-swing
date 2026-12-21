package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/wahyudi-komite/idx-swing/backend/internal/backtest"
	"github.com/wahyudi-komite/idx-swing/backend/internal/calendar"
	"github.com/wahyudi-komite/idx-swing/backend/internal/config"
	"github.com/wahyudi-komite/idx-swing/backend/internal/health"
	"github.com/wahyudi-komite/idx-swing/backend/internal/indicators"
	"github.com/wahyudi-komite/idx-swing/backend/internal/instruments"
	"github.com/wahyudi-komite/idx-swing/backend/internal/marketdata"
	"github.com/wahyudi-komite/idx-swing/backend/internal/notify"
	"github.com/wahyudi-komite/idx-swing/backend/internal/ohlcv"
	"github.com/wahyudi-komite/idx-swing/backend/internal/scanner"
	syncsvc "github.com/wahyudi-komite/idx-swing/backend/internal/sync"
)

// Server wires all HTTP endpoints across Phases 1–5.
type Server struct {
	cfg          *config.Config
	healthSvc    *health.Service
	instruments  instruments.Repository
	ohlcv        ohlcv.Repository
	syncRepo     syncsvc.Repository
	scannerRepo  scanner.Repository
	backtestRepo backtest.Repository
	notifyRepo   notify.Repository
	calendar     *calendar.Calendar
	logger       *slog.Logger
	btSem        chan struct{} // bounds background backtest concurrency to 1
}

// Dependencies bundles collaborators for Server.
type Dependencies struct {
	Config       *config.Config
	HealthSvc    *health.Service
	Instruments  instruments.Repository
	OHLCV        ohlcv.Repository
	SyncRepo     syncsvc.Repository
	ScannerRepo  scanner.Repository
	BacktestRepo backtest.Repository
	NotifyRepo   notify.Repository
	Calendar     *calendar.Calendar
	Logger       *slog.Logger
}

func NewServer(d Dependencies) *Server {
	logger := d.Logger
	if logger == nil {
		logger = slog.Default()
	}
	cal := d.Calendar
	if cal == nil {
		cal = calendar.New(nil, d.Config.Location)
	}
	return &Server{
		cfg:          d.Config,
		healthSvc:    d.HealthSvc,
		instruments:  d.Instruments,
		ohlcv:        d.OHLCV,
		syncRepo:     d.SyncRepo,
		scannerRepo:  d.ScannerRepo,
		backtestRepo: d.BacktestRepo,
		notifyRepo:   d.NotifyRepo,
		calendar:     cal,
		logger:       logger,
		btSem:        make(chan struct{}, 1),
	}
}

// Router returns the complete hardened Chi router.
func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	rl := NewRateLimiter(s.cfg.Security.RateLimitRPM)

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(20 * time.Second))
	r.Use(SecurityHeaders)
	r.Use(MaxBodyBytes(1 << 20))
	r.Use(rl.Middleware)
	r.Use(s.requestLogMiddleware)

	r.Get("/api/health", s.handleSystemHealth)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/data-health", s.handleDataHealth)
		r.Get("/dashboard", s.handleDashboard)
		r.Get("/instruments", s.handleListInstruments)
		r.Get("/sync-logs", s.handleListSyncLogs)

		r.Get("/scans", s.handleListScans)
		r.Get("/scans/latest", s.handleLatestScan)
		r.Get("/scans/{id}/results", s.handleScanResults)

		r.Get("/candidates/{symbol}", s.handleCandidateDetail)
		r.Get("/signals", s.handleListSignals)

		r.Get("/backtests", s.handleListBacktests)
		r.Get("/backtests/{id}", s.handleGetBacktest)
		r.Get("/backtests/{id}/export.csv", s.handleExportBacktestCSV)

		r.Get("/settings", s.handleGetSettings)

		// Administrative / mutating endpoints guarded by AdminAuth
		r.Group(func(admin chi.Router) {
			admin.Use(AdminAuth(s.cfg.Security.AdminAPIToken, s.cfg.Env))
			admin.Post("/backtests", s.handleTriggerBacktest)
			admin.Post("/settings/strategy", s.handleSaveStrategyConfig)
		})
	})

	return r
}

func (s *Server) handleSystemHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	resp, ok := s.healthSvc.SystemHealth(ctx)
	status := http.StatusOK
	if !ok {
		status = http.StatusServiceUnavailable
	}
	writeJSON(w, status, resp)
}

func (s *Server) handleDataHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	resp, ok := s.healthSvc.DataHealth(ctx)
	status := http.StatusOK
	if !ok {
		status = http.StatusServiceUnavailable
	}
	writeJSON(w, status, resp)
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 6*time.Second)
	defer cancel()

	dh, dbOK := s.healthSvc.DataHealth(ctx)
	resp := map[string]any{
		"data_health":        dh,
		"latest_scan":        nil,
		"top_candidates":     []scanner.ScanResult{},
		"score_distribution": map[string]int{"strong": 0, "qualifying": 0, "watchlist": 0, "rejected": 0},
		"recent_signals":     []scanner.SignalRecord{},
	}

	if !dbOK {
		writeJSON(w, http.StatusServiceUnavailable, resp)
		return
	}

	if s.scannerRepo != nil {
		if latest, err := s.scannerRepo.GetLatestScanRun(ctx); err == nil && latest != nil {
			resp["latest_scan"] = latest
			if results, err := s.scannerRepo.ListScanResults(ctx, latest.ID, 0, true); err == nil {
				dist := map[string]int{"strong": 0, "qualifying": 0, "watchlist": 0, "rejected": 0}
				top := make([]scanner.ScanResult, 0, 4)
				for _, item := range results {
					dist[item.ScoreBand]++
					if item.Qualified {
						top = append(top, item)
					}
				}
				resp["score_distribution"] = dist
				resp["top_candidates"] = top
			}
		}
		if sigs, err := s.scannerRepo.ListSignals(ctx, "", 10); err == nil {
			resp["recent_signals"] = sigs
		}
	}

	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleListScans(w http.ResponseWriter, r *http.Request) {
	if s.scannerRepo == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "scanner repository unavailable"})
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	runs, err := s.scannerRepo.ListScanRuns(r.Context(), limit)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "unable to load scan runs"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": runs})
}

func (s *Server) handleLatestScan(w http.ResponseWriter, r *http.Request) {
	if s.scannerRepo == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "scanner repository unavailable"})
		return
	}
	minScore, _ := strconv.ParseFloat(r.URL.Query().Get("min_score"), 64)
	includeRejected := r.URL.Query().Get("include_rejected") == "true"

	latest, err := s.scannerRepo.GetLatestScanRun(r.Context())
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "unable to load latest scan"})
		return
	}
	if latest == nil {
		writeJSON(w, http.StatusOK, map[string]any{"scan": nil, "results": []scanner.ScanResult{}})
		return
	}
	results, err := s.scannerRepo.ListScanResults(r.Context(), latest.ID, minScore, includeRejected)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "unable to load scan results"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"scan": latest, "results": results})
}

func (s *Server) handleScanResults(w http.ResponseWriter, r *http.Request) {
	if s.scannerRepo == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "scanner repository unavailable"})
		return
	}
	runID, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)
	if err != nil || runID == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid scan id"})
		return
	}
	minScore, _ := strconv.ParseFloat(r.URL.Query().Get("min_score"), 64)
	includeRejected := r.URL.Query().Get("include_rejected") == "true"
	results, err := s.scannerRepo.ListScanResults(r.Context(), runID, minScore, includeRejected)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "unable to load scan results"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": results})
}

func (s *Server) handleCandidateDetail(w http.ResponseWriter, r *http.Request) {
	rawSym := chi.URLParam(r, "symbol")
	sym, err := marketdata.NormalizeSymbol(rawSym)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid symbol"})
		return
	}
	if s.instruments == nil || s.ohlcv == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "repositories unavailable"})
		return
	}

	provider := r.URL.Query().Get("provider")
	if provider == "" {
		provider = s.cfg.MarketData.Primary
	}
	adj := r.URL.Query().Get("adjustment")
	if adj == "" {
		adj = marketdata.AdjustmentRaw
	}

	insts, _, err := s.instruments.List(r.Context(), instruments.ListFilter{ExactSymbol: sym, Limit: 1})
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "unable to query instrument"})
		return
	}
	var inst *instruments.Record
	for i := range insts {
		if insts[i].Symbol == sym {
			inst = &insts[i]
			break
		}
	}
	if inst == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "instrument not found"})
		return
	}

	bars, err := s.ohlcv.ListBarsUpTo(r.Context(), inst.ID, provider, adj, time.Now().UTC(), 180)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "unable to load OHLCV series"})
		return
	}

	series, _ := indicators.ComputeSeries(bars)
	var snap *indicators.Snapshot
	if len(bars) > 0 {
		if computed, err := indicators.Compute(bars); err == nil {
			snap = &computed
		}
	}

	var latestResult *scanner.ScanResult
	var signals []scanner.SignalRecord
	if s.scannerRepo != nil {
		latestResult, _ = s.scannerRepo.GetLatestResultBySymbol(r.Context(), sym)
		signals, _ = s.scannerRepo.ListSignals(r.Context(), sym, 20)
	}
	if signals == nil {
		signals = []scanner.SignalRecord{}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"instrument":       inst,
		"provider":         provider,
		"adjustment_type":  adj,
		"chart_series":     series,
		"indicators":       snap,
		"latest_result":    latestResult,
		"signal_history":   signals,
		"explanation_note": "MA5/MA20/MA50 are simple moving averages on traded closes; RSI(14) uses Wilder smoothing; Support20/Resistance20 are 20-session min low / max high; CompressionRatio = ATR5 / ATR20.",
	})
}

func (s *Server) handleListSignals(w http.ResponseWriter, r *http.Request) {
	if s.scannerRepo == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "scanner repository unavailable"})
		return
	}
	symbol := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("symbol")))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := s.scannerRepo.ListSignals(r.Context(), symbol, limit)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "unable to load signals"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleListBacktests(w http.ResponseWriter, r *http.Request) {
	if s.backtestRepo == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "backtest repository unavailable"})
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	runs, err := s.backtestRepo.ListRuns(r.Context(), limit)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "unable to load backtests"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": runs})
}

func (s *Server) handleGetBacktest(w http.ResponseWriter, r *http.Request) {
	if s.backtestRepo == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "backtest repository unavailable"})
		return
	}
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid backtest id"})
		return
	}
	run, err := s.backtestRepo.GetRun(r.Context(), id, true)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "unable to load backtest"})
		return
	}
	if run == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "backtest not found"})
		return
	}
	writeJSON(w, http.StatusOK, run)
}

func (s *Server) handleExportBacktestCSV(w http.ResponseWriter, r *http.Request) {
	if s.backtestRepo == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "backtest repository unavailable"})
		return
	}
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid backtest id"})
		return
	}
	trades, err := s.backtestRepo.ListTrades(r.Context(), id)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "unable to export trades"})
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="backtest-%d-trades.csv"`, id))
	w.WriteHeader(http.StatusOK)
	_ = backtest.WriteTradesCSV(w, trades)
}

type triggerBacktestRequest struct {
	Name           string               `json:"name"`
	Symbol         string               `json:"symbol,omitempty"`
	StartDate      string               `json:"start_date"`
	EndDate        string               `json:"end_date"`
	Provider       string               `json:"provider"`
	AdjustmentType string               `json:"adjustment_type"`
	WalkForward    bool                 `json:"walk_forward"`
	Costs          *backtest.CostConfig `json:"costs,omitempty"`
}

// handleTriggerBacktest queues a backtest asynchronously in the background (never blocks HTTP).
func (s *Server) handleTriggerBacktest(w http.ResponseWriter, r *http.Request) {
	if s.backtestRepo == nil || s.scannerRepo == nil || s.instruments == nil || s.ohlcv == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "backtest dependencies unavailable"})
		return
	}

	var req triggerBacktestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON request body"})
		return
	}
	startDt, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "start_date must be YYYY-MM-DD"})
		return
	}
	endDt, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil || startDt.After(endDt) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "end_date must be YYYY-MM-DD and >= start_date"})
		return
	}

	filterSym := ""
	if strings.TrimSpace(req.Symbol) != "" {
		norm, err := marketdata.NormalizeSymbol(req.Symbol)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid symbol format"})
			return
		}
		found, _, err := s.instruments.List(r.Context(), instruments.ListFilter{ExactSymbol: norm, Limit: 1})
		if err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "unable to verify symbol"})
			return
		}
		if len(found) == 0 {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": fmt.Sprintf("symbol %s not found", norm)})
			return
		}
		filterSym = norm
	}

	if req.Name == "" {
		if filterSym != "" {
			req.Name = fmt.Sprintf("Backtest %s (%s to %s)", filterSym, req.StartDate, req.EndDate)
		} else {
			req.Name = fmt.Sprintf("Backtest %s to %s", req.StartDate, req.EndDate)
		}
	} else if filterSym != "" && !strings.Contains(strings.ToUpper(req.Name), filterSym) {
		req.Name = fmt.Sprintf("%s [%s]", req.Name, filterSym)
	}
	if req.Provider == "" {
		req.Provider = s.cfg.MarketData.Primary
	}
	if req.AdjustmentType == "" {
		req.AdjustmentType = marketdata.AdjustmentRaw
	}
	costs := backtest.DefaultCostConfig()
	if req.Costs != nil {
		costs = *req.Costs
	}

	select {
	case s.btSem <- struct{}{}:
	default:
		writeJSON(w, http.StatusConflict, map[string]string{"error": "another backtest is already running"})
		return
	}

	cfgID, stratCfg, err := s.scannerRepo.GetActiveStrategyConfig(r.Context())
	if err != nil {
		<-s.btSem
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "unable to load active strategy config"})
		return
	}
	if cfgID == 0 {
		cfgID, err = s.scannerRepo.EnsureStrategyConfig(r.Context(), stratCfg, true)
		if err != nil {
			<-s.btSem
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "unable to persist default strategy config"})
			return
		}
	}

	runID, err := s.backtestRepo.CreateRun(r.Context(), backtest.RunRecord{
		Name:             req.Name,
		StartDate:        req.StartDate,
		EndDate:          req.EndDate,
		Provider:         req.Provider,
		AdjustmentType:   req.AdjustmentType,
		StrategyConfigID: cfgID,
		CostConfig:       costs,
		Status:           "running",
		StartedAt:        time.Now().UTC(),
	})
	if err != nil {
		<-s.btSem
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "unable to create backtest run"})
		return
	}

	go func() {
		defer func() { <-s.btSem }()
		bgCtx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()

		var allInsts []instruments.Record
		if filterSym != "" {
			page, _, err := s.instruments.List(bgCtx, instruments.ListFilter{ExactSymbol: filterSym, Limit: 1})
			if err != nil {
				_ = s.backtestRepo.FailRun(bgCtx, runID, time.Now().UTC(), err.Error())
				return
			}
			allInsts = page
		} else {
			for offset := 0; ; offset += 200 {
				page, _, err := s.instruments.List(bgCtx, instruments.ListFilter{Limit: 200, Offset: offset})
				if err != nil {
					_ = s.backtestRepo.FailRun(bgCtx, runID, time.Now().UTC(), err.Error())
					return
				}
				allInsts = append(allInsts, page...)
				if len(page) < 200 {
					break
				}
			}
		}

		warmupStart := startDt.AddDate(0, 0, -120)
		dataset := make([]backtest.TickerSeries, 0, len(allInsts))
		for _, inst := range allInsts {
			bars, err := s.ohlcv.ListBarsInRange(bgCtx, inst.ID, req.Provider, req.AdjustmentType, warmupStart, endDt.AddDate(0, 0, 30))
			if err != nil {
				_ = s.backtestRepo.FailRun(bgCtx, runID, time.Now().UTC(), err.Error())
				return
			}
			if len(bars) > 0 {
				dataset = append(dataset, backtest.TickerSeries{Instrument: inst, Bars: bars})
			}
		}

		res, err := backtest.Run(bgCtx, dataset, backtest.RunOptions{
			Name:            req.Name,
			StartDate:       startDt,
			EndDate:         endDt,
			Provider:        req.Provider,
			AdjustmentType:  req.AdjustmentType,
			Strategy:        stratCfg,
			Costs:           costs,
			WalkForwardFold: req.WalkForward,
		}, s.calendar)
		if err != nil {
			_ = s.backtestRepo.FailRun(bgCtx, runID, time.Now().UTC(), err.Error())
			return
		}
		res.ID = runID
		res.StrategyConfigID = cfgID
		if err := s.backtestRepo.CompleteRun(bgCtx, res); err != nil {
			s.logger.Error("failed to save backtest result", "run_id", runID, "error", err)
		}
	}()

	writeJSON(w, http.StatusAccepted, map[string]any{
		"run_id": runID,
		"status": "running",
	})
}

func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	stratCfg := scanner.DefaultConfig()
	var cfgID uint64
	if s.scannerRepo != nil {
		if id, loaded, err := s.scannerRepo.GetActiveStrategyConfig(r.Context()); err == nil {
			cfgID = id
			stratCfg = loaded
		}
	}
	var recentNotifs []notify.NotificationLog
	if s.notifyRepo != nil {
		recentNotifs, _ = s.notifyRepo.ListRecent(r.Context(), 10)
	}
	if recentNotifs == nil {
		recentNotifs = []notify.NotificationLog{}
	}

	// Strictly secret-free settings payload
	writeJSON(w, http.StatusOK, map[string]any{
		"strategy_config_id":   cfgID,
		"strategy":             stratCfg,
		"costs_baseline":       backtest.DefaultCostConfig(),
		"timezone":             s.cfg.Timezone,
		"primary_provider":     s.cfg.MarketData.Primary,
		"fallback_provider":    s.cfg.MarketData.Fallback,
		"datacedar_key_set":    s.cfg.MarketData.DataCedarAPIKey != "",
		"apicoid_key_set":      s.cfg.MarketData.APICoIDAPIKey != "",
		"telegram_enabled":     s.cfg.Telegram.Enabled,
		"admin_auth_enabled":   s.cfg.Security.AdminAPIToken != "",
		"sync_schedule":        "Mon..Fri 17:00 Asia/Jakarta (systemd timer)",
		"recent_notifications": recentNotifs,
	})
}

func (s *Server) handleSaveStrategyConfig(w http.ResponseWriter, r *http.Request) {
	if s.scannerRepo == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "scanner repository unavailable"})
		return
	}
	var cfg scanner.StrategyConfig
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid strategy config JSON"})
		return
	}
	if err := cfg.Validate(); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	id, err := s.scannerRepo.EnsureStrategyConfig(r.Context(), cfg, true)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "unable to persist strategy config"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"strategy_config_id": id, "strategy": cfg})
}

func (s *Server) handleListInstruments(w http.ResponseWriter, r *http.Request) {
	if s.instruments == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "instrument repository unavailable"})
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	activeOnly := r.URL.Query().Get("active_only") == "true"
	q := r.URL.Query().Get("q")

	items, total, err := s.instruments.List(r.Context(), instruments.ListFilter{
		Query: q, ActiveOnly: activeOnly, Limit: limit, Offset: offset,
	})
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "unable to query instruments"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": total, "limit": limit, "offset": offset})
}

func (s *Server) handleListSyncLogs(w http.ResponseWriter, r *http.Request) {
	if s.syncRepo == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "sync repository unavailable"})
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	provider := r.URL.Query().Get("provider")
	logs, err := s.syncRepo.ListRecentLogs(r.Context(), limit, provider)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "unable to query sync logs"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": logs})
}

func (s *Server) requestLogMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		s.logger.Info("http_request",
			"request_id", middleware.GetReqID(r.Context()),
			"method", r.Method,
			"path", r.URL.Path,
			"status", ww.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
