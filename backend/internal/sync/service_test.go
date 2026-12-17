package sync

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/wahyudi-komite/idx-swing/backend/internal/decimal"
	"github.com/wahyudi-komite/idx-swing/backend/internal/indicators"
	"github.com/wahyudi-komite/idx-swing/backend/internal/instruments"
	"github.com/wahyudi-komite/idx-swing/backend/internal/marketdata"
	"github.com/wahyudi-komite/idx-swing/backend/internal/ohlcv"
)

// --- In-memory fakes for deterministic Phase 1 unit tests ---

type fakeInstrumentRepo struct {
	bySymbol map[string]instruments.Record
	nextID   uint64
}

func newFakeInstrumentRepo() *fakeInstrumentRepo {
	return &fakeInstrumentRepo{bySymbol: make(map[string]instruments.Record), nextID: 1}
}

func (f *fakeInstrumentRepo) UpsertBatch(_ context.Context, items []marketdata.Instrument, syncedAt time.Time) (instruments.UpsertResult, error) {
	var res instruments.UpsertResult
	for _, it := range items {
		t := syncedAt
		if rec, exists := f.bySymbol[it.Symbol]; exists {
			rec.CompanyName = it.CompanyName
			rec.IsActive = it.IsActive
			rec.LastSyncedAt = &t
			f.bySymbol[it.Symbol] = rec
			res.Updated++
		} else {
			f.bySymbol[it.Symbol] = instruments.Record{
				ID:             f.nextID,
				Symbol:         it.Symbol,
				CompanyName:    it.CompanyName,
				ExchangeCode:   it.ExchangeCode,
				AssetClass:     it.AssetClass,
				IsActive:       it.IsActive,
				SourceProvider: it.SourceProvider,
				LastSyncedAt:   &t,
			}
			f.nextID++
			res.Inserted++
		}
	}
	return res, nil
}

func (f *fakeInstrumentRepo) GetIDMap(_ context.Context, symbols []string) (map[string]uint64, error) {
	out := make(map[string]uint64)
	if len(symbols) == 0 {
		for sym, rec := range f.bySymbol {
			if rec.IsActive {
				out[sym] = rec.ID
			}
		}
		return out, nil
	}
	for _, s := range symbols {
		if rec, ok := f.bySymbol[strings.ToUpper(s)]; ok {
			out[rec.Symbol] = rec.ID
		}
	}
	return out, nil
}

func (f *fakeInstrumentRepo) List(_ context.Context, _ instruments.ListFilter) ([]instruments.Record, int64, error) {
	return nil, int64(len(f.bySymbol)), nil
}

func (f *fakeInstrumentRepo) Stats(_ context.Context) (instruments.Stats, error) {
	return instruments.Stats{Total: int64(len(f.bySymbol))}, nil
}

type barKey struct {
	instID uint64
	date   string
	prov   string
	adj    string
}

type fakeOHLCVRepo struct {
	bars map[barKey]marketdata.DailyBar
}

func newFakeOHLCVRepo() *fakeOHLCVRepo {
	return &fakeOHLCVRepo{bars: make(map[barKey]marketdata.DailyBar)}
}

func (f *fakeOHLCVRepo) UpsertBatch(_ context.Context, ids map[string]uint64, bars []marketdata.DailyBar) (ohlcv.UpsertResult, error) {
	var res ohlcv.UpsertResult
	for _, b := range bars {
		id, ok := ids[b.Symbol]
		if !ok {
			return res, fmt.Errorf("missing id for %s", b.Symbol)
		}
		k := barKey{instID: id, date: b.TradingDate.Format("2006-01-02"), prov: b.Provider, adj: b.AdjustmentType}
		if _, exists := f.bars[k]; exists {
			res.Updated++
		} else {
			res.Inserted++
		}
		f.bars[k] = b
	}
	return res, nil
}

func (f *fakeOHLCVRepo) LatestDateByInstrument(_ context.Context, instID uint64, prov, adj string) (*time.Time, error) {
	var max *time.Time
	for k, b := range f.bars {
		if k.instID == instID && k.prov == prov && k.adj == adj {
			d := b.TradingDate
			if max == nil || d.After(*max) {
				cp := d
				max = &cp
			}
		}
	}
	return max, nil
}

func (f *fakeOHLCVRepo) Stats(_ context.Context) (ohlcv.Stats, error) {
	return ohlcv.Stats{TotalBars: int64(len(f.bars))}, nil
}

func (f *fakeOHLCVRepo) ListBarsUpTo(_ context.Context, _ uint64, _, _ string, _ time.Time, _ int) ([]indicators.Bar, error) {
	return nil, nil
}

func (f *fakeOHLCVRepo) ListBarsInRange(_ context.Context, _ uint64, _, _ string, _, _ time.Time) ([]indicators.Bar, error) {
	return nil, nil
}

type fakeSyncRepo struct {
	logs   []SyncLog
	health map[string]ProviderHealth
}

func newFakeSyncRepo() *fakeSyncRepo {
	return &fakeSyncRepo{health: make(map[string]ProviderHealth)}
}

