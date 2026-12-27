package scanner

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/wahyudi-komite/idx-swing/backend/internal/calendar"
	"github.com/wahyudi-komite/idx-swing/backend/internal/decimal"
	"github.com/wahyudi-komite/idx-swing/backend/internal/indicators"
	"github.com/wahyudi-komite/idx-swing/backend/internal/instruments"
	"github.com/wahyudi-komite/idx-swing/backend/internal/ohlcv"
)

// Signal lifecycle statuses (PRD Section 5).
const (
	SignalCandidate        = "candidate"
	SignalEntryPending     = "entry_pending"
	SignalActiveEvaluation = "active_evaluation"
	SignalTP1Reached       = "tp1_reached"
	SignalTP2Reached       = "tp2_reached"
	SignalStopLossReached  = "stop_loss_reached"
	SignalExpired          = "expired"
	SignalInvalidated      = "invalidated"
)

// ScanResult is the complete evaluation record for a single ticker in a daily scan.
type ScanResult struct {
	ID                uint64               `json:"id"`
	ScanRunID         uint64               `json:"scan_run_id"`
	InstrumentID      uint64               `json:"instrument_id"`
	Symbol            string               `json:"symbol"`
	CompanyName       string               `json:"company_name"`
	TradingDate       string               `json:"trading_date"`
	ClosePrice        decimal.Fixed        `json:"close_price"`
	MedianValueTraded *decimal.Fixed       `json:"median_value_traded"`
	ActiveSessions20  int                  `json:"active_sessions_20d"`
	HardFilterPassed  bool                 `json:"hard_filter_passed"`
	RejectionReasons  []RejectionReason    `json:"rejection_reasons"`
	TotalScore        float64              `json:"total_score"`
	ScoreBand         string               `json:"score_band"`
	RankPosition      *int                 `json:"rank_position"`
	Qualified         bool                 `json:"qualified"`
	Components        ComponentScores      `json:"component_scores"`
	Indicators        *indicators.Snapshot `json:"indicators,omitempty"`
	Evidence          []EvidenceItem       `json:"evidence"`
	RiskWarnings      []string             `json:"risk_warnings"`
}

// ScanRun represents a persisted scan execution in idx_scan_runs.
type ScanRun struct {
	ID                  uint64         `json:"id"`
	ScanDate            string         `json:"scan_date"`
	StrategyConfigID    uint64         `json:"strategy_config_id"`
	StrategyVersion     string         `json:"strategy_version,omitempty"`
	Provider            string         `json:"provider"`
	AdjustmentType      string         `json:"adjustment_type"`
	InputDataLatestDate *string        `json:"input_data_latest_date"`
	Status              string         `json:"status"`
	UniverseCount       int            `json:"universe_count"`
	EligibleCount       int            `json:"eligible_count"`
	QualifiedCount      int            `json:"qualified_count"`
	RejectionBreakdown  map[string]int `json:"rejection_breakdown"`
	StartedAt           time.Time      `json:"started_at"`
	FinishedAt          *time.Time     `json:"finished_at"`
	ErrorMessage        string         `json:"error_message,omitempty"`
}

// SignalRecord tracks the lifecycle of a qualifying candidate.
type SignalRecord struct {
	ID                  uint64         `json:"id"`
	ScanResultID        uint64         `json:"scan_result_id"`
	InstrumentID        uint64         `json:"instrument_id"`
	Symbol              string         `json:"symbol"`
	SignalDate          string         `json:"signal_date"`
	SignalClose         decimal.Fixed  `json:"signal_close"`
	TotalScore          float64        `json:"total_score"`
	ScoreBand           string         `json:"score_band"`
	Status              string         `json:"status"`
	EntryDate           *string        `json:"entry_date"`
	EntryPrice          *decimal.Fixed `json:"entry_price"`
	StopLossPrice       *decimal.Fixed `json:"stop_loss_price"`
	TP1Price            *decimal.Fixed `json:"tp1_price"`
	TP2Price            *decimal.Fixed `json:"tp2_price"`
	MaxHoldSessions     int            `json:"max_hold_sessions"`
	ExitDate            *string        `json:"exit_date"`
	ExitPrice           *decimal.Fixed `json:"exit_price"`
	HoldingSessions     int            `json:"holding_sessions"`
	NetReturnPct        *float64       `json:"net_return_pct"`
	MAEPct              *float64       `json:"mae_pct"`
	MFEPct              *float64       `json:"mfe_pct"`
	LastPrice           *decimal.Fixed `json:"last_price,omitempty"`
	LastPriceDate       *string        `json:"last_price_date,omitempty"`
	UnrealizedReturnPct *float64       `json:"unrealized_return_pct,omitempty"`
	Notes               string         `json:"notes,omitempty"`
}

