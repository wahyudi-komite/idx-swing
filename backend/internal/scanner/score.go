package scanner

import (
	"fmt"
	"math"

	"github.com/wahyudi-komite/idx-swing/backend/internal/decimal"
	"github.com/wahyudi-komite/idx-swing/backend/internal/indicators"
)

const (
	BandStrong     = "strong"
	BandQualifying = "qualifying"
	BandWatchlist  = "watchlist"
	BandRejected   = "rejected"
)

// ComponentScores stores exact points earned in each PRD Section 4.3 category.
type ComponentScores struct {
	Trend        float64 `json:"trend"`        // max 25
	Accumulation float64 `json:"accumulation"` // max 25
	Momentum     float64 `json:"momentum"`     // max 15
	Breakout     float64 `json:"breakout"`     // max 20
	Liquidity    float64 `json:"liquidity"`    // max 15
}

// EvidenceItem documents a positive or cautionary signal contributing to the score.
type EvidenceItem struct {
	Category string  `json:"category"`
	Code     string  `json:"code"`
	Points   float64 `json:"points"`
	Detail   string  `json:"detail"`
}

// ScoreOutcome holds the deterministic, explainable scoring result.
type ScoreOutcome struct {
	TotalScore   float64         `json:"total_score"`
	ScoreBand    string          `json:"score_band"`
	Qualified    bool            `json:"qualified"`
	Components   ComponentScores `json:"component_scores"`
	Evidence     []EvidenceItem  `json:"evidence"`
	RiskWarnings []string        `json:"risk_warnings"`
}