func (f *fakeSyncRepo) StartRun(_ context.Context, provider, syncType string, startedAt time.Time, meta map[string]any) (uint64, error) {
	id := uint64(len(f.logs) + 1)
	f.logs = append(f.logs, SyncLog{ID: id, Provider: provider, SyncType: syncType, StartedAt: startedAt, Status: StatusRunning, Metadata: meta})
	return id, nil
}

func (f *fakeSyncRepo) FinishRun(_ context.Context, id uint64, finishedAt time.Time, status string, read, inserted, updated int, errMsg string, meta map[string]any) error {
	l := &f.logs[id-1]
	l.FinishedAt = &finishedAt
	l.Status = status
	l.RecordsRead = read
	l.RecordsInserted = inserted
	l.RecordsUpdated = updated
	l.ErrorMessage = errMsg
	l.Metadata = meta
	return nil
}

func (f *fakeSyncRepo) RecordProviderSuccess(_ context.Context, provider string, at time.Time) error {
	h := f.health[provider]
	h.Provider = provider
	h.LastSuccessAt = &at
	h.LastStatus = HealthHealthy
	h.ConsecutiveFailures = 0
	h.LastError = ""
	f.health[provider] = h
	return nil
}

func (f *fakeSyncRepo) RecordProviderFailure(_ context.Context, provider string, at time.Time, errMsg string) error {
	h := f.health[provider]
	h.Provider = provider
	h.LastFailureAt = &at
	h.ConsecutiveFailures++
	h.LastError = errMsg
	if h.ConsecutiveFailures >= 3 {
		h.LastStatus = HealthFailing
	} else {
		h.LastStatus = HealthDegraded
	}
	f.health[provider] = h
	return nil
}

func (f *fakeSyncRepo) ListRecentLogs(_ context.Context, _ int, _ string) ([]SyncLog, error) {
	return f.logs, nil
}

func (f *fakeSyncRepo) ListProviderHealth(_ context.Context) ([]ProviderHealth, error) {
	var out []ProviderHealth
	for _, h := range f.health {
		out = append(out, h)
	}
	return out, nil
}

type fakeProvider struct {
	name        string
	instruments []marketdata.Instrument
	bars        map[string][]marketdata.DailyBar
	err         error
	requested   map[string]time.Time
}

func (p *fakeProvider) Name() string           { return p.name }
func (p *fakeProvider) ContractVerified() bool { return true }
func (p *fakeProvider) Status() marketdata.ProviderStatus {
	return marketdata.ProviderStatus{Name: p.name, Configured: true, ContractVerified: true}
}

func (p *fakeProvider) ListIDXInstruments(_ context.Context) ([]marketdata.Instrument, error) {
	if p.err != nil {
		return nil, p.err
	}
	return p.instruments, nil
}

func (p *fakeProvider) DailyBars(_ context.Context, symbol string, from, to time.Time, adj string) ([]marketdata.DailyBar, error) {
	if p.requested == nil {
		p.requested = make(map[string]time.Time)
	}
	p.requested[symbol] = from
	if p.err != nil {
		return nil, p.err
	}
	var out []marketdata.DailyBar
	for _, b := range p.bars[symbol] {
		if b.AdjustmentType == adj && !b.TradingDate.Before(from) && !b.TradingDate.After(to) {
			out = append(out, b)
		}
	}
	return out, nil
}

// --- Tests ---

