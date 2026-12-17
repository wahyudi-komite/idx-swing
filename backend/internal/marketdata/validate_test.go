package marketdata

import (
	"testing"
	"time"

	"github.com/wahyudi-komite/idx-swing/backend/internal/decimal"
)

func TestNormalizeSymbol(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"bbri", "BBRI", false},
		{"  goto.jk ", "GOTO", false},
		{"BUMI.JK", "BUMI", false},
		{"", "", true},
		{"A", "", true},
		{"BAD SYMBOL!", "", true},
	}

	for _, tc := range cases {
		got, err := NormalizeSymbol(tc.in)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("NormalizeSymbol(%q) expected error, got %q", tc.in, got)
			}
			continue
		}
		if err != nil {
			t.Fatalf("NormalizeSymbol(%q) unexpected error: %v", tc.in, err)
		}
		if got != tc.want {
			t.Fatalf("NormalizeSymbol(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestValidateBar(t *testing.T) {
	day := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	val := decimal.FromInt(1_500_000_000)
	zeroVal := decimal.Zero

	valid := DailyBar{
		Symbol:         "BUMI",
		TradingDate:    day,
		Open:           decimal.FromInt(120),
		High:           decimal.FromInt(128),
		Low:            decimal.FromInt(118),
		Close:          decimal.FromInt(125),
		Volume:         12_000_000,
		ValueTraded:    &val,
		AdjustmentType: AdjustmentRaw,
		Provider:       "datacedar",
	}
	if err := ValidateBar(valid); err != nil {
		t.Fatalf("expected valid bar to pass, got %v", err)
	}

	noTradeValid := DailyBar{
		Symbol:         "BUMI",
		TradingDate:    day,
		Open:           decimal.FromInt(125),
		High:           decimal.FromInt(125),
		Low:            decimal.FromInt(125),
		Close:          decimal.FromInt(125),
		Volume:         0,
		ValueTraded:    &zeroVal,
		IsNoTrade:      true,
		AdjustmentType: AdjustmentRaw,
		Provider:       "datacedar",
	}
	if err := ValidateBar(noTradeValid); err != nil {
		t.Fatalf("expected explicit no-trade bar to pass, got %v", err)
	}

	badCases := []struct {
		name string
		mod  func(DailyBar) DailyBar
	}{
		{"empty symbol", func(b DailyBar) DailyBar { b.Symbol = ""; return b }},
		{"missing date", func(b DailyBar) DailyBar { b.TradingDate = time.Time{}; return b }},
		{"future date", func(b DailyBar) DailyBar { b.TradingDate = time.Now().UTC().Add(10 * 24 * time.Hour); return b }},
		{"zero price", func(b DailyBar) DailyBar { b.Open = 0; return b }},
		{"high below close", func(b DailyBar) DailyBar { b.High = decimal.FromInt(124); return b }},
		{"low above open", func(b DailyBar) DailyBar { b.Low = decimal.FromInt(121); return b }},
		{"zero volume traded bar", func(b DailyBar) DailyBar { b.Volume = 0; b.IsNoTrade = false; return b }},
		{"no-trade bar with nonzero volume", func(b DailyBar) DailyBar { b.IsNoTrade = true; b.Volume = 100; return b }},
		{"no-trade bar with non-flat OHLC", func(b DailyBar) DailyBar { b.IsNoTrade = true; b.Volume = 0; b.ValueTraded = nil; return b }},
		{"invalid adjustment", func(b DailyBar) DailyBar { b.AdjustmentType = "adjusted_magic"; return b }},
		{"missing provider", func(b DailyBar) DailyBar { b.Provider = ""; return b }},
	}

	for _, tc := range badCases {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateBar(tc.mod(valid)); err == nil {
				t.Fatalf("expected error for case %q, got nil", tc.name)
			}
		})
	}
}
