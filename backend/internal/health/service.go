package health

import (
	"context"
	"fmt"
	"time"

	"github.com/wahyudi-komite/idx-swing/backend/internal/calendar"
	"github.com/wahyudi-komite/idx-swing/backend/internal/instruments"
	"github.com/wahyudi-komite/idx-swing/backend/internal/marketdata"
	"github.com/wahyudi-komite/idx-swing/backend/internal/ohlcv"
	"github.com/wahyudi-komite/idx-swing/backend/internal/sync"
)

// DBPinger checks MySQL availability.
type DBPinger func(ctx context.Context) error

// SystemHealthResponse is returned by GET /api/health.
type SystemHealthResponse struct {
	Status           string `json:"status"`
	API              string `json:"api"`
	Database         string `json:"database"`
	Timezone         string `json:"timezone"`
	ServerTime       string `json:"server_time"`
	Version          string `json:"version"`
	PrimaryProvider  string `json:"primary_provider"`
	FallbackProvider string `json:"fallback_provider"`
}

// ProviderSummary merges static adapter verification state with persisted health metrics.
type ProviderSummary struct {
	Name                string     `json:"name"`
	Role                string     `json:"role"`
	BaseURL             string     `json:"base_url"`
	Configured          bool       `json:"configured"`
	ContractVerified    bool       `json:"contract_verified"`
	LastStatus          string     `json:"last_status"`
	ConsecutiveFailures int        `json:"consecutive_failures"`
	LastSuccessAt       *time.Time `json:"last_success_at"`
	LastFailureAt       *time.Time `json:"last_failure_at"`
	LastError           string     `json:"last_error,omitempty"`
	Notes               string     `json:"notes"`
}

// DataHealthResponse is returned by GET /api/v1/data-health.
type DataHealthResponse struct {
	Status              string            `json:"status"`
	Database            string            `json:"database"`
	ServerTime          string            `json:"server_time"`
	Timezone            string            `json:"timezone"`
	ExpectedTradingDate string            `json:"expected_trading_date"`
	DataStale           bool              `json:"data_stale"`
	ScanReady           bool              `json:"scan_ready"`
	BlockingReasons     []string          `json:"blocking_reasons"`
	Instruments         instruments.Stats `json:"instruments"`
	OHLCV               ohlcv.Stats       `json:"ohlcv"`
	Providers           []ProviderSummary `json:"providers"`
	RecentSyncs         []sync.SyncLog    `json:"recent_syncs"`
}

// Service computes system health and Phase 1 data-foundation readiness.
type Service struct {
	pingDB           DBPinger
	instruments      instruments.Repository
	ohlcv            ohlcv.Repository
	syncRepo         sync.Repository
	providers        []marketdata.Provider
	calendar         *calendar.Calendar
	primaryProvider  string
	fallbackProvider string
	timezone         string
	location         *time.Location
	version          string
	now              func() time.Time
}

// ServiceParams bundles dependencies for health.Service.
type ServiceParams struct {
	PingDB           DBPinger
	Instruments      instruments.Repository
	OHLCV            ohlcv.Repository
	SyncRepo         sync.Repository
	Providers        []marketdata.Provider
	Calendar         *calendar.Calendar
	PrimaryProvider  string
	FallbackProvider string
	Timezone         string
	Location         *time.Location
	Version          string
}

func NewService(p ServiceParams) *Service {
	loc := p.Location
	if loc == nil {
		loc = time.UTC
	}
	return &Service{
		pingDB:           p.PingDB,
		instruments:      p.Instruments,
		ohlcv:            p.OHLCV,
		syncRepo:         p.SyncRepo,
		providers:        p.Providers,
		calendar:         p.Calendar,
		primaryProvider:  p.PrimaryProvider,
		fallbackProvider: p.FallbackProvider,
		timezone:         p.Timezone,
		location:         loc,
		version:          p.Version,
		now:              time.Now,
	}
}

// SystemHealth reports API and MySQL availability.
func (s *Service) SystemHealth(ctx context.Context) (SystemHealthResponse, bool) {
	nowLocal := s.now().In(s.location)
	resp := SystemHealthResponse{
		Status:           "ok",
		API:              "ok",
		Database:         "connected",
		Timezone:         s.timezone,
		ServerTime:       nowLocal.Format(time.RFC3339),
		Version:          s.version,
		PrimaryProvider:  s.primaryProvider,
		FallbackProvider: s.fallbackProvider,
	}

	if s.pingDB == nil {
		resp.Status = "degraded"
		resp.Database = "unavailable"
		return resp, false
	}
	if err := s.pingDB(ctx); err != nil {
		resp.Status = "degraded"
		resp.Database = "unavailable"
		return resp, false
	}
	return resp, true
}

