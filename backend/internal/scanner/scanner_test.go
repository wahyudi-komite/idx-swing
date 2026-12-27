package scanner

import (
	"testing"
	"time"

	"github.com/wahyudi-komite/idx-swing/backend/internal/calendar"
	"github.com/wahyudi-komite/idx-swing/backend/internal/decimal"
	"github.com/wahyudi-komite/idx-swing/backend/internal/indicators"
	"github.com/wahyudi-komite/idx-swing/backend/internal/instruments"
)

func buildIdealAccumulationBars(cal *calendar.Calendar, endDate time.Time, count int, basePrice int64, valueTraded int64) []indicators.Bar {
	dates := cal.ExpectedSessionsEndingAt(endDate, count)
	bars := make([]indicators.Bar, count)
	for i, dt := range dates {
		// Gentle accumulation: slight base-building with higher lows, modest RSI (~55),
		// pullback volume contraction, volatility tightening in final 10 bars, and 1.8x volume at end.
		step := int64(0)
		if i < 20 {
			step = int64(i / 4) // 0..4
		} else if i < 40 {
			step = int64(5 + (i-20)/5) // 5..8
		} else {
			// Gentle alternating up/down near resistance with higher low
			offset := int64((i - 40) / 3)
			if i%3 == 1 {
				offset-- // small healthy pullback
			}
			step = 9 + offset
		}
		c := basePrice + step
		rng := int64(5)
		if i >= count-8 {
			rng = 2 // range compression
		}
		o := c - 1
		if i%3 == 1 && i >= 35 && i < count-1 {
			o = c + 1 // down day
		}
		h := c + rng
		l := c - rng
		if i == count-1 {
			// Coiled strong close near resistance without chasing vertically
			o = c - 1
			h = c + 1
			l = c - 2
		}

		vol := uint64(12_000_000)
		if i > 0 && c < bars[i-1].Close.IntPart() {
			vol = 6_000_000 // pullback volume contraction
		}
		if i == count-1 {
			vol = 20_000_000 // ~1.8x relative volume
		}
		val := decimal.FromInt(valueTraded)
		bars[i] = indicators.Bar{
			TradingDate: dt,
			Open:        decimal.FromInt(o),
			High:        decimal.FromInt(h),
			Low:         decimal.FromInt(l),
			Close:       decimal.FromInt(c),
			Volume:      vol,
			ValueTraded: &val,
		}
	}
	return bars
}

func TestHardFiltersRejectAllInvalidConditions(t *testing.T) {
	jkt, _ := time.LoadLocation("Asia/Jakarta")
	cal := calendar.New(nil, jkt)
	cfg := DefaultConfig()
	cfg.MaxDailyPick = 4
	scanDate := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)

	goodBars := buildIdealAccumulationBars(cal, scanDate, 60, 110, 3_000_000_000)
	baseInst := instruments.Record{ID: 1, Symbol: "GOOD", CompanyName: "Good Co", AssetClass: "equity", IsActive: true}

	t.Run("ideal candidate passes hard filters and qualifies", func(t *testing.T) {
		f := EvaluateHardFilters(TickerInput{Instrument: baseInst, Bars: goodBars, ScanDate: scanDate}, cfg, cal)
		if !f.Passed {
			t.Fatalf("expected ideal candidate to pass hard filters, got reasons: %+v", f.Reasons)
		}
		sc := ScoreCandidate(*f.Snapshot, f.ActiveSessions20, cfg)
		if !sc.Qualified || sc.TotalScore < 75 {
			t.Fatalf("expected ideal candidate score >= 75, got %.2f (components=%+v warnings=%v)", sc.TotalScore, sc.Components, sc.RiskWarnings)
		}
	})

	t.Run("special notation rejected", func(t *testing.T) {
		inst := baseInst
		inst.SpecialNotation = "X"
		f := EvaluateHardFilters(TickerInput{Instrument: inst, Bars: goodBars, ScanDate: scanDate}, cfg, cal)
		if f.Passed || !hasReason(f.Reasons, RejectStatusExcluded) {
			t.Fatalf("expected STATUS_EXCLUDED, got passed=%v reasons=%+v", f.Passed, f.Reasons)
		}
	})

	t.Run("price outside Rp50-250 rejected", func(t *testing.T) {
		highBars := buildIdealAccumulationBars(cal, scanDate, 60, 300, 3_000_000_000)
		f := EvaluateHardFilters(TickerInput{Instrument: baseInst, Bars: highBars, ScanDate: scanDate}, cfg, cal)
		if f.Passed || !hasReason(f.Reasons, RejectPriceOutOfUniverse) {
			t.Fatalf("expected PRICE_OUT_OF_UNIVERSE, got %+v", f.Reasons)
		}
	})

	t.Run("missing provider traded value rejected conservatively", func(t *testing.T) {
		noValBars := append([]indicators.Bar(nil), goodBars...)
		for i := range noValBars {
			noValBars[i].ValueTraded = nil
		}
		f := EvaluateHardFilters(TickerInput{Instrument: baseInst, Bars: noValBars, ScanDate: scanDate}, cfg, cal)
		if f.Passed || !hasReason(f.Reasons, RejectLiquidityUnknown) {
			t.Fatalf("expected LIQUIDITY_UNKNOWN, got %+v", f.Reasons)
		}
	})

	t.Run("low liquidity below Rp1B rejected", func(t *testing.T) {
		lowLiq := buildIdealAccumulationBars(cal, scanDate, 60, 110, 500_000_000)
		f := EvaluateHardFilters(TickerInput{Instrument: baseInst, Bars: lowLiq, ScanDate: scanDate}, cfg, cal)
		if f.Passed || !hasReason(f.Reasons, RejectLiquidityBelowMin) {
			t.Fatalf("expected LIQUIDITY_BELOW_MIN, got %+v", f.Reasons)
		}
	})

	t.Run("stale data rejected", func(t *testing.T) {
		staleBars := goodBars[:len(goodBars)-1]
		f := EvaluateHardFilters(TickerInput{Instrument: baseInst, Bars: staleBars, ScanDate: scanDate}, cfg, cal)
		if f.Passed || !hasReason(f.Reasons, RejectDataQualityFailed) {
			t.Fatalf("expected DATA_QUALITY_FAILED for stale bars, got %+v", f.Reasons)
		}
	})

	t.Run("insufficient active sessions rejected", func(t *testing.T) {
		sparse := append([]indicators.Bar(nil), goodBars...)
		for i := len(sparse) - 10; i < len(sparse)-2; i++ {
			sparse[i].IsNoTrade = true
			sparse[i].Volume = 0
		}
		f := EvaluateHardFilters(TickerInput{Instrument: baseInst, Bars: sparse, ScanDate: scanDate}, cfg, cal)
		if f.Passed || !hasReason(f.Reasons, RejectInsufficientActiveSess) {
			t.Fatalf("expected INSUFFICIENT_ACTIVE_SESSIONS, got %+v", f.Reasons)
		}
	})

	t.Run("corporate action jump inconsistency rejected", func(t *testing.T) {
		splitBars := append([]indicators.Bar(nil), goodBars...)
		for i := 0; i < 30; i++ {
			splitBars[i].Open = decimal.FromInt(400)
			splitBars[i].High = decimal.FromInt(405)
			splitBars[i].Low = decimal.FromInt(395)
			splitBars[i].Close = decimal.FromInt(400)
		}
		f := EvaluateHardFilters(TickerInput{Instrument: baseInst, Bars: splitBars, ScanDate: scanDate}, cfg, cal)
		if f.Passed || !hasReason(f.Reasons, RejectAdjustmentInconsistent) {
			t.Fatalf("expected ADJUSTMENT_INCONSISTENT, got %+v", f.Reasons)
		}
	})
}

