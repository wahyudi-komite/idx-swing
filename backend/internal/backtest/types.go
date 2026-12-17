package backtest

import (
	"time"

	"github.com/wahyudi-komite/idx-swing/backend/internal/decimal"
	"github.com/wahyudi-komite/idx-swing/backend/internal/indicators"
	"github.com/wahyudi-komite/idx-swing/backend/internal/instruments"
	"github.com/wahyudi-komite/idx-swing/backend/internal/scanner"
)

// CostConfig defines realistic IDX trading costs, slippage, and portfolio sizing assumptions.
type CostConfig struct {
	BuyFeePct              float64 `json:"buy_fee_pct"`              // e.g. 0.15% brokerage + levy
	SellFeePct             float64 `json:"sell_fee_pct"`             // e.g. 0.25% brokerage + 0.1% final tax + levy
	EntrySlippagePct       float64 `json:"entry_slippage_pct"`       // e.g. 0.50% conservative penny-stock entry slippage
	ExitSlippagePct        float64 `json:"exit_slippage_pct"`        // e.g. 0.50% conservative exit slippage
	InitialCapital         float64 `json:"initial_capital"`          // e.g. Rp100,000,000 reference capital
	MaxConcurrentPositions int     `json:"max_concurrent_positions"` // default 4
	PartialTP1Fraction     float64 `json:"partial_tp1_fraction"`     // default 0.50 (take 50% at TP1, hold 50% for TP2/SL/expiry)
}

// DefaultCostConfig returns conservative IDX equity execution assumptions.
func DefaultCostConfig() CostConfig {
	return CostConfig{
		BuyFeePct:              0.15,
		SellFeePct:             0.25,
		EntrySlippagePct:       0.50,
		ExitSlippagePct:        0.50,
		InitialCapital:         100_000_000,
		MaxConcurrentPositions: 4,
		PartialTP1Fraction:     0.50,
	}
}

// TickerSeries pairs an instrument master record with its full chronological bar history.
type TickerSeries struct {
	Instrument instruments.Record
	Bars       []indicators.Bar // sorted ascending
}

// RunOptions controls a backtest execution.
type RunOptions struct {
	Name            string
	StartDate       time.Time
	EndDate         time.Time
	Provider        string
	AdjustmentType  string
	Strategy        scanner.StrategyConfig
	Costs           CostConfig
	WalkForwardFold bool
}

// SimulatedTrade captures the complete lifecycle and metrics of a single simulated signal.
type SimulatedTrade struct {
	Symbol          string         `json:"symbol"`
	SignalDate      string         `json:"signal_date"`
	EntryDate       *string        `json:"entry_date"`
	ExitDate        *string        `json:"exit_date"`
	EntryPrice      *decimal.Fixed `json:"entry_price"`
	ExitPrice       *decimal.Fixed `json:"exit_price"`
	StopLossPrice   *decimal.Fixed `json:"stop_loss_price"`
	TP1Price        *decimal.Fixed `json:"tp1_price"`
	TP2Price        *decimal.Fixed `json:"tp2_price"`
	Status          string         `json:"status"`
	ExitReason      string         `json:"exit_reason"`
	TP1Hit          bool           `json:"tp1_hit"`
	TP2Hit          bool           `json:"tp2_hit"`
	HoldingSessions int            `json:"holding_sessions"`
	GrossReturnPct  float64        `json:"gross_return_pct"`
	NetReturnPct    float64        `json:"net_return_pct"`
	CostsPct        float64        `json:"costs_pct"`
	MAEPct          float64        `json:"mae_pct"`
	MFEPct          float64        `json:"mfe_pct"`
	Score           float64        `json:"score"`
	ScoreBand       string         `json:"score_band"`
	MarketRegime    string         `json:"market_regime"`
	FoldName        string         `json:"fold_name,omitempty"`
}

// SliceMetrics summarizes performance for a subgroup (year, regime, score band, ticker).
type SliceMetrics struct {
	TradeCount      int     `json:"trade_count"`
	WinRatePct      float64 `json:"win_rate_pct"`
	AvgNetReturnPct float64 `json:"avg_net_return_pct"`
	ProfitFactor    float64 `json:"profit_factor"`
}