// DataHealth aggregates persisted instrument, OHLCV, provider, and sync metrics.
// It returns ok=false when MySQL is unavailable so the HTTP handler can respond 503.
func (s *Service) DataHealth(ctx context.Context) (DataHealthResponse, bool) {
	nowLocal := s.now().In(s.location)
	expectedTime := latestCompletedIDXWeekday(nowLocal)
	if s.calendar != nil {
		expectedTime = s.calendar.LatestCompletedSession(nowLocal)
	}
	expectedDate := expectedTime.Format("2006-01-02")

	resp := DataHealthResponse{
		Status:              "ok",
		Database:            "connected",
		ServerTime:          nowLocal.Format(time.RFC3339),
		Timezone:            s.timezone,
		ExpectedTradingDate: expectedDate,
		DataStale:           true,
		ScanReady:           false,
		BlockingReasons:     make([]string, 0),
		OHLCV:               ohlcv.Stats{Series: make([]ohlcv.SeriesStat, 0)},
		Providers:           s.mergeProviders(nil),
		RecentSyncs:         make([]sync.SyncLog, 0),
	}

	if s.pingDB == nil || s.pingDB(ctx) != nil {
		resp.Status = "degraded"
		resp.Database = "unavailable"
		resp.BlockingReasons = append(resp.BlockingReasons, "MySQL database is unavailable")
		return resp, false
	}

	if s.instruments != nil {
		if st, err := s.instruments.Stats(ctx); err == nil {
			resp.Instruments = st
		} else {
			resp.Status = "degraded"
			resp.BlockingReasons = append(resp.BlockingReasons, "failed to query idx_instruments (check migrations)")
		}
	}

	if s.ohlcv != nil {
		if st, err := s.ohlcv.Stats(ctx); err == nil {
			resp.OHLCV = st
		} else {
			resp.Status = "degraded"
			resp.BlockingReasons = append(resp.BlockingReasons, "failed to query idx_ohlcv_daily (check migrations)")
		}
	}

	if s.syncRepo != nil {
		if ph, err := s.syncRepo.ListProviderHealth(ctx); err == nil {
			resp.Providers = s.mergeProviders(ph)
		}
		if logs, err := s.syncRepo.ListRecentLogs(ctx, 15, ""); err == nil {
			resp.RecentSyncs = logs
		}
	}

	hasVerifiedProvider := false
	for _, p := range resp.Providers {
		if p.Configured && p.ContractVerified {
			hasVerifiedProvider = true
			break
		}
	}
	if !hasVerifiedProvider {
		resp.BlockingReasons = append(resp.BlockingReasons, "no market data provider has verified live API credentials and response fixtures")
	}

	if resp.Instruments.Active == 0 {
		resp.BlockingReasons = append(resp.BlockingReasons, "no active IDX instruments synchronized yet")
	}

	if resp.OHLCV.TotalBars == 0 || resp.OHLCV.LatestTradingDate == nil {
		resp.DataStale = true
		resp.BlockingReasons = append(resp.BlockingReasons, "no daily OHLCV bars stored yet")
	} else if *resp.OHLCV.LatestTradingDate < expectedDate {
		resp.DataStale = true
		resp.BlockingReasons = append(resp.BlockingReasons, fmt.Sprintf("market data is stale (latest stored: %s, expected completed session: %s)", *resp.OHLCV.LatestTradingDate, expectedDate))
	} else {
		resp.DataStale = false
	}

	resp.ScanReady = len(resp.BlockingReasons) == 0
	return resp, true
}

func (s *Service) mergeProviders(persisted []sync.ProviderHealth) []ProviderSummary {
	byName := make(map[string]sync.ProviderHealth, len(persisted))
	for _, h := range persisted {
		byName[h.Provider] = h
	}

	out := make([]ProviderSummary, 0, len(s.providers))
	for _, p := range s.providers {
		st := p.Status()
		role := "secondary"
		if st.Name == s.primaryProvider {
			role = "primary"
		} else if st.Name == s.fallbackProvider {
			role = "fallback"
		}

		item := ProviderSummary{
			Name:             st.Name,
			Role:             role,
			BaseURL:          st.BaseURL,
			Configured:       st.Configured,
			ContractVerified: st.ContractVerified,
			LastStatus:       sync.HealthUnknown,
			Notes:            st.Notes,
		}
		if h, ok := byName[st.Name]; ok {
			item.LastStatus = h.LastStatus
			item.ConsecutiveFailures = h.ConsecutiveFailures
			item.LastSuccessAt = h.LastSuccessAt
			item.LastFailureAt = h.LastFailureAt
			item.LastError = h.LastError
		}
		out = append(out, item)
	}
	return out
}

// latestCompletedIDXWeekday estimates the most recent completed IDX trading weekday
// in Asia/Jakarta time (IDX regular market closes at 16:00 WIB; allow 30m post-close buffer).
// It is used only as a fallback when no calendar.Calendar is wired into Service.
func latestCompletedIDXWeekday(nowLocal time.Time) time.Time {
	d := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 0, 0, 0, 0, nowLocal.Location())

	// If today is a weekday before 16:30 WIB, the current session is not yet complete.
	if d.Weekday() >= time.Monday && d.Weekday() <= time.Friday {
		closeBuffer := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 16, 30, 0, 0, nowLocal.Location())
		if nowLocal.Before(closeBuffer) {
			d = d.AddDate(0, 0, -1)
		}
	}

	for d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
		d = d.AddDate(0, 0, -1)
	}
	return d
}
