package backtest

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/wahyudi-komite/idx-swing/backend/internal/calendar"
	"github.com/wahyudi-komite/idx-swing/backend/internal/decimal"
	"github.com/wahyudi-komite/idx-swing/backend/internal/indicators"
	"github.com/wahyudi-komite/idx-swing/backend/internal/instruments"
	"github.com/wahyudi-komite/idx-swing/backend/internal/scanner"
)

func TestSimulateTradeConservativeExecutionRules(t *testing.T) {
	strat := scanner.DefaultConfig() // SL -5%, TP1 +10%, TP2 +15%, MaxHold 15
	cost := CostConfig{
		BuyFeePct:              0.15,
		SellFeePct:             0.25,
		EntrySlippagePct:       0.50,
		ExitSlippagePct:        0.50,
		InitialCapital:         100_000_000,
		MaxConcurrentPositions: 4,
		PartialTP1Fraction:     0.50,
	}
	sig := scanner.ScanResult{
		Symbol:      "BUMI",
		TradingDate: "2026-11-02",
		ClosePrice:  decimal.FromInt(100),
		TotalScore:  85,
		ScoreBand:   scanner.BandStrong,
		Qualified:   true,
	}

	d1 := time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC)
	d2 := time.Date(2026, 11, 4, 0, 0, 0, 0, time.UTC)

	t.Run("same-candle SL and TP touch assumes stop-loss FIRST", func(t *testing.T) {
		bars := []indicators.Bar{
			// Entry at open 100 (+0.5% slippage = 100.5). SL = 95.475, TP1 = 110.55, TP2 = 115.575.
			// Same bar touches BOTH low=90 and high=120 -> MUST assume stop-loss first!
			{TradingDate: d1, Open: decimal.FromInt(100), High: decimal.FromInt(120), Low: decimal.FromInt(90), Close: decimal.FromInt(115), Volume: 10_000_000},
		}
		tr := SimulateTrade(sig, bars, strat, cost, "bull")
		if tr.Status != scanner.SignalStopLossReached || tr.ExitReason != "stop_loss" {
			t.Fatalf("expected conservative stop_loss first, got status=%s reason=%s", tr.Status, tr.ExitReason)
		}
		if tr.NetReturnPct >= -5.0 {
			t.Fatalf("expected net return worse than -5%% after fees/slippage, got %.4f", tr.NetReturnPct)
		}
	})

	t.Run("opening gap below stop-loss fills at worse open price", func(t *testing.T) {
		bars := []indicators.Bar{
			{TradingDate: d1, Open: decimal.FromInt(100), High: decimal.FromInt(103), Low: decimal.FromInt(99), Close: decimal.FromInt(101), Volume: 10_000_000},
			// Day 2 gaps down to 85 (well below SL ~95.475)
			{TradingDate: d2, Open: decimal.FromInt(85), High: decimal.FromInt(96), Low: decimal.FromInt(84), Close: decimal.FromInt(90), Volume: 15_000_000},
		}
		tr := SimulateTrade(sig, bars, strat, cost, "bear")
		if tr.ExitReason != "gap_stop_loss" {
			t.Fatalf("expected gap_stop_loss, got %s", tr.ExitReason)
		}
		// Exit fill must be near 85*(1-0.005)=84.575, NOT ~95.475
		if tr.ExitPrice == nil || tr.ExitPrice.Float64() > 86.0 {
			t.Fatalf("expected gap fill <= 86, got %v", tr.ExitPrice)
		}
	})

	t.Run("suspended no-trade entry day invalidates trade without fabricating fill", func(t *testing.T) {
		bars := []indicators.Bar{
			{TradingDate: d1, Open: decimal.FromInt(100), High: decimal.FromInt(100), Low: decimal.FromInt(100), Close: decimal.FromInt(100), Volume: 0, IsNoTrade: true},
		}
		tr := SimulateTrade(sig, bars, strat, cost, "sideways")
		if tr.Status != scanner.SignalInvalidated || tr.ExitReason != "invalidated_no_entry" {
			t.Fatalf("expected invalidated_no_entry, got status=%s reason=%s", tr.Status, tr.ExitReason)
		}
	})

	t.Run("TP1 partial then TP2 full exit accounts for fees and slippage", func(t *testing.T) {
		bars := []indicators.Bar{
			{TradingDate: d1, Open: decimal.FromInt(100), High: decimal.FromInt(112), Low: decimal.FromInt(99), Close: decimal.FromInt(111), Volume: 12_000_000},
			{TradingDate: d2, Open: decimal.FromInt(112), High: decimal.FromInt(118), Low: decimal.FromInt(111), Close: decimal.FromInt(117), Volume: 14_000_000},
		}
		tr := SimulateTrade(sig, bars, strat, cost, "bull")
		if tr.Status != scanner.SignalTP2Reached || !tr.TP1Hit || !tr.TP2Hit {
			t.Fatalf("expected TP2 reached with TP1+TP2 hit, got %+v", tr)
		}
		// Average gross target is +12.5% minus ~0.5% exit slippage and 0.4% fees -> ~11.5% net
		if tr.NetReturnPct <= 10.5 || tr.NetReturnPct >= 12.5 {
			t.Fatalf("unexpected net return after costs: %.4f%%", tr.NetReturnPct)
		}
	})
}