// EvaluationBatch holds the deterministic output of EvaluateUniverse.
type EvaluationBatch struct {
	Results            []ScanResult
	Qualified          []ScanResult
	UniverseCount      int
	EligibleCount      int
	QualifiedCount     int
	RejectionBreakdown map[string]int
}

// EvaluateUniverse runs hard filters and deterministic scoring across all tickers for a scan date.
// It returns at most cfg.MaxDailyPick (default 15) qualified candidates scoring >= cfg.MinQualifyScore,
// and never relaxes filters to pad the candidate list.
func EvaluateUniverse(inputs []TickerInput, cfg StrategyConfig, cal *calendar.Calendar) (EvaluationBatch, error) {
	if err := cfg.Validate(); err != nil {
		return EvaluationBatch{}, fmt.Errorf("invalid strategy config: %w", err)
	}

	batch := EvaluationBatch{
		Results:            make([]ScanResult, 0, len(inputs)),
		Qualified:          make([]ScanResult, 0, cfg.MaxDailyPick),
		UniverseCount:      len(inputs),
		RejectionBreakdown: make(map[string]int),
	}

	var qualifyingPool []int // indices into batch.Results

	for _, in := range inputs {
		f := EvaluateHardFilters(in, cfg, cal)

		res := ScanResult{
			InstrumentID:     in.Instrument.ID,
			Symbol:           in.Instrument.Symbol,
			CompanyName:      in.Instrument.CompanyName,
			TradingDate:      calendar.NormalizeDate(in.ScanDate).Format("2006-01-02"),
			ActiveSessions20: f.ActiveSessions20,
			HardFilterPassed: f.Passed,
			RejectionReasons: f.Reasons,
			ScoreBand:        BandRejected,
			Evidence:         make([]EvidenceItem, 0),
			RiskWarnings:     make([]string, 0),
		}
		if len(in.Bars) > 0 {
			last := in.Bars[len(in.Bars)-1]
			res.ClosePrice = last.Close
			res.TradingDate = last.TradingDate.Format("2006-01-02")
		}
		if f.Snapshot != nil {
			res.Indicators = f.Snapshot
			res.MedianValueTraded = f.Snapshot.MedianValueTraded20
		}

		if !f.Passed {
			for _, r := range f.Reasons {
				batch.RejectionBreakdown[r.Code]++
			}
			batch.Results = append(batch.Results, res)
			continue
		}

		batch.EligibleCount++
		scored := ScoreCandidate(*f.Snapshot, f.ActiveSessions20, cfg)
		res.TotalScore = scored.TotalScore
		res.ScoreBand = scored.ScoreBand
		res.Components = scored.Components
		res.Evidence = scored.Evidence
		res.RiskWarnings = scored.RiskWarnings

		idx := len(batch.Results)
		batch.Results = append(batch.Results, res)
		if scored.Qualified {
			qualifyingPool = append(qualifyingPool, idx)
		}
	}

	// Deterministic ranking: TotalScore DESC, MedianValueTraded DESC, Symbol ASC.
	sort.Slice(qualifyingPool, func(i, j int) bool {
		a := batch.Results[qualifyingPool[i]]
		b := batch.Results[qualifyingPool[j]]
		if a.TotalScore != b.TotalScore {
			return a.TotalScore > b.TotalScore
		}
		var aLiq, bLiq decimal.Fixed
		if a.MedianValueTraded != nil {
			aLiq = *a.MedianValueTraded
		}
		if b.MedianValueTraded != nil {
			bLiq = *b.MedianValueTraded
		}
		if aLiq != bLiq {
			return aLiq > bLiq
		}
		return a.Symbol < b.Symbol
	})

	limit := cfg.MaxDailyPick
	if len(qualifyingPool) < limit {
		limit = len(qualifyingPool)
	}
	for rank := 0; rank < limit; rank++ {
		rIdx := qualifyingPool[rank]
		pos := rank + 1
		batch.Results[rIdx].Qualified = true
		batch.Results[rIdx].RankPosition = &pos
		batch.Qualified = append(batch.Qualified, batch.Results[rIdx])
	}
	batch.QualifiedCount = len(batch.Qualified)

	return batch, nil
}

