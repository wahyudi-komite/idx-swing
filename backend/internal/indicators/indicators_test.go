package indicators

import (
	"math"
	"testing"
	"time"

	"github.com/wahyudi-komite/idx-swing/backend/internal/decimal"
)

func almostEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestHandCalculatedSMAAndWilderRSI(t *testing.T) {
	// Classic 15-bar monotonic + mixed fixture for hand-verified SMA5 and Wilder RSI(14):
	// Closes: 100, 102, 101, 103, 105, 104, 106, 108, 107, 109, 110, 109, 111, 112, 114
	// Diffs (14): +2, -1, +2, +2, -1, +2, +2, -1, +2, +1, -1, +2, +1, +2
	// Gains sum = 2+2+2+2+2+2+1+2+1+2 = 18 -> avgGain = 18/14
	// Loss sum  = 1+1+1+1 = 4             -> avgLoss = 4/14
	// RS = 18 / 4 = 4.5 -> RSI14 = 100 - 100/(1+4.5) = 81.8182
	// Last 5 closes: 110, 109, 111, 112, 114 -> MA5 = 556 / 5 = 111.2
	closes := []int64{100, 102, 101, 103, 105, 104, 106, 108, 107, 109, 110, 109, 111, 112, 114}
	start := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	bars := make([]Bar, len(closes))
	for i, c := range closes {
		val := decimal.FromInt(2_000_000_000)
		bars[i] = Bar{
			TradingDate: start.AddDate(0, 0, i),
			Open:        decimal.FromInt(c - 1),
			High:        decimal.FromInt(c + 2),
			Low:         decimal.FromInt(c - 2),
			Close:       decimal.FromInt(c),
			Volume:      10_000_000,
			ValueTraded: &val,
		}
	}

	snap, err := Compute(bars)
	if err != nil {
		t.Fatalf("Compute failed: %v", err)
	}
	if snap.MA5 == nil || !almostEqual(*snap.MA5, 111.2, 0.0001) {
		t.Fatalf("MA5 mismatch: got %v, want 111.2", snap.MA5)
	}
	if snap.MA20 != nil || snap.MA50 != nil {
		t.Fatalf("expected nil MA20/MA50 with only 15 bars, got MA20=%v MA50=%v", snap.MA20, snap.MA50)
	}
	if snap.RSI14 == nil || !almostEqual(*snap.RSI14, 81.8182, 0.001) {
		t.Fatalf("RSI14 mismatch: got %v, want 81.8182", snap.RSI14)
	}
	// Only 15 traded bars all with value_traded=2B -> MedianValueTraded20 should be 2B.
	if snap.MedianValueTraded20 == nil || *snap.MedianValueTraded20 != decimal.FromInt(2_000_000_000) {
		t.Fatalf("expected MedianValueTraded20=2B, got %v", snap.MedianValueTraded20)
	}
}

func TestRelativeVolumeCompressionAndHigherLow(t *testing.T) {
	// Build 55 bars: gentle higher-low accumulation followed by compression & 2.0x volume expansion on final day.
	start := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	bars := make([]Bar, 55)
	for i := 0; i < 55; i++ {
		base := int64(100 + i/2) // steadily rising from 100 to 127
		rng := int64(6)
		if i >= 45 {
			rng = 2 // volatility compression in final 10 bars
		}
		vol := uint64(10_000_000)
		if i == 54 {
			vol = 20_000_000 // exact 2.0x relative volume
		}
		val := decimal.FromInt(1_500_000_000)
		bars[i] = Bar{
			TradingDate: start.AddDate(0, 0, i),
			Open:        decimal.FromInt(base),
			High:        decimal.FromInt(base + rng),
			Low:         decimal.FromInt(base - rng),
			Close:       decimal.FromInt(base + 1),
			Volume:      vol,
			ValueTraded: &val,
		}
	}

	snap, err := Compute(bars)
	if err != nil {
		t.Fatalf("Compute failed: %v", err)
	}
	if snap.MA50 == nil || snap.MA20 == nil || snap.MA5 == nil {
		t.Fatal("expected all MAs populated with 55 bars")
	}
	if snap.RelativeVolume == nil || !almostEqual(*snap.RelativeVolume, 2.0, 0.001) {
		t.Fatalf("expected RelativeVolume=2.0, got %v", snap.RelativeVolume)
	}
	if snap.CompressionRatio == nil || *snap.CompressionRatio >= 0.85 {
		t.Fatalf("expected CompressionRatio < 0.85 during tight range, got %v", snap.CompressionRatio)
	}
	if !snap.HigherLowDetected {
		t.Fatal("expected HigherLowDetected=true")
	}
	if snap.PersistentDowntrend {
		t.Fatal("expected PersistentDowntrend=false on uptrend")
	}
}

func TestPersistentDowntrendAndMissingLiquidity(t *testing.T) {
	start := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	bars := make([]Bar, 55)
	for i := 0; i < 55; i++ {
		price := int64(220 - i*2) // declining from 220 down to 112
		bars[i] = Bar{
			TradingDate: start.AddDate(0, 0, i),
			Open:        decimal.FromInt(price + 1),
			High:        decimal.FromInt(price + 3),
			Low:         decimal.FromInt(price - 3),
			Close:       decimal.FromInt(price),
			Volume:      8_000_000,
			ValueTraded: nil, // provider did not supply traded value -> must stay nil!
		}
	}

	snap, err := Compute(bars)
	if err != nil {
		t.Fatalf("Compute failed: %v", err)
	}
	if !snap.PersistentDowntrend {
		t.Fatal("expected PersistentDowntrend=true")
	}
	if snap.MedianValueTraded20 != nil {
		t.Fatalf("expected nil MedianValueTraded20 when ValueTraded is missing, got %v", snap.MedianValueTraded20)
	}
}

func TestRejectsUnsortedBars(t *testing.T) {
	d1 := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	d2 := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	_, err := Compute([]Bar{
		{TradingDate: d1, Open: decimal.FromInt(100), High: decimal.FromInt(105), Low: decimal.FromInt(99), Close: decimal.FromInt(102), Volume: 1000},
		{TradingDate: d2, Open: decimal.FromInt(100), High: decimal.FromInt(105), Low: decimal.FromInt(99), Close: decimal.FromInt(102), Volume: 1000},
	})
	if err == nil {
		t.Fatal("expected error for unsorted bars")
	}
}