// ScoreCandidate computes the deterministic 0–100 weighted score for a ticker that
// has already passed all hard eligibility filters.
//
// Each category is computed on a 0..1 normalized sub-score and scaled by the
// configured category weight (default 25 / 25 / 15 / 20 / 15 = 100).
func ScoreCandidate(snap indicators.Snapshot, activeSessions20 int, cfg StrategyConfig) ScoreOutcome {
	out := ScoreOutcome{
		Evidence:     make([]EvidenceItem, 0),
		RiskWarnings: make([]string, 0),
	}

	// 1. Trend / Higher Low (baseline max 25)
	trendNorm := 0.0
	if snap.HigherLowDetected {
		trendNorm += 0.36
		out.Evidence = append(out.Evidence, EvidenceItem{
			Category: "trend", Code: "HIGHER_LOW", Points: round2(0.36 * cfg.WeightTrend),
			Detail: "Recent 10-session low holds above prior 10-session swing low",
		})
	}
	if snap.MA20 != nil && snap.Close >= *snap.MA20 {
		trendNorm += 0.24
		out.Evidence = append(out.Evidence, EvidenceItem{
			Category: "trend", Code: "ABOVE_MA20", Points: round2(0.24 * cfg.WeightTrend),
			Detail: fmt.Sprintf("Close %.2f above MA20 %.2f", snap.Close, *snap.MA20),
		})
	}
	if snap.MA50 != nil && snap.Close >= *snap.MA50 {
		trendNorm += 0.20
		out.Evidence = append(out.Evidence, EvidenceItem{
			Category: "trend", Code: "ABOVE_MA50", Points: round2(0.20 * cfg.WeightTrend),
			Detail: fmt.Sprintf("Close %.2f above MA50 %.2f", snap.Close, *snap.MA50),
		})
	}
	if snap.MA5 != nil && snap.MA20 != nil && snap.MA50 != nil {
		if *snap.MA5 >= *snap.MA20 && *snap.MA20 >= *snap.MA50 {
			trendNorm += 0.20
			out.Evidence = append(out.Evidence, EvidenceItem{
				Category: "trend", Code: "MA_BULLISH_ALIGN", Points: round2(0.20 * cfg.WeightTrend),
				Detail: "Bullish MA alignment (MA5 >= MA20 >= MA50)",
			})
		} else if *snap.MA5 >= *snap.MA20 {
			trendNorm += 0.10
			out.Evidence = append(out.Evidence, EvidenceItem{
				Category: "trend", Code: "MA5_ABOVE_MA20", Points: round2(0.10 * cfg.WeightTrend),
				Detail: "Short-term turning upward (MA5 >= MA20)",
			})
		}
	}
	out.Components.Trend = round2(clamp01(trendNorm) * cfg.WeightTrend)

	// 2. Accumulation / Volume (baseline max 25)
	accumNorm := 0.0
	if snap.RelativeVolume != nil {
		rvol := *snap.RelativeVolume
		switch {
		case rvol >= cfg.StrongRVOL && rvol <= 4.0:
			accumNorm += 0.36
			out.Evidence = append(out.Evidence, EvidenceItem{
				Category: "accumulation", Code: "STRONG_RVOL", Points: round2(0.36 * cfg.WeightAccum),
				Detail: fmt.Sprintf("Relative volume %.2fx vs 20d baseline (target >= %.1fx)", rvol, cfg.StrongRVOL),
			})
		case rvol >= 1.2 && rvol < cfg.StrongRVOL:
			accumNorm += 0.22
			out.Evidence = append(out.Evidence, EvidenceItem{
				Category: "accumulation", Code: "BUILDING_RVOL", Points: round2(0.22 * cfg.WeightAccum),
				Detail: fmt.Sprintf("Relative volume building at %.2fx", rvol),
			})
		case rvol > 4.0:
			accumNorm += 0.16
			out.RiskWarnings = append(out.RiskWarnings, fmt.Sprintf("Abnormal volume spike (%.2fx) — verify for climax/distribution risk", rvol))
		}
	}
	if snap.BullishVolumeShare20 != nil {
		share := *snap.BullishVolumeShare20
		if share >= 0.58 {
			accumNorm += 0.36
			out.Evidence = append(out.Evidence, EvidenceItem{
				Category: "accumulation", Code: "BULLISH_VOL_DOMINANCE", Points: round2(0.36 * cfg.WeightAccum),
				Detail: fmt.Sprintf("Outlier-capped up-day volume share %.0f%% over 20 sessions", share*100),
			})
		} else if share >= 0.52 {
			accumNorm += 0.20
			out.Evidence = append(out.Evidence, EvidenceItem{
				Category: "accumulation", Code: "MODERATE_UP_VOL", Points: round2(0.20 * cfg.WeightAccum),
				Detail: fmt.Sprintf("Up-day volume share %.0f%% over 20 sessions", share*100),
			})
		}
	}
	if snap.PullbackVolumeRatio10 != nil {
		pb := *snap.PullbackVolumeRatio10
		if pb <= 0.80 {
			accumNorm += 0.28
			out.Evidence = append(out.Evidence, EvidenceItem{
				Category: "accumulation", Code: "PULLBACK_VOL_CONTRACTION", Points: round2(0.28 * cfg.WeightAccum),
				Detail: fmt.Sprintf("Down-day volume contracting (%.2fx of up-day volume)", pb),
			})
		} else if pb <= 0.95 {
			accumNorm += 0.14
		}
	}
	out.Components.Accumulation = round2(clamp01(accumNorm) * cfg.WeightAccum)

	// 3. Momentum (baseline max 15) — rewards improving momentum without chasing overextension
	momNorm := 0.0
	if snap.RSI14 != nil {
		rsi := *snap.RSI14
		switch {
		case rsi >= cfg.RSIPreferredLow && rsi <= cfg.RSIPreferredHigh:
			momNorm += 0.48
			out.Evidence = append(out.Evidence, EvidenceItem{
				Category: "momentum", Code: "RSI_IDEAL_ZONE", Points: round2(0.48 * cfg.WeightMomentum),
				Detail: fmt.Sprintf("RSI(14) at %.1f inside early-accumulation zone (%.0f–%.0f)", rsi, cfg.RSIPreferredLow, cfg.RSIPreferredHigh),
			})
		case rsi > cfg.RSIPreferredHigh && rsi <= cfg.RSIOverbought:
			momNorm += 0.30
			out.Evidence = append(out.Evidence, EvidenceItem{
				Category: "momentum", Code: "RSI_CONSTRUCTIVE", Points: round2(0.30 * cfg.WeightMomentum),
				Detail: fmt.Sprintf("RSI(14) at %.1f showing steady strength below overbought", rsi),
			})
		case rsi >= 40 && rsi < cfg.RSIPreferredLow:
			momNorm += 0.18
		case rsi > cfg.RSIOverbought:
			out.RiskWarnings = append(out.RiskWarnings, fmt.Sprintf("RSI(14) at %.1f is extended (> %.0f); avoid chasing", rsi, cfg.RSIOverbought))
		}
	}
	if snap.RSISlope3 != nil && *snap.RSISlope3 > 0 {
		momNorm += 0.26
		out.Evidence = append(out.Evidence, EvidenceItem{
			Category: "momentum", Code: "RSI_IMPROVING", Points: round2(0.26 * cfg.WeightMomentum),
			Detail: fmt.Sprintf("RSI(14) improved by +%.1f over last 3 sessions", *snap.RSISlope3),
		})
	}
	if snap.ROC5 != nil {
		roc5 := *snap.ROC5
		switch {
		case roc5 >= 1.0 && roc5 <= 12.0:
			momNorm += 0.26
			out.Evidence = append(out.Evidence, EvidenceItem{
				Category: "momentum", Code: "CONTROLLED_ROC5", Points: round2(0.26 * cfg.WeightMomentum),
				Detail: fmt.Sprintf("Controlled 5-session advance (+%.1f%%) without vertical chase", roc5),
			})
		case roc5 > 18.0:
			momNorm -= 0.25
			out.RiskWarnings = append(out.RiskWarnings, fmt.Sprintf("Extended 5-session surge (+%.1f%%) — late-entry risk", roc5))
		}
	}
	if snap.DailyChangePct != nil && *snap.DailyChangePct > 12.0 {
		momNorm -= 0.25
		out.RiskWarnings = append(out.RiskWarnings, fmt.Sprintf("Large single-day spike (+%.1f%%) — chasing penalty applied", *snap.DailyChangePct))
	}
	out.Components.Momentum = round2(clamp01(momNorm) * cfg.WeightMomentum)

	// 4. Early Breakout Potential / Compression (baseline max 20)
	brkNorm := 0.0
	if snap.CompressionRatio != nil {
		cr := *snap.CompressionRatio
		if cr <= 0.80 {
			brkNorm += 0.40
			out.Evidence = append(out.Evidence, EvidenceItem{
				Category: "breakout", Code: "VOLATILITY_COMPRESSION", Points: round2(0.40 * cfg.WeightBreakout),
				Detail: fmt.Sprintf("Range tightening (ATR5/ATR20 = %.2f)", cr),
			})
		} else if cr <= 0.95 {
			brkNorm += 0.22
			out.Evidence = append(out.Evidence, EvidenceItem{
				Category: "breakout", Code: "MODERATE_COMPRESSION", Points: round2(0.22 * cfg.WeightBreakout),
				Detail: fmt.Sprintf("Moderate range contraction (ATR5/ATR20 = %.2f)", cr),
			})
		}
	}
	if snap.ProximityToResistance != nil {
		prox := *snap.ProximityToResistance
		if prox >= 0.92 && prox <= 1.00 {
			brkNorm += 0.35
			out.Evidence = append(out.Evidence, EvidenceItem{
				Category: "breakout", Code: "NEAR_RESISTANCE", Points: round2(0.35 * cfg.WeightBreakout),
				Detail: fmt.Sprintf("Price coiled at %.1f%% of 20d resistance (Rp%.2f)", prox*100, *snap.Resistance20),
			})
		} else if prox >= 0.87 && prox < 0.92 {
			brkNorm += 0.18
		}
	}
	if snap.ClosePositionInRange != nil && *snap.ClosePositionInRange >= 0.65 {
		brkNorm += 0.25
		out.Evidence = append(out.Evidence, EvidenceItem{
			Category: "breakout", Code: "STRONG_CLOSE_POSITION", Points: round2(0.25 * cfg.WeightBreakout),
			Detail: fmt.Sprintf("Closed in top %.0f%% of daily range", *snap.ClosePositionInRange*100),
		})
	}
	out.Components.Breakout = round2(clamp01(brkNorm) * cfg.WeightBreakout)

	// 5. Liquidity / Risk (baseline max 15)
	liqNorm := 0.0
	if snap.MedianValueTraded20 != nil {
		med := *snap.MedianValueTraded20
		switch {
		case med >= decimal.FromInt(5_000_000_000):
			liqNorm += 0.40
			out.Evidence = append(out.Evidence, EvidenceItem{
				Category: "liquidity", Code: "HIGH_LIQUIDITY", Points: round2(0.40 * cfg.WeightLiquidity),
				Detail: fmt.Sprintf("Strong median 20d traded value Rp%s", med.String2()),
			})
		case med >= decimal.FromInt(2_000_000_000):
			liqNorm += 0.30
			out.Evidence = append(out.Evidence, EvidenceItem{
				Category: "liquidity", Code: "SOLID_LIQUIDITY", Points: round2(0.30 * cfg.WeightLiquidity),
				Detail: fmt.Sprintf("Solid median 20d traded value Rp%s", med.String2()),
			})
		case med >= cfg.MinMedianValueTraded20:
			liqNorm += 0.20
		}
	}
	if activeSessions20 >= 19 {
		liqNorm += 0.30
		out.Evidence = append(out.Evidence, EvidenceItem{
			Category: "liquidity", Code: "CONSISTENT_ACTIVITY", Points: round2(0.30 * cfg.WeightLiquidity),
			Detail: fmt.Sprintf("Active in %d/20 expected IDX sessions", activeSessions20),
		})
	} else if activeSessions20 >= 17 {
		liqNorm += 0.20
	} else if activeSessions20 >= cfg.MinActiveSessions20 {
		liqNorm += 0.10
	}
	if snap.AvgGapPct20 != nil {
		gap := *snap.AvgGapPct20
		if gap <= 1.5 {
			liqNorm += 0.30
			out.Evidence = append(out.Evidence, EvidenceItem{
				Category: "liquidity", Code: "LOW_GAP_RISK", Points: round2(0.30 * cfg.WeightLiquidity),
				Detail: fmt.Sprintf("Controlled average overnight gap (%.2f%%)", gap),
			})
		} else if gap <= 3.0 {
			liqNorm += 0.15
		} else {
			out.RiskWarnings = append(out.RiskWarnings, fmt.Sprintf("Elevated overnight gap risk (avg %.2f%%)", gap))
		}
	}
	if snap.ATRPct != nil && *snap.ATRPct > 8.0 {
		out.RiskWarnings = append(out.RiskWarnings, fmt.Sprintf("High daily volatility (ATR14 = %.1f%% of price)", *snap.ATRPct))
	}
	out.Components.Liquidity = round2(clamp01(liqNorm) * cfg.WeightLiquidity)

	total := round2(
		out.Components.Trend +
			out.Components.Accumulation +
			out.Components.Momentum +
			out.Components.Breakout +
			out.Components.Liquidity,
	)
	if total > 100 {
		total = 100
	}
	out.TotalScore = total

	switch {
	case total >= cfg.StrongScoreCutoff:
		out.ScoreBand = BandStrong
		out.Qualified = true
	case total >= cfg.MinQualifyScore:
		out.ScoreBand = BandQualifying
		out.Qualified = true
	default:
		out.ScoreBand = BandWatchlist
		out.Qualified = false
	}

	return out
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