func TestSyncIdempotencySeriesSeparationValidationAndResume(t *testing.T) {
	ctx := context.Background()
	instRepo := newFakeInstrumentRepo()
	ohlcvRepo := newFakeOHLCVRepo()
	syncRepo := newFakeSyncRepo()
	svc := NewService(instRepo, ohlcvRepo, syncRepo, 50, nil)

	day1 := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	day2 := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	val := decimal.FromInt(2_000_000_000)

	prov := &fakeProvider{
		name: "datacedar",
		instruments: []marketdata.Instrument{
			{Symbol: "BUMI.JK", CompanyName: "Bumi Resources", IsActive: true},
			{Symbol: "GOTO", CompanyName: "GoTo Gojek Tokopedia", IsActive: true},
		},
		bars: map[string][]marketdata.DailyBar{
			"BUMI": {
				// Valid raw bar on day1
				{Symbol: "BUMI", TradingDate: day1, Open: decimal.FromInt(120), High: decimal.FromInt(126), Low: decimal.FromInt(119), Close: decimal.FromInt(124), Volume: 15_000_000, ValueTraded: &val, AdjustmentType: marketdata.AdjustmentRaw, Provider: "datacedar"},
				// Malformed raw bar on day2 (High < Close) — must be rejected
				{Symbol: "BUMI", TradingDate: day2, Open: decimal.FromInt(124), High: decimal.FromInt(120), Low: decimal.FromInt(118), Close: decimal.FromInt(128), Volume: 10_000_000, AdjustmentType: marketdata.AdjustmentRaw, Provider: "datacedar"},
				// Valid split-adjusted bar on day1 — must stay separate from raw
				{Symbol: "BUMI", TradingDate: day1, Open: decimal.FromInt(120), High: decimal.FromInt(126), Low: decimal.FromInt(119), Close: decimal.FromInt(124), Volume: 15_000_000, AdjustmentType: marketdata.AdjustmentSplit, Provider: "datacedar"},
			},
		},
	}

	// 1. Instrument sync idempotency
	r1, err := svc.SyncInstruments(ctx, prov)
	if err != nil {
		t.Fatalf("first SyncInstruments failed: %v", err)
	}
	if r1.RecordsInserted != 2 || r1.RecordsUpdated != 0 {
		t.Fatalf("expected 2 inserted, 0 updated; got %+v", r1)
	}
	r2, err := svc.SyncInstruments(ctx, prov)
	if err != nil {
		t.Fatalf("second SyncInstruments failed: %v", err)
	}
	if r2.RecordsInserted != 0 || r2.RecordsUpdated != 2 {
		t.Fatalf("expected 0 inserted, 2 updated on rerun; got %+v", r2)
	}

	// 2. Daily raw sync rejects malformed bar and inserts valid bar
	d1, err := svc.SyncDailyBars(ctx, prov, DailySyncOptions{
		Symbols:        []string{"BUMI"},
		From:           day1,
		To:             day2,
		AdjustmentType: marketdata.AdjustmentRaw,
	})
	if err != nil {
		t.Fatalf("SyncDailyBars raw failed: %v", err)
	}
	if d1.Status != StatusPartial || d1.RecordsInserted != 1 || d1.RecordsRejected != 1 {
		t.Fatalf("expected partial with 1 inserted & 1 rejected, got %+v", d1)
	}

	// 3. Re-running same raw range is idempotent (updates, does not duplicate)
	d2, err := svc.SyncDailyBars(ctx, prov, DailySyncOptions{
		Symbols:        []string{"BUMI"},
		From:           day1,
		To:             day2,
		AdjustmentType: marketdata.AdjustmentRaw,
	})
	if err != nil {
		t.Fatalf("second SyncDailyBars raw failed: %v", err)
	}
	if d2.RecordsInserted != 0 || d2.RecordsUpdated != 1 {
		t.Fatalf("expected 0 inserted, 1 updated on idempotent rerun, got %+v", d2)
	}

	// 4. Separate split-adjusted series does not overwrite raw series
	dSplit, err := svc.SyncDailyBars(ctx, prov, DailySyncOptions{
		Symbols:        []string{"BUMI"},
		From:           day1,
		To:             day2,
		AdjustmentType: marketdata.AdjustmentSplit,
	})
	if err != nil {
		t.Fatalf("SyncDailyBars split failed: %v", err)
	}
	if dSplit.RecordsInserted != 1 || len(ohlcvRepo.bars) != 2 {
		t.Fatalf("expected raw and split series kept separate (2 total bars), got total=%d summary=%+v", len(ohlcvRepo.bars), dSplit)
	}

	// 5. Resumable sync starts from day after latest stored bar (day2)
	_, err = svc.SyncDailyBars(ctx, prov, DailySyncOptions{
		Symbols:        []string{"BUMI"},
		From:           day1,
		To:             day2,
		AdjustmentType: marketdata.AdjustmentRaw,
		Resume:         true,
	})
	if err != nil {
		t.Fatalf("resumable SyncDailyBars failed: %v", err)
	}
	if gotFrom := prov.requested["BUMI"]; !gotFrom.Equal(day2) {
		t.Fatalf("expected resumable sync to start from %s, got %s", day2.Format("2006-01-02"), gotFrom.Format("2006-01-02"))
	}
}

func TestSyncFailureSanitizesSecretsAndTracksConsecutiveFailures(t *testing.T) {
	ctx := context.Background()
	instRepo := newFakeInstrumentRepo()
	ohlcvRepo := newFakeOHLCVRepo()
	syncRepo := newFakeSyncRepo()
	secret := "TOP_SECRET_PROVIDER_KEY"
	redactor := func(s string) string { return strings.ReplaceAll(s, secret, "[REDACTED]") }
	svc := NewService(instRepo, ohlcvRepo, syncRepo, 50, redactor)

	prov := &fakeProvider{
		name: "datacedar",
		err:  errors.New("unauthorized request using api_key=" + secret),
	}

	for i := 0; i < 3; i++ {
		_, err := svc.SyncInstruments(ctx, prov)
		if err == nil {
			t.Fatal("expected error")
		}
		if strings.Contains(err.Error(), secret) {
			t.Fatalf("secret leaked in returned error: %s", err.Error())
		}
	}

	h := syncRepo.health["datacedar"]
	if h.ConsecutiveFailures != 3 || h.LastStatus != HealthFailing {
		t.Fatalf("expected 3 consecutive failures & failing status, got %+v", h)
	}
	if strings.Contains(h.LastError, secret) || !strings.Contains(h.LastError, "[REDACTED]") {
		t.Fatalf("provider health error was not sanitized: %s", h.LastError)
	}
}
