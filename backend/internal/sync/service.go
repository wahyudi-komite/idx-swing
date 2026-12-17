package sync

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/wahyudi-komite/idx-swing/backend/internal/instruments"
	"github.com/wahyudi-komite/idx-swing/backend/internal/marketdata"
	"github.com/wahyudi-komite/idx-swing/backend/internal/ohlcv"
)

// Redactor strips secrets before errors are persisted or logged.
type Redactor func(string) string

// DailySyncOptions controls an OHLCV synchronization run.
type DailySyncOptions struct {
	Symbols        []string
	From           time.Time
	To             time.Time
	AdjustmentType string
	Resume         bool
}

// RunSummary reports the outcome of a single sync operation.
type RunSummary struct {
	RunID           uint64
	Provider        string
	SyncType        string
	Status          string
	RecordsRead     int
	RecordsInserted int
	RecordsUpdated  int
	RecordsRejected int
	SymbolsFailed   int
}

// Service orchestrates validated, idempotent, resumable market-data synchronization.
type Service struct {
	instruments instruments.Repository
	ohlcv       ohlcv.Repository
	syncRepo    Repository
	batchSize   int
	redact      Redactor
	now         func() time.Time
}

// NewService constructs a sync orchestrator.
func NewService(
	instRepo instruments.Repository,
	ohlcvRepo ohlcv.Repository,
	syncRepo Repository,
	batchSize int,
	redact Redactor,
) *Service {
	if batchSize <= 0 {
		batchSize = 200
	}
	if redact == nil {
		redact = func(s string) string { return s }
	}
	return &Service{
		instruments: instRepo,
		ohlcv:       ohlcvRepo,
		syncRepo:    syncRepo,
		batchSize:   batchSize,
		redact:      redact,
		now:         func() time.Time { return time.Now().UTC() },
	}
}

// SyncInstruments fetches, validates, and idempotently upserts the IDX instrument master.
func (s *Service) SyncInstruments(ctx context.Context, provider marketdata.Provider) (RunSummary, error) {
	started := s.now()
	summary := RunSummary{
		Provider: provider.Name(),
		SyncType: "instruments",
		Status:   StatusFailed,
	}

	runID, err := s.syncRepo.StartRun(ctx, provider.Name(), "instruments", started, nil)
	if err != nil {
		return summary, err
	}
	summary.RunID = runID

	rawItems, err := provider.ListIDXInstruments(ctx)
	if err != nil {
		safeErr := s.redact(err.Error())
		_ = s.syncRepo.FinishRun(ctx, runID, s.now(), StatusFailed, 0, 0, 0, safeErr, nil)
		_ = s.syncRepo.RecordProviderFailure(ctx, provider.Name(), s.now(), safeErr)
		return summary, fmt.Errorf("fetch instruments from %s: %s", provider.Name(), safeErr)
	}

	summary.RecordsRead = len(rawItems)
	valid := make([]marketdata.Instrument, 0, len(rawItems))
	var rejectionSamples []string

	for _, item := range rawItems {
		if item.SourceProvider == "" {
			item.SourceProvider = provider.Name()
		}
		if item.ExchangeCode == "" {
			item.ExchangeCode = "IDX"
		}
		if item.AssetClass == "" {
			item.AssetClass = "equity"
		}
		if err := marketdata.ValidateInstrument(item); err != nil {
			summary.RecordsRejected++
			if len(rejectionSamples) < 10 {
				rejectionSamples = append(rejectionSamples, fmt.Sprintf("%s: %s", item.Symbol, err.Error()))
			}
			continue
		}
		normSym, _ := marketdata.NormalizeSymbol(item.Symbol)
		item.Symbol = normSym
		valid = append(valid, item)
	}

	for start := 0; start < len(valid); start += s.batchSize {
		end := start + s.batchSize
		if end > len(valid) {
			end = len(valid)
		}
		res, err := s.instruments.UpsertBatch(ctx, valid[start:end], s.now())
		if err != nil {
			safeErr := s.redact(err.Error())
			_ = s.syncRepo.FinishRun(ctx, runID, s.now(), StatusFailed, summary.RecordsRead, summary.RecordsInserted, summary.RecordsUpdated, safeErr, nil)
			return summary, fmt.Errorf("persist instruments: %s", safeErr)
		}
		summary.RecordsInserted += res.Inserted
		summary.RecordsUpdated += res.Updated
	}

	status := StatusSuccess
	if summary.RecordsRejected > 0 {
		status = StatusPartial
	}
	summary.Status = status
	meta := map[string]any{
		"records_rejected":  summary.RecordsRejected,
		"rejection_samples": rejectionSamples,
	}
	if err := s.syncRepo.FinishRun(ctx, runID, s.now(), status, summary.RecordsRead, summary.RecordsInserted, summary.RecordsUpdated, "", meta); err != nil {
		return summary, err
	}
	if err := s.syncRepo.RecordProviderSuccess(ctx, provider.Name(), s.now()); err != nil {
		return summary, err
	}
	return summary, nil
}

