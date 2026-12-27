package scanner

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/wahyudi-komite/idx-swing/backend/internal/decimal"
)

// StrategyConfig holds all configurable thresholds and weights for the IDX swing scanner.
// Every scan run and backtest persists a versioned snapshot of StrategyConfig.
type StrategyConfig struct {
	VersionName string `json:"version_name"`

	// Universe & hard risk filters (PRD Section 4.1 & 4.2)
	MinPrice                  decimal.Fixed `json:"min_price"`
	MaxPrice                  decimal.Fixed `json:"max_price"`
	MinActiveSessions20       int           `json:"min_active_sessions_20"`
	ExpectedWindowSessions    int           `json:"expected_window_sessions"`
	MinMedianValueTraded20    decimal.Fixed `json:"min_median_value_traded_20"`
	MinWarmupBars             int           `json:"min_warmup_bars"`
	MaxSuspiciousJumpRatio    float64       `json:"max_suspicious_jump_ratio"`
	ExcludedListingStatuses   []string      `json:"excluded_listing_statuses"`
	ExcludeSpecialNotations   bool          `json:"exclude_special_notations"`
	RequireProviderValueTrade bool          `json:"require_provider_value_traded"`

	// Weighted scoring thresholds (PRD Section 4.3)
	WeightTrend       float64 `json:"weight_trend"`
	WeightAccum       float64 `json:"weight_accumulation"`
	WeightMomentum    float64 `json:"weight_momentum"`
	WeightBreakout    float64 `json:"weight_breakout"`
	WeightLiquidity   float64 `json:"weight_liquidity"`
	MinQualifyScore   float64 `json:"min_qualify_score"`
	StrongScoreCutoff float64 `json:"strong_score_cutoff"`
	MaxDailyPick      int     `json:"max_daily_candidates"`

	// Indicator baseline parameters (PRD Section 4.4)
	RSIPreferredLow  float64 `json:"rsi_preferred_low"`
	RSIPreferredHigh float64 `json:"rsi_preferred_high"`
	RSIOverbought    float64 `json:"rsi_overbought"`
	StrongRVOL       float64 `json:"strong_relative_volume"`

	// Trade research horizon parameters (PRD Section 1 & 5.1)
	TP1Pct          float64 `json:"tp1_pct"`
	TP2Pct          float64 `json:"tp2_pct"`
	StopLossPct     float64 `json:"stop_loss_pct"`
	MaxHoldSessions int     `json:"max_hold_sessions"`
}

// DefaultConfig returns the baseline strategy specification from PRD Section 4 & 5.
func DefaultConfig() StrategyConfig {
	return StrategyConfig{
		VersionName:               "v1.0.0-baseline",
		MinPrice:                  decimal.FromInt(50),
		MaxPrice:                  decimal.FromInt(250),
		MinActiveSessions20:       15,
		ExpectedWindowSessions:    20,
		MinMedianValueTraded20:    decimal.FromInt(1_000_000_000), // Rp1,000,000,000
		MinWarmupBars:             50,
		MaxSuspiciousJumpRatio:    2.5,
		ExcludedListingStatuses:   []string{"suspended", "delisted", "special_monitoring", "fca"},
		ExcludeSpecialNotations:   true,
		RequireProviderValueTrade: true,

		WeightTrend:       25,
		WeightAccum:       25,
		WeightMomentum:    15,
		WeightBreakout:    20,
		WeightLiquidity:   15,
		MinQualifyScore:   75,
		StrongScoreCutoff: 85,
		MaxDailyPick:      15,

		RSIPreferredLow:  45,
		RSIPreferredHigh: 60,
		RSIOverbought:    70,
		StrongRVOL:       1.5,

		TP1Pct:          10.0,
		TP2Pct:          15.0,
		StopLossPct:     5.0,
		MaxHoldSessions: 15,
	}
}

// Validate checks internal consistency of StrategyConfig.
func (c StrategyConfig) Validate() error {
	if c.MinPrice <= 0 || c.MaxPrice < c.MinPrice {
		return fmt.Errorf("invalid price universe [%s, %s]", c.MinPrice, c.MaxPrice)
	}
	if c.ExpectedWindowSessions < 1 || c.MinActiveSessions20 < 1 || c.MinActiveSessions20 > c.ExpectedWindowSessions {
		return fmt.Errorf("invalid active sessions rule: %d / %d", c.MinActiveSessions20, c.ExpectedWindowSessions)
	}
	if c.MinWarmupBars < 50 {
		return fmt.Errorf("min_warmup_bars must be >= 50 for MA50, got %d", c.MinWarmupBars)
	}
	sum := c.WeightTrend + c.WeightAccum + c.WeightMomentum + c.WeightBreakout + c.WeightLiquidity
	if sum < 99.99 || sum > 100.01 {
		return fmt.Errorf("scoring weights must sum to 100, got %.2f", sum)
	}
	if c.MinQualifyScore <= 0 || c.MinQualifyScore > 100 || c.StrongScoreCutoff < c.MinQualifyScore {
		return fmt.Errorf("invalid score cutoffs min=%.2f strong=%.2f", c.MinQualifyScore, c.StrongScoreCutoff)
	}
	if c.MaxDailyPick < 1 {
		return fmt.Errorf("max_daily_candidates must be >= 1")
	}
	if c.TP1Pct <= 0 || c.TP2Pct < c.TP1Pct || c.StopLossPct <= 0 || c.MaxHoldSessions < 1 {
		return fmt.Errorf("invalid trade horizon parameters")
	}
	return nil
}

// Hash returns a deterministic SHA-256 hex digest of the canonical JSON config.
func (c StrategyConfig) Hash() (string, error) {
	raw, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}