// RunOptions configures a live persisted daily scan.
type RunOptions struct {
	ScanDate       time.Time
	Provider       string
	AdjustmentType string
	Config         StrategyConfig
}

// Service orchestrates daily scan execution and persistence.
type Service struct {
	instruments instruments.Repository
	ohlcv       ohlcv.Repository
	repo        Repository
	cal         *calendar.Calendar
}

func NewService(instRepo instruments.Repository, ohlcvRepo ohlcv.Repository, repo Repository, cal *calendar.Calendar) *Service {
	return &Service{
		instruments: instRepo,
		ohlcv:       ohlcvRepo,
		repo:        repo,
		cal:         cal,
	}
}

// RunDailyScan evaluates all instruments for opts.ScanDate and persists the scan run,
// per-ticker results, and qualifying candidate signals.
func (s *Service) RunDailyScan(ctx context.Context, opts RunOptions) (ScanRun, []ScanResult, error) {
	if err := opts.Config.Validate(); err != nil {
		return ScanRun{}, nil, err
	}
	adj := opts.AdjustmentType
	if adj == "" {
		adj = "raw"
	}

	cfgID, err := s.repo.EnsureStrategyConfig(ctx, opts.Config, true)
	if err != nil {
		return ScanRun{}, nil, fmt.Errorf("ensure strategy config: %w", err)
	}

	started := time.Now().UTC()
	scanDate := calendar.NormalizeDate(opts.ScanDate)

	run := ScanRun{
		ScanDate:         scanDate.Format("2006-01-02"),
		StrategyConfigID: cfgID,
		StrategyVersion:  opts.Config.VersionName,
		Provider:         opts.Provider,
		AdjustmentType:   adj,
		Status:           "running",
		StartedAt:        started,
	}

	runID, err := s.repo.CreateScanRun(ctx, run)
	if err != nil {
		return ScanRun{}, nil, fmt.Errorf("create scan run: %w", err)
	}
	run.ID = runID

	// Load full instrument master in pages (bounded memory)
	var allInsts []instruments.Record
	for offset := 0; ; offset += 200 {
		page, _, err := s.instruments.List(ctx, instruments.ListFilter{Limit: 200, Offset: offset})
		if err != nil {
			_ = s.repo.FailScanRun(ctx, runID, time.Now().UTC(), err.Error())
			return run, nil, fmt.Errorf("list instruments: %w", err)
		}
		allInsts = append(allInsts, page...)
		if len(page) < 200 {
			break
		}
	}

	inputs := make([]TickerInput, 0, len(allInsts))
	var latestInputDate time.Time
	for _, inst := range allInsts {
		bars, err := s.ohlcv.ListBarsUpTo(ctx, inst.ID, opts.Provider, adj, scanDate, 120)
		if err != nil {
			_ = s.repo.FailScanRun(ctx, runID, time.Now().UTC(), err.Error())
			return run, nil, fmt.Errorf("load bars for %s: %w", inst.Symbol, err)
		}
		if len(bars) > 0 && bars[len(bars)-1].TradingDate.After(latestInputDate) {
			latestInputDate = bars[len(bars)-1].TradingDate
		}
		inputs = append(inputs, TickerInput{
			Instrument: inst,
			Bars:       bars,
			ScanDate:   scanDate,
		})
	}

	if !latestInputDate.IsZero() {
		d := latestInputDate.Format("2006-01-02")
		run.InputDataLatestDate = &d
	}

	batch, err := EvaluateUniverse(inputs, opts.Config, s.cal)
	if err != nil {
		_ = s.repo.FailScanRun(ctx, runID, time.Now().UTC(), err.Error())
		return run, nil, err
	}

	if err := s.repo.SaveScanResultsAndSignals(ctx, runID, batch.Results, opts.Config); err != nil {
		_ = s.repo.FailScanRun(ctx, runID, time.Now().UTC(), err.Error())
		return run, nil, fmt.Errorf("save scan results: %w", err)
	}

	finished := time.Now().UTC()
	run.Status = "completed"
	run.UniverseCount = batch.UniverseCount
	run.EligibleCount = batch.EligibleCount
	run.QualifiedCount = batch.QualifiedCount
	run.RejectionBreakdown = batch.RejectionBreakdown
	run.FinishedAt = &finished

	if err := s.repo.CompleteScanRun(ctx, run); err != nil {
		return run, nil, fmt.Errorf("complete scan run: %w", err)
	}

	return run, batch.Qualified, nil
}
