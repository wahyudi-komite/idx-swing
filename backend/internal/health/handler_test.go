package health

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/wahyudi-komite/idx-swing/backend/internal/calendar"
	"github.com/wahyudi-komite/idx-swing/backend/internal/indicators"
	"github.com/wahyudi-komite/idx-swing/backend/internal/instruments"
	"github.com/wahyudi-komite/idx-swing/backend/internal/marketdata"
	"github.com/wahyudi-komite/idx-swing/backend/internal/marketdata/providers/apicoid"
	"github.com/wahyudi-komite/idx-swing/backend/internal/marketdata/providers/datacedar"
	"github.com/wahyudi-komite/idx-swing/backend/internal/ohlcv"
	"github.com/wahyudi-komite/idx-swing/backend/internal/sync"
)

type stubInstRepo struct{ stats instruments.Stats }

func (s stubInstRepo) UpsertBatch(context.Context, []marketdata.Instrument, time.Time) (instruments.UpsertResult, error) {
	return instruments.UpsertResult{}, nil
}
func (s stubInstRepo) GetIDMap(context.Context, []string) (map[string]uint64, error) { return nil, nil }
func (s stubInstRepo) List(context.Context, instruments.ListFilter) ([]instruments.Record, int64, error) {
	return []instruments.Record{}, 0, nil
}
func (s stubInstRepo) Stats(context.Context) (instruments.Stats, error) { return s.stats, nil }

type stubOHLCVRepo struct{ stats ohlcv.Stats }

func (s stubOHLCVRepo) UpsertBatch(context.Context, map[string]uint64, []marketdata.DailyBar) (ohlcv.UpsertResult, error) {
	return ohlcv.UpsertResult{}, nil
}
func (s stubOHLCVRepo) LatestDateByInstrument(context.Context, uint64, string, string) (*time.Time, error) {
	return nil, nil
}
func (s stubOHLCVRepo) Stats(context.Context) (ohlcv.Stats, error) { return s.stats, nil }
func (s stubOHLCVRepo) ListBarsUpTo(context.Context, uint64, string, string, time.Time, int) ([]indicators.Bar, error) {
	return nil, nil
}
func (s stubOHLCVRepo) ListBarsInRange(context.Context, uint64, string, string, time.Time, time.Time) ([]indicators.Bar, error) {
	return nil, nil
}

type stubSyncRepo struct {
	logs   []sync.SyncLog
	health []sync.ProviderHealth
}

func (s stubSyncRepo) StartRun(context.Context, string, string, time.Time, map[string]any) (uint64, error) {
	return 1, nil
}
func (s stubSyncRepo) FinishRun(context.Context, uint64, time.Time, string, int, int, int, string, map[string]any) error {
	return nil
}
func (s stubSyncRepo) RecordProviderSuccess(context.Context, string, time.Time) error { return nil }
func (s stubSyncRepo) RecordProviderFailure(context.Context, string, time.Time, string) error {
	return nil
}
func (s stubSyncRepo) ListRecentLogs(context.Context, int, string) ([]sync.SyncLog, error) {
	return s.logs, nil
}
func (s stubSyncRepo) ListProviderHealth(context.Context) ([]sync.ProviderHealth, error) {
	return s.health, nil
}

func TestSystemHealthOKAndDegraded(t *testing.T) {
	jkt, _ := time.LoadLocation("Asia/Jakarta")

	// DB connected -> 200 OK
	svcOK := NewService(ServiceParams{
		PingDB:           func(context.Context) error { return nil },
		PrimaryProvider:  "datacedar",
		FallbackProvider: "apicoid",
		Timezone:         "Asia/Jakarta",
		Location:         jkt,
		Version:          "0.1.0-test",
	})
	hOK := NewHandler(svcOK, nil, nil, nil)
	rec := httptest.NewRecorder()
	hOK.Router().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var body SystemHealthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Status != "ok" || body.Database != "connected" {
		t.Fatalf("unexpected body: %+v", body)
	}

	// DB down -> 503 Service Unavailable
	svcDown := NewService(ServiceParams{
		PingDB:   func(context.Context) error { return errors.New("connection refused") },
		Timezone: "Asia/Jakarta",
		Location: jkt,
		Version:  "0.1.0-test",
	})
	hDown := NewHandler(svcDown, nil, nil, nil)
	recDown := httptest.NewRecorder()
	hDown.Router().ServeHTTP(recDown, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if recDown.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 when DB down, got %d", recDown.Code)
	}
}