// MetricsSummary contains all PRD Section 5.2 backtest evaluation metrics.
type MetricsSummary struct {
	SignalCount             int                     `json:"signal_count"`
	CompletedTrades         int                     `json:"completed_trades"`
	InvalidatedSignals      int                     `json:"invalidated_signals"`
	WinRatePct              float64                 `json:"win_rate_pct"`
	TP1HitRatePct           float64                 `json:"tp1_hit_rate_pct"`
	TP2HitRatePct           float64                 `json:"tp2_hit_rate_pct"`
	StopLossRatePct         float64                 `json:"stop_loss_rate_pct"`
	ExpiryRatePct           float64                 `json:"expiry_rate_pct"`
	AvgNetReturnPct         float64                 `json:"avg_net_return_pct"`
	MedianNetReturnPct      float64                 `json:"median_net_return_pct"`
	ProfitFactor            float64                 `json:"profit_factor"`
	ExpectancyPct           float64                 `json:"expectancy_pct"`
	MaxDrawdownPct          float64                 `json:"max_drawdown_pct"`
	TotalPortfolioReturnPct float64                 `json:"total_portfolio_return_pct"`
	AvgMAEPct               float64                 `json:"avg_mae_pct"`
	MedianMAEPct            float64                 `json:"median_mae_pct"`
	AvgMFEPct               float64                 `json:"avg_mfe_pct"`
	MedianMFEPct            float64                 `json:"median_mfe_pct"`
	AvgHoldingSessions      float64                 `json:"avg_holding_sessions"`
	MedianHoldingSessions   float64                 `json:"median_holding_sessions"`
	ByYear                  map[string]SliceMetrics `json:"by_year"`
	ByRegime                map[string]SliceMetrics `json:"by_regime"`
	ByScoreBand             map[string]SliceMetrics `json:"by_score_band"`
	ByTicker                map[string]SliceMetrics `json:"by_ticker"`
}

// EquityPoint represents one point on the simulated portfolio equity curve.
type EquityPoint struct {
	Date          string  `json:"date"`
	Equity        float64 `json:"equity"`
	DrawdownPct   float64 `json:"drawdown_pct"`
	OpenPositions int     `json:"open_positions"`
}

// CoverageDisclosure documents actual data span and survivorship limitations (PRD 5.3).
type CoverageDisclosure struct {
	StartDate               string `json:"start_date"`
	EndDate                 string `json:"end_date"`
	CalendarDays            int    `json:"calendar_days"`
	TradingSessions         int    `json:"trading_sessions"`
	TickersEvaluated        int    `json:"tickers_evaluated"`
	InactiveTickersIncluded int    `json:"inactive_tickers_included"`
	LimitedHistoryWarning   string `json:"limited_history_warning,omitempty"`
	SurvivorshipNote        string `json:"survivorship_note"`
	ExecutionAssumptions    string `json:"execution_assumptions"`
}

// WalkForwardFold summarizes one chronological out-of-sample split.
type WalkForwardFold struct {
	Name               string         `json:"name"`
	TrainStart         string         `json:"train_start"`
	TrainEnd           string         `json:"train_end"`
	ValidationStart    string         `json:"validation_start"`
	ValidationEnd      string         `json:"validation_end"`
	TestStart          string         `json:"test_start"`
	TestEnd            string         `json:"test_end"`
	OutOfSampleMetrics MetricsSummary `json:"out_of_sample_metrics"`
}

// WalkForwardReport aggregates chronological train/validation/test splits.
type WalkForwardReport struct {
	Method string            `json:"method"`
	Folds  []WalkForwardFold `json:"folds"`
	Note   string            `json:"note"`
}

// RunRecord represents a complete persisted backtest run.
type RunRecord struct {
	ID                 uint64             `json:"id"`
	Name               string             `json:"name"`
	StartDate          string             `json:"start_date"`
	EndDate            string             `json:"end_date"`
	Provider           string             `json:"provider"`
	AdjustmentType     string             `json:"adjustment_type"`
	StrategyConfigID   uint64             `json:"strategy_config_id"`
	StrategyVersion    string             `json:"strategy_version,omitempty"`
	CostConfig         CostConfig         `json:"cost_config"`
	Status             string             `json:"status"`
	Summary            *MetricsSummary    `json:"summary,omitempty"`
	WalkForward        *WalkForwardReport `json:"walk_forward,omitempty"`
	EquityCurve        []EquityPoint      `json:"equity_curve,omitempty"`
	CoverageDisclosure CoverageDisclosure `json:"coverage_disclosure"`
	Trades             []SimulatedTrade   `json:"trades,omitempty"`
	StartedAt          time.Time          `json:"started_at"`
	FinishedAt         *time.Time         `json:"finished_at"`
	ErrorMessage       string             `json:"error_message,omitempty"`
}