func TestRunBacktestWalkForwardAndCSVExport(t *testing.T) {
	jkt, _ := time.LoadLocation("Asia/Jakarta")
	cal := calendar.New(nil, jkt)
	end := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	dates := cal.ExpectedSessionsEndingAt(end, 110)

	// Construct a deterministic ticker that sets up cleanly around bar 60 and then trends up +16%.
	bars := make([]indicators.Bar, len(dates))
	for i, dt := range dates {
		var c int64
		switch {
		case i < 20:
			c = 100 + int64(i/4)
		case i < 40:
			c = 105 + int64((i-20)/5)
		case i < 65:
			offset := int64((i - 40) / 3)
			if i%3 == 1 {
				offset--
			}
			c = 109 + offset
		default:
			c = 117 + int64(i-65)
			if c > 155 {
				c = 155
			}
		}
		rng := int64(5)
		if i >= 52 && i < 66 {
			rng = 2
		}
		vol := uint64(12_000_000)
		if i > 0 && c < bars[i-1].Close.IntPart() {
			vol = 6_000_000
		}
		if i >= 58 && i <= 65 {
			vol = 20_000_000
		}
		val := decimal.FromInt(3_500_000_000)
		bars[i] = indicators.Bar{
			TradingDate: dt,
			Open:        decimal.FromInt(c - 1),
			High:        decimal.FromInt(c + rng),
			Low:         decimal.FromInt(c - rng),
			Close:       decimal.FromInt(c),
			Volume:      vol,
			ValueTraded: &val,
		}
	}

	dataset := []TickerSeries{{
		Instrument: instruments.Record{ID: 1, Symbol: "ACUM", CompanyName: "Accumulation Tbk", AssetClass: "equity", IsActive: true},
		Bars:       bars,
	}}

	res, err := Run(context.Background(), dataset, RunOptions{
		Name:            "unit-test-run",
		StartDate:       dates[55],
		EndDate:         dates[len(dates)-1],
		Provider:        "fixture",
		AdjustmentType:  "raw",
		Strategy:        scanner.DefaultConfig(),
		Costs:           DefaultCostConfig(),
		WalkForwardFold: true,
	}, cal)
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if res.Summary == nil || res.Summary.SignalCount == 0 {
		t.Fatalf("expected at least 1 signal in backtest, got summary=%+v", res.Summary)
	}
	if res.CoverageDisclosure.LimitedHistoryWarning == "" {
		t.Fatal("expected LimitedHistoryWarning for < 2 years dataset")
	}
	if res.WalkForward == nil || len(res.WalkForward.Folds) != 2 {
		t.Fatalf("expected 2 walk-forward folds, got %+v", res.WalkForward)
	}

	var csvBuf bytes.Buffer
	if err := WriteTradesCSV(&csvBuf, res.Trades); err != nil {
		t.Fatalf("WriteTradesCSV failed: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(csvBuf.String()), "\n")
	if len(lines) != len(res.Trades)+1 {
		t.Fatalf("expected %d CSV lines, got %d", len(res.Trades)+1, len(lines))
	}
	if !strings.HasPrefix(lines[0], "symbol,signal_date,entry_date,exit_date") {
		t.Fatalf("unexpected CSV header: %s", lines[0])
	}
}
