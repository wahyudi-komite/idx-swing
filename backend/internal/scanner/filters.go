package scanner

import (
	"fmt"
	"strings"
	"time"

	"github.com/wahyudi-komite/idx-swing/backend/internal/calendar"
	"github.com/wahyudi-komite/idx-swing/backend/internal/indicators"
	"github.com/wahyudi-komite/idx-swing/backend/internal/instruments"
)

// Hard-filter rejection codes (PRD Section 4.2).
const (
	RejectStatusExcluded         = "STATUS_EXCLUDED"
	RejectDataQualityFailed      = "DATA_QUALITY_FAILED"
	RejectInsufficientActiveSess = "INSUFFICIENT_ACTIVE_SESSIONS"
	RejectLiquidityUnknown       = "LIQUIDITY_UNKNOWN"
	RejectLiquidityBelowMin      = "LIQUIDITY_BELOW_MIN"
	RejectPersistentDowntrend    = "PERSISTENT_DOWNTREND"
	RejectPriceOutOfUniverse     = "PRICE_OUT_OF_UNIVERSE"
	RejectIndicatorsUnavailable  = "INDICATORS_UNAVAILABLE"
	RejectAdjustmentInconsistent = "ADJUSTMENT_INCONSISTENT"
	RejectNonEquityAssetClass    = "NON_EQUITY_ASSET_CLASS"
)

// RejectionReason explains why a ticker failed a hard eligibility/risk filter.
type RejectionReason struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// TickerInput bundles all point-in-time data required to evaluate a single ticker for session T.
type TickerInput struct {
	Instrument instruments.Record
	Bars       []indicators.Bar // sorted ascending, all TradingDate <= ScanDate
	ScanDate   time.Time
}

// FilterOutcome reports whether hard filters passed plus audit counts and reasons.
type FilterOutcome struct {
	Passed           bool
	ActiveSessions20 int
	LatestBarDate    time.Time
	Snapshot         *indicators.Snapshot
	Reasons          []RejectionReason
}

