package notify

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/wahyudi-komite/idx-swing/backend/internal/config"
	"github.com/wahyudi-komite/idx-swing/backend/internal/decimal"
	"github.com/wahyudi-komite/idx-swing/backend/internal/scanner"
)

type fakeNotifRepo struct {
	sent map[string]NotificationLog
}

func newFakeNotifRepo() *fakeNotifRepo {
	return &fakeNotifRepo{sent: make(map[string]NotificationLog)}
}

func (f *fakeNotifRepo) WasSent(_ context.Context, t, k string) (bool, error) {
	v, ok := f.sent[t+"|"+k]
	return ok && v.Status == "sent", nil
}

func (f *fakeNotifRepo) Record(_ context.Context, l NotificationLog) error {
	f.sent[l.NotificationType+"|"+l.DedupKey] = l
	return nil
}

func (f *fakeNotifRepo) ListRecent(_ context.Context, _ int) ([]NotificationLog, error) {
	return nil, nil
}

func TestTelegramDeduplicationAndFiltering(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	repo := newFakeNotifRepo()
	svc := NewTelegramService(config.TelegramConfig{
		BotToken:   "123456:SECRET_BOT_TOKEN",
		ChatID:     "999888",
		APIBaseURL: srv.URL,
		Enabled:    true,
	}, repo, nil)

	strat := scanner.DefaultConfig()
	run := scanner.ScanRun{
		ID:             10,
		ScanDate:       "2026-12-17",
		Status:         "completed",
		UniverseCount:  100,
		EligibleCount:  20,
		QualifiedCount: 1,
		Provider:       "datacedar",
		AdjustmentType: "raw",
	}
	candidates := []scanner.ScanResult{
		{Symbol: "BUMI", CompanyName: "Bumi Resources", ClosePrice: decimal.FromInt(125), TotalScore: 86.5, ScoreBand: scanner.BandStrong, Qualified: true},
		// Non-qualifying score must NOT trigger candidate notification
		{Symbol: "LOWS", CompanyName: "Low Score", ClosePrice: decimal.FromInt(100), TotalScore: 68.0, ScoreBand: scanner.BandWatchlist, Qualified: false},
	}

	// First call: sends 1 summary + 1 qualifying candidate = 2 messages
	sent1 := svc.NotifyScanResult(context.Background(), run, candidates, strat)
	if sent1 != 2 || calls.Load() != 2 {
		t.Fatalf("expected 2 sent messages, got sent1=%d calls=%d", sent1, calls.Load())
	}

	// Second call with same scan run: deduplicated -> 0 messages sent
	sent2 := svc.NotifyScanResult(context.Background(), run, candidates, strat)
	if sent2 != 0 || calls.Load() != 2 {
		t.Fatalf("expected deduplication (0 new sends), got sent2=%d calls=%d", sent2, calls.Load())
	}

	// Failed scan must never send notifications
	failedRun := run
	failedRun.ID = 11
	failedRun.Status = "failed"
	if got := svc.NotifyScanResult(context.Background(), failedRun, candidates, strat); got != 0 {
		t.Fatalf("expected 0 sends for failed scan, got %d", got)
	}
}

func TestTelegramRedactsBotTokenOnFailure(t *testing.T) {
	token := "999999:SUPER_SECRET_TG_TOKEN"
	repo := newFakeNotifRepo()
	svc := NewTelegramService(config.TelegramConfig{
		BotToken:   token,
		ChatID:     "123",
		APIBaseURL: "http://127.0.0.1:1",
		Enabled:    true,
	}, repo, nil)

	ok := svc.NotifyOperationalAlert(context.Background(), "ops:test:1", "Stale Data", "Provider failed")
	if ok {
		t.Fatal("expected failure on unreachable server")
	}
	rec := repo.sent[TypeOpsAlert+"|ops:test:1"]
	if rec.Status != "failed" {
		t.Fatalf("expected failed record, got %+v", rec)
	}
	if strings.Contains(rec.ErrorMessage, token) {
		t.Fatalf("Telegram bot token leaked in persisted error: %s", rec.ErrorMessage)
	}
}