// SyncDailyBars fetches, validates, and idempotently upserts daily OHLCV bars in batches.
// When opts.Resume is true, each symbol resumes from the day after its latest stored bar
// for the exact (provider, adjustment_type) series.
func (s *Service) SyncDailyBars(ctx context.Context, provider marketdata.Provider, opts DailySyncOptions) (RunSummary, error) {
	adjType := opts.AdjustmentType
	if adjType == "" {
		adjType = marketdata.AdjustmentRaw
	}
	if err := marketdata.ValidateAdjustmentType(adjType); err != nil {
		return RunSummary{}, err
	}
	if opts.From.IsZero() || opts.To.IsZero() || opts.From.After(opts.To) {
		return RunSummary{}, fmt.Errorf("invalid date range: from=%s to=%s", opts.From.Format("2006-01-02"), opts.To.Format("2006-01-02"))
	}

	started := s.now()
	summary := RunSummary{
		Provider: provider.Name(),
		SyncType: "ohlcv_daily",
		Status:   StatusFailed,
	}
	initMeta := map[string]any{
		"from":            opts.From.Format("2006-01-02"),
		"to":              opts.To.Format("2006-01-02"),
		"adjustment_type": adjType,
		"resume":          opts.Resume,
	}

	runID, err := s.syncRepo.StartRun(ctx, provider.Name(), "ohlcv_daily", started, initMeta)
	if err != nil {
		return summary, err
	}
	summary.RunID = runID

	idMap, err := s.instruments.GetIDMap(ctx, opts.Symbols)
	if err != nil {
		safeErr := s.redact(err.Error())
		_ = s.syncRepo.FinishRun(ctx, runID, s.now(), StatusFailed, 0, 0, 0, safeErr, initMeta)
		return summary, fmt.Errorf("load instrument map: %s", safeErr)
	}
	if len(idMap) == 0 {
		msg := "no matching instruments in idx_instruments; run instrument sync first"
		_ = s.syncRepo.FinishRun(ctx, runID, s.now(), StatusFailed, 0, 0, 0, msg, initMeta)
		return summary, fmt.Errorf("%s", msg)
	}

	symbols := make([]string, 0, len(idMap))
	for sym := range idMap {
		symbols = append(symbols, sym)
	}
	sort.Strings(symbols)

	var rejectionSamples []string
	var symbolErrors []string
	var pendingBatch []marketdata.DailyBar

	flushBatch := func() error {
		if len(pendingBatch) == 0 {
			return nil
		}
		res, err := s.ohlcv.UpsertBatch(ctx, idMap, pendingBatch)
		if err != nil {
			return err
		}
		summary.RecordsInserted += res.Inserted
		summary.RecordsUpdated += res.Updated
		pendingBatch = pendingBatch[:0]
		return nil
	}

	for _, sym := range symbols {
		if err := ctx.Err(); err != nil {
			safeErr := s.redact(err.Error())
			_ = s.syncRepo.FinishRun(ctx, runID, s.now(), StatusFailed, summary.RecordsRead, summary.RecordsInserted, summary.RecordsUpdated, safeErr, initMeta)
			return summary, err
		}

		symFrom := opts.From
		if opts.Resume {
			latest, err := s.ohlcv.LatestDateByInstrument(ctx, idMap[sym], provider.Name(), adjType)
			if err != nil {
				summary.SymbolsFailed++
				if len(symbolErrors) < 10 {
					symbolErrors = append(symbolErrors, fmt.Sprintf("%s: resume lookup: %s", sym, s.redact(err.Error())))
				}
				continue
			}
			if latest != nil {
				nextDay := latest.AddDate(0, 0, 1)
				if nextDay.After(symFrom) {
					symFrom = nextDay
				}
			}
		}
		if symFrom.After(opts.To) {
			continue
		}

		bars, err := provider.DailyBars(ctx, sym, symFrom, opts.To, adjType)
		if err != nil {
			summary.SymbolsFailed++
			safeErr := s.redact(err.Error())
			if len(symbolErrors) < 10 {
				symbolErrors = append(symbolErrors, fmt.Sprintf("%s: %s", sym, safeErr))
			}
			continue
		}

		summary.RecordsRead += len(bars)
		for _, bar := range bars {
			if bar.Provider == "" {
				bar.Provider = provider.Name()
			}
			if bar.AdjustmentType == "" {
				bar.AdjustmentType = adjType
			}
			// Guard against providers returning mismatched adjustment modes.
			if bar.AdjustmentType != adjType {
				summary.RecordsRejected++
				if len(rejectionSamples) < 10 {
					rejectionSamples = append(rejectionSamples, fmt.Sprintf("%s %s: adjustment mismatch got=%s want=%s", bar.Symbol, bar.TradingDate.Format("2006-01-02"), bar.AdjustmentType, adjType))
				}
				continue
			}
			if err := marketdata.ValidateBar(bar); err != nil {
				summary.RecordsRejected++
				if len(rejectionSamples) < 10 {
					rejectionSamples = append(rejectionSamples, fmt.Sprintf("%s %s: %s", bar.Symbol, bar.TradingDate.Format("2006-01-02"), err.Error()))
				}
				continue
			}
			normSym, _ := marketdata.NormalizeSymbol(bar.Symbol)
			bar.Symbol = normSym
			pendingBatch = append(pendingBatch, bar)
			if len(pendingBatch) >= s.batchSize {
				if err := flushBatch(); err != nil {
					safeErr := s.redact(err.Error())
					_ = s.syncRepo.FinishRun(ctx, runID, s.now(), StatusFailed, summary.RecordsRead, summary.RecordsInserted, summary.RecordsUpdated, safeErr, initMeta)
					return summary, fmt.Errorf("persist ohlcv batch: %s", safeErr)
				}
			}
		}
	}

	if err := flushBatch(); err != nil {
		safeErr := s.redact(err.Error())
		_ = s.syncRepo.FinishRun(ctx, runID, s.now(), StatusFailed, summary.RecordsRead, summary.RecordsInserted, summary.RecordsUpdated, safeErr, initMeta)
		return summary, fmt.Errorf("persist final ohlcv batch: %s", safeErr)
	}

	meta := map[string]any{
		"from":              opts.From.Format("2006-01-02"),
		"to":                opts.To.Format("2006-01-02"),
		"adjustment_type":   adjType,
		"resume":            opts.Resume,
		"symbols_targeted":  len(symbols),
		"symbols_failed":    summary.SymbolsFailed,
		"records_rejected":  summary.RecordsRejected,
		"rejection_samples": rejectionSamples,
		"symbol_errors":     symbolErrors,
	}

	errSummary := strings.Join(symbolErrors, "; ")
	switch {
	case summary.SymbolsFailed == len(symbols):
		summary.Status = StatusFailed
		_ = s.syncRepo.FinishRun(ctx, runID, s.now(), StatusFailed, summary.RecordsRead, summary.RecordsInserted, summary.RecordsUpdated, errSummary, meta)
		_ = s.syncRepo.RecordProviderFailure(ctx, provider.Name(), s.now(), errSummary)
		return summary, fmt.Errorf("all %d symbols failed during %s sync: %s", len(symbols), provider.Name(), errSummary)
	case summary.SymbolsFailed > 0 || summary.RecordsRejected > 0:
		summary.Status = StatusPartial
		_ = s.syncRepo.FinishRun(ctx, runID, s.now(), StatusPartial, summary.RecordsRead, summary.RecordsInserted, summary.RecordsUpdated, errSummary, meta)
		_ = s.syncRepo.RecordProviderSuccess(ctx, provider.Name(), s.now())
		return summary, nil
	default:
		summary.Status = StatusSuccess
		_ = s.syncRepo.FinishRun(ctx, runID, s.now(), StatusSuccess, summary.RecordsRead, summary.RecordsInserted, summary.RecordsUpdated, "", meta)
		_ = s.syncRepo.RecordProviderSuccess(ctx, provider.Name(), s.now())
		return summary, nil
	}
}