// EvaluateHardFilters applies all PRD Section 4.2 eligibility and risk rules.
// Every applicable failure is recorded so audit logs and UI display complete explanations.
func EvaluateHardFilters(in TickerInput, cfg StrategyConfig, cal *calendar.Calendar) FilterOutcome {
	out := FilterOutcome{
		Reasons: make([]RejectionReason, 0),
	}

	// 0. Instrument asset class (ordinary equities)
	asset := strings.ToLower(strings.TrimSpace(in.Instrument.AssetClass))
	if asset != "" && asset != "equity" && asset != "stock" && asset != "ordinary_equity" {
		out.Reasons = append(out.Reasons, RejectionReason{
			Code:    RejectNonEquityAssetClass,
			Message: fmt.Sprintf("instrument asset_class %q is not ordinary equity", in.Instrument.AssetClass),
		})
	}

	// 1. Suspended, delisted, inactive, or excluded special monitoring / special notation
	if !in.Instrument.IsActive {
		out.Reasons = append(out.Reasons, RejectionReason{
			Code:    RejectStatusExcluded,
			Message: "instrument is marked inactive",
		})
	}
	listingStatus := strings.ToLower(strings.TrimSpace(in.Instrument.ListingStatus))
	for _, ex := range cfg.ExcludedListingStatuses {
		if listingStatus != "" && listingStatus == strings.ToLower(strings.TrimSpace(ex)) {
			out.Reasons = append(out.Reasons, RejectionReason{
				Code:    RejectStatusExcluded,
				Message: fmt.Sprintf("listing_status %q is excluded by policy", in.Instrument.ListingStatus),
			})
			break
		}
	}
	if cfg.ExcludeSpecialNotations && strings.TrimSpace(in.Instrument.SpecialNotation) != "" {
		out.Reasons = append(out.Reasons, RejectionReason{
			Code:    RejectStatusExcluded,
			Message: fmt.Sprintf("special notation %q is excluded by policy", in.Instrument.SpecialNotation),
		})
	}

	// 2. Data quality & staleness check
	if len(in.Bars) == 0 {
		out.Reasons = append(out.Reasons, RejectionReason{
			Code:    RejectDataQualityFailed,
			Message: "no OHLCV bars available on or before scan date",
		})
		return out
	}

	lastBar := in.Bars[len(in.Bars)-1]
	out.LatestBarDate = lastBar.TradingDate

	scanNorm := calendar.NormalizeDate(in.ScanDate)
	lastNorm := calendar.NormalizeDate(lastBar.TradingDate)
	if lastNorm.After(scanNorm) {
		out.Reasons = append(out.Reasons, RejectionReason{
			Code:    RejectDataQualityFailed,
			Message: "input series contains future bars beyond scan date",
		})
		return out
	}

	// Expected latest session must match the latest bar (no stale data for session T).
	expectedWindow := cal.ExpectedSessionsEndingAt(scanNorm, cfg.ExpectedWindowSessions)
	if len(expectedWindow) > 0 {
		latestExpected := expectedWindow[len(expectedWindow)-1]
		if lastNorm.Before(latestExpected) {
			out.Reasons = append(out.Reasons, RejectionReason{
				Code:    RejectDataQualityFailed,
				Message: fmt.Sprintf("stale data: latest bar is %s, expected %s", lastNorm.Format("2006-01-02"), latestExpected.Format("2006-01-02")),
			})
		}
	}

	// 6. Universe price check (Rp50–Rp250 inclusive)
	if lastBar.Close < cfg.MinPrice || lastBar.Close > cfg.MaxPrice {
		out.Reasons = append(out.Reasons, RejectionReason{
			Code:    RejectPriceOutOfUniverse,
			Message: fmt.Sprintf("latest close Rp%s is outside universe Rp%s–Rp%s", lastBar.Close.String2(), cfg.MinPrice.String2(), cfg.MaxPrice.String2()),
		})
	}

	// 3. Active trading sessions in latest 20 expected IDX sessions
	expectedSet := make(map[string]bool, len(expectedWindow))
	for _, d := range expectedWindow {
		expectedSet[d.Format("2006-01-02")] = true
	}
	activeCount := 0
	for _, b := range in.Bars {
		if expectedSet[b.TradingDate.Format("2006-01-02")] && !b.IsNoTrade && b.Volume > 0 {
			activeCount++
		}
	}
	out.ActiveSessions20 = activeCount
	if activeCount < cfg.MinActiveSessions20 {
		out.Reasons = append(out.Reasons, RejectionReason{
			Code:    RejectInsufficientActiveSess,
			Message: fmt.Sprintf("only %d active sessions in latest %d expected IDX sessions (min %d)", activeCount, cfg.ExpectedWindowSessions, cfg.MinActiveSessions20),
		})
	}

	// Compute indicators strictly point-in-time
	snap, err := indicators.Compute(in.Bars)
	if err != nil {
		out.Reasons = append(out.Reasons, RejectionReason{
			Code:    RejectDataQualityFailed,
			Message: fmt.Sprintf("indicator calculation failed: %s", err.Error()),
		})
		return out
	}
	out.Snapshot = &snap

	// 7. Required indicator inputs & warm-up availability
	if snap.TradedBars < cfg.MinWarmupBars || snap.MA5 == nil || snap.MA20 == nil || snap.MA50 == nil ||
		snap.RSI14 == nil || snap.RelativeVolume == nil || snap.ATR14 == nil || snap.CompressionRatio == nil {
		out.Reasons = append(out.Reasons, RejectionReason{
			Code:    RejectIndicatorsUnavailable,
			Message: fmt.Sprintf("insufficient warm-up history (%d traded bars; min %d required for MA50/RSI14/ATR/RVOL)", snap.TradedBars, cfg.MinWarmupBars),
		})
	}

	// 4. Liquidity filter: median 20-session provider-supplied traded value >= Rp1B
	if snap.MedianValueTraded20 == nil {
		if cfg.RequireProviderValueTrade {
			out.Reasons = append(out.Reasons, RejectionReason{
				Code:    RejectLiquidityUnknown,
				Message: fmt.Sprintf("provider-supplied traded value unavailable (%d/20 sessions covered); conservative policy rejects unknown liquidity", snap.ValueTradedCoverage20),
			})
		}
	} else if *snap.MedianValueTraded20 < cfg.MinMedianValueTraded20 {
		out.Reasons = append(out.Reasons, RejectionReason{
			Code:    RejectLiquidityBelowMin,
			Message: fmt.Sprintf("median 20d traded value Rp%s is below minimum Rp%s", snap.MedianValueTraded20.String2(), cfg.MinMedianValueTraded20.String2()),
		})
	}

	// 5. Persistent downtrend / repeated lower lows
	if snap.PersistentDowntrend {
		out.Reasons = append(out.Reasons, RejectionReason{
			Code:    RejectPersistentDowntrend,
			Message: "persistent downtrend with repeated lower lows detected",
		})
	}

	// 8. Corporate-action adjustment inconsistency check
	if cfg.MaxSuspiciousJumpRatio > 1.0 && snap.SuspiciousJumpRatio > cfg.MaxSuspiciousJumpRatio {
		out.Reasons = append(out.Reasons, RejectionReason{
			Code:    RejectAdjustmentInconsistent,
			Message: fmt.Sprintf("implausible single-day price ratio %.2fx in last 50 sessions suggests unadjusted split/corporate action", snap.SuspiciousJumpRatio),
		})
	}

	out.Passed = len(out.Reasons) == 0
	return out
}