func TestEvaluateUniverseCapsAtFourAndIsDeterministic(t *testing.T) {
	jkt, _ := time.LoadLocation("Asia/Jakarta")
	cal := calendar.New(nil, jkt)
	cfg := DefaultConfig()
	cfg.MaxDailyPick = 4
	scanDate := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)

	// Create 6 strong candidates + 2 rejected tickers -> must return at most 4 qualified!
	inputs := make([]TickerInput, 0, 8)
	syms := []string{"AAA", "BBB", "CCC", "DDD", "EEE", "FFF"}
	for i, sym := range syms {
		liq := int64((i + 2) * 1_500_000_000)
		inputs = append(inputs, TickerInput{
			Instrument: instruments.Record{ID: uint64(i + 1), Symbol: sym, AssetClass: "equity", IsActive: true},
			Bars:       buildIdealAccumulationBars(cal, scanDate, 60, 110, liq),
			ScanDate:   scanDate,
		})
	}
	inputs = append(inputs, TickerInput{
		Instrument: instruments.Record{ID: 99, Symbol: "SUSP", AssetClass: "equity", ListingStatus: "suspended", IsActive: true},
		Bars:       buildIdealAccumulationBars(cal, scanDate, 60, 110, 5_000_000_000),
		ScanDate:   scanDate,
	})

	b1, err := EvaluateUniverse(inputs, cfg, cal)
	if err != nil {
		t.Fatal(err)
	}
	if b1.QualifiedCount != 4 {
		t.Fatalf("expected max 4 qualified candidates, got %d", b1.QualifiedCount)
	}
	if b1.RejectionBreakdown[RejectStatusExcluded] != 1 {
		t.Fatalf("expected 1 STATUS_EXCLUDED in rejection breakdown, got %+v", b1.RejectionBreakdown)
	}

	// Deterministic replay must produce exact same ordered symbols & scores
	b2, err := EvaluateUniverse(inputs, cfg, cal)
	if err != nil {
		t.Fatal(err)
	}
	for i := range b1.Qualified {
		if b1.Qualified[i].Symbol != b2.Qualified[i].Symbol || b1.Qualified[i].TotalScore != b2.Qualified[i].TotalScore {
			t.Fatalf("non-deterministic result at rank %d", i+1)
		}
	}

	// Fewer than 4 qualifying returns fewer without relaxing filters
	bSmall, err := EvaluateUniverse(inputs[:2], cfg, cal)
	if err != nil {
		t.Fatal(err)
	}
	if bSmall.QualifiedCount != 2 {
		t.Fatalf("expected 2 qualified candidates when only 2 exist, got %d", bSmall.QualifiedCount)
	}
}

func hasReason(reasons []RejectionReason, code string) bool {
	for _, r := range reasons {
		if r.Code == code {
			return true
		}
	}
	return false
}
