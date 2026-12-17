package api

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/wahyudi-komite/idx-swing/backend/internal/backtest"
	"github.com/wahyudi-komite/idx-swing/backend/internal/config"
	"github.com/wahyudi-komite/idx-swing/backend/internal/health"
	"github.com/wahyudi-komite/idx-swing/backend/internal/marketdata"
	"github.com/wahyudi-komite/idx-swing/backend/internal/marketdata/providers/apicoid"
	"github.com/wahyudi-komite/idx-swing/backend/internal/marketdata/providers/datacedar"
)

type stubBTRepo struct {
	trades []backtest.SimulatedTrade
}

func (s stubBTRepo) CreateRun(context.Context, backtest.RunRecord) (uint64, error) { return 1, nil }
func (s stubBTRepo) CompleteRun(context.Context, backtest.RunRecord) error         { return nil }
func (s stubBTRepo) FailRun(context.Context, uint64, time.Time, string) error      { return nil }
func (s stubBTRepo) ListRuns(context.Context, int) ([]backtest.RunRecord, error)   { return nil, nil }
func (s stubBTRepo) GetRun(context.Context, uint64, bool) (*backtest.RunRecord, error) {
	return nil, nil
}
func (s stubBTRepo) ListTrades(context.Context, uint64) ([]backtest.SimulatedTrade, error) {
	return s.trades, nil
}

func TestSettingsNeverLeaksSecretsAndAdminAuthEnforcesToken(t *testing.T) {
	jkt, _ := time.LoadLocation("Asia/Jakarta")
	cfg := &config.Config{
		Env:      "production",
		Timezone: "Asia/Jakarta",
		Location: jkt,
		Version:  "1.0.0",
		MarketData: config.MarketDataConfig{
			Primary:         "datacedar",
			Fallback:        "apicoid",
			DataCedarAPIKey: "SECRET_DC_KEY_123",
			APICoIDAPIKey:   "SECRET_API_KEY_456",
		},
		Telegram: config.TelegramConfig{
			BotToken: "SECRET_TG_BOT_789",
			ChatID:   "SECRET_CHAT_999",
			Enabled:  true,
		},
		Security: config.SecurityConfig{
			AdminAPIToken: "SUPER_ADMIN_TOKEN",
			RateLimitRPM:  120,
		},
	}

	hSvc := health.NewService(health.ServiceParams{
		PingDB: func(context.Context) error { return nil },
		Providers: []marketdata.Provider{
			datacedar.New("https://api.datacedar.com/v3", cfg.MarketData.DataCedarAPIKey, nil),
			apicoid.New("https://use.api.co.id", cfg.MarketData.APICoIDAPIKey, nil),
		},
		PrimaryProvider:  "datacedar",
		FallbackProvider: "apicoid",
		Timezone:         "Asia/Jakarta",
		Location:         jkt,
		Version:          "1.0.0",
	})

	srv := NewServer(Dependencies{
		Config:       cfg,
		HealthSvc:    hSvc,
		BacktestRepo: stubBTRepo{trades: []backtest.SimulatedTrade{{Symbol: "BUMI", SignalDate: "2026-12-01", Status: "tp1_reached", ExitReason: "tp1_reached"}}},
	})
	router := srv.Router()

	// 1. GET /api/v1/settings must never contain any secret string
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/settings", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("settings returned %d", rec.Code)
	}
	body := rec.Body.String()
	for _, secret := range []string{"SECRET_DC_KEY_123", "SECRET_API_KEY_456", "SECRET_TG_BOT_789", "SECRET_CHAT_999", "SUPER_ADMIN_TOKEN"} {
		if strings.Contains(body, secret) {
			t.Fatalf("secret %s leaked in /api/v1/settings response!", secret)
		}
	}

	// 2. POST /api/v1/settings/strategy without token must return 401
	reqUnauth := httptest.NewRequest(http.MethodPost, "/api/v1/settings/strategy", bytes.NewBufferString(`{}`))
	recUnauth := httptest.NewRecorder()
	router.ServeHTTP(recUnauth, reqUnauth)
	if recUnauth.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without admin token, got %d", recUnauth.Code)
	}

	// 3. GET /api/v1/backtests/1/export.csv returns valid CSV download
	recCSV := httptest.NewRecorder()
	router.ServeHTTP(recCSV, httptest.NewRequest(http.MethodGet, "/api/v1/backtests/1/export.csv", nil))
	if recCSV.Code != http.StatusOK {
		t.Fatalf("expected 200 CSV, got %d", recCSV.Code)
	}
	if !strings.Contains(recCSV.Header().Get("Content-Type"), "text/csv") || !strings.Contains(recCSV.Body.String(), "BUMI") {
		t.Fatalf("unexpected CSV response: ct=%s body=%s", recCSV.Header().Get("Content-Type"), recCSV.Body.String())
	}
}