func TestDataHealthBlocksScanWhenUnverifiedOrEmpty(t *testing.T) {
	jkt, _ := time.LoadLocation("Asia/Jakarta")
	providers := []marketdata.Provider{
		datacedar.New("https://api.datacedar.com/v3", "", nil),
		apicoid.New("https://use.api.co.id", "", nil),
	}

	svc := NewService(ServiceParams{
		PingDB:           func(context.Context) error { return nil },
		Instruments:      stubInstRepo{stats: instruments.Stats{Total: 0, Active: 0}},
		OHLCV:            stubOHLCVRepo{stats: ohlcv.Stats{TotalBars: 0, Series: []ohlcv.SeriesStat{}}},
		SyncRepo:         stubSyncRepo{},
		Providers:        providers,
		PrimaryProvider:  "datacedar",
		FallbackProvider: "apicoid",
		Timezone:         "Asia/Jakarta",
		Location:         jkt,
		Version:          "0.1.0-test",
	})
	// Fixed Thursday 18:00 WIB -> expected session is that same Thursday
	svc.now = func() time.Time { return time.Date(2026, 12, 17, 18, 0, 0, 0, jkt) }

	h := NewHandler(svc, stubInstRepo{}, stubSyncRepo{}, nil)
	rec := httptest.NewRecorder()
	h.Router().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/data-health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var resp DataHealthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.ScanReady {
		t.Fatal("expected ScanReady=false when providers are unverified and data is empty")
	}
	if resp.ExpectedTradingDate != "2026-12-17" {
		t.Fatalf("expected trading date 2026-12-17, got %s", resp.ExpectedTradingDate)
	}
	if len(resp.BlockingReasons) < 3 {
		t.Fatalf("expected at least 3 blocking reasons, got %v", resp.BlockingReasons)
	}
	if len(resp.Providers) != 2 || resp.Providers[0].Role != "primary" || resp.Providers[1].Role != "fallback" {
		t.Fatalf("unexpected providers summary: %+v", resp.Providers)
	}
}

func TestLatestCompletedIDXWeekday(t *testing.T) {
	jkt, _ := time.LoadLocation("Asia/Jakarta")
	cases := []struct {
		now  time.Time
		want string
	}{
		// Thursday 10:00 WIB -> Wednesday
		{time.Date(2026, 12, 17, 10, 0, 0, 0, jkt), "2026-12-16"},
		// Thursday 17:00 WIB -> Thursday
		{time.Date(2026, 12, 17, 17, 0, 0, 0, jkt), "2026-12-17"},
		// Sunday 12:00 WIB -> Friday
		{time.Date(2026, 12, 20, 12, 0, 0, 0, jkt), "2026-12-18"},
		// Monday 09:00 WIB -> Friday
		{time.Date(2026, 12, 21, 9, 0, 0, 0, jkt), "2026-12-18"},
	}
	for _, tc := range cases {
		got := latestCompletedIDXWeekday(tc.now).Format("2006-01-02")
		if got != tc.want {
			t.Fatalf("latestCompletedIDXWeekday(%s) = %s, want %s", tc.now.Format(time.RFC3339), got, tc.want)
		}
	}
}

type stubVerifiedProvider struct{ name string }

func (p stubVerifiedProvider) Name() string           { return p.name }
func (p stubVerifiedProvider) ContractVerified() bool { return true }
func (p stubVerifiedProvider) Status() marketdata.ProviderStatus {
	return marketdata.ProviderStatus{
		Name:             p.name,
		Configured:       true,
		ContractVerified: true,
	}
}
func (p stubVerifiedProvider) ListIDXInstruments(context.Context) ([]marketdata.Instrument, error) {
	return nil, nil
}
func (p stubVerifiedProvider) DailyBars(context.Context, string, time.Time, time.Time, string) ([]marketdata.DailyBar, error) {
	return nil, nil
}

func TestDataHealthUsesCalendarHolidays(t *testing.T) {
	jkt, _ := time.LoadLocation("Asia/Jakarta")
	latest := "2026-12-23"
	cal := calendar.New(map[string]string{
		"2026-12-24": "Cuti Bersama Natal",
		"2026-12-25": "Hari Raya Natal",
	}, jkt)

	svc := NewService(ServiceParams{
		PingDB:           func(context.Context) error { return nil },
		Instruments:      stubInstRepo{stats: instruments.Stats{Total: 100, Active: 100}},
		OHLCV:            stubOHLCVRepo{stats: ohlcv.Stats{TotalBars: 1000, LatestTradingDate: &latest, Series: []ohlcv.SeriesStat{}}},
		SyncRepo:         stubSyncRepo{},
		Providers:        []marketdata.Provider{stubVerifiedProvider{name: "yahoo"}},
		Calendar:         cal,
		PrimaryProvider:  "yahoo",
		FallbackProvider: "apicoid",
		Timezone:         "Asia/Jakarta",
		Location:         jkt,
		Version:          "0.1.0-test",
	})
	svc.now = func() time.Time { return time.Date(2026, 12, 28, 2, 21, 0, 0, jkt) }

	resp, ok := svc.DataHealth(context.Background())
	if !ok {
		t.Fatal("expected DataHealth ok=true")
	}
	if resp.ExpectedTradingDate != "2026-12-23" {
		t.Fatalf("expected trading date 2026-12-23, got %s", resp.ExpectedTradingDate)
	}
	if resp.DataStale {
		t.Fatalf("expected DataStale=false, got true (reasons: %v)", resp.BlockingReasons)
	}
	for _, reason := range resp.BlockingReasons {
		if strings.Contains(strings.ToLower(reason), "stale") {
			t.Fatalf("unexpected stale blocking reason: %s", reason)
		}
	}
	if !resp.ScanReady {
		t.Fatalf("expected ScanReady=true, got false (reasons: %v)", resp.BlockingReasons)
	}
}
