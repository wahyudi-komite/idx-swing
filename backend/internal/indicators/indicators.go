// Package indicators computes deterministic, point-in-time technical features
// for IDX daily OHLCV series.
//
// Point-in-time guarantee:
//   - Compute(bars) uses ONLY the slice passed in (bars[0..N-1], sorted ascending).
//   - No bar after T may be included when evaluating session T.
//
// Warm-up & null policy:
//   - MA5 requires >= 5 traded bars; MA20 >= 20; MA50 >= 50.
//   - RSI(14) uses Wilder's smoothing and requires >= 15 traded bars (14 diffs).
//   - RelativeVolume requires >= 21 traded bars (latest volume vs SMA20 of prior 20 bars).
//   - ATR(14) uses Wilder's smoothing and requires >= 15 traded bars; ATR20 >= 21.
//   - MedianValueTraded20 uses ONLY provider-supplied ValueTraded (never close*volume).
//     If fewer than 15 of the latest 20 active bars supply ValueTraded, it returns nil.
//   - Any indicator whose warm-up is not met is returned as nil.
package indicators

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/wahyudi-komite/idx-swing/backend/internal/decimal"
)

// Bar is a minimal point-in-time daily candle used by the indicator engine.
type Bar struct {
	TradingDate time.Time
	Open        decimal.Fixed
	High        decimal.Fixed
	Low         decimal.Fixed
	Close       decimal.Fixed
	Volume      uint64
	ValueTraded *decimal.Fixed
	IsNoTrade   bool
}

// Snapshot holds all technical features computed as of the final bar in a series.
type Snapshot struct {
	AsOfDate              string         `json:"as_of_date"`
	TotalBars             int            `json:"total_bars"`
	TradedBars            int            `json:"traded_bars"`
	Close                 float64        `json:"close"`
	MA5                   *float64       `json:"ma5"`
	MA20                  *float64       `json:"ma20"`
	MA50                  *float64       `json:"ma50"`
	RSI14                 *float64       `json:"rsi14"`
	RSI14Prev3            *float64       `json:"rsi14_prev3"`
	RSISlope3             *float64       `json:"rsi_slope3"`
	VolumeLatest          uint64         `json:"volume_latest"`
	VolumeAvg20           *float64       `json:"volume_avg20"`
	RelativeVolume        *float64       `json:"relative_volume"`
	UpDownVolumeRatio20   *float64       `json:"up_down_volume_ratio20"`
	BullishVolumeShare20  *float64       `json:"bullish_volume_share20"`
	PullbackVolumeRatio10 *float64       `json:"pullback_volume_ratio10"`
	ROC5                  *float64       `json:"roc5"`
	ROC10                 *float64       `json:"roc10"`
	DailyChangePct        *float64       `json:"daily_change_pct"`
	ATR14                 *float64       `json:"atr14"`
	ATR5                  *float64       `json:"atr5"`
	ATR20                 *float64       `json:"atr20"`
	ATRPct                *float64       `json:"atr_pct"`
	CompressionRatio      *float64       `json:"compression_ratio"`
	Resistance20          *float64       `json:"resistance20"`
	Support20             *float64       `json:"support20"`
	ProximityToResistance *float64       `json:"proximity_to_resistance"`
	ClosePositionInRange  *float64       `json:"close_position_in_range"`
	AvgGapPct20           *float64       `json:"avg_gap_pct20"`
	HigherLowDetected     bool           `json:"higher_low_detected"`
	PersistentDowntrend   bool           `json:"persistent_downtrend"`
	MedianValueTraded20   *decimal.Fixed `json:"median_value_traded20"`
	ValueTradedCoverage20 int            `json:"value_traded_coverage20"`
	SuspiciousJumpRatio   float64        `json:"suspicious_jump_ratio"`
}

// SeriesPoint represents per-day overlay values for charting (Lightweight Charts).
type SeriesPoint struct {
	Date   string   `json:"date"`
	Open   float64  `json:"open"`
	High   float64  `json:"high"`
	Low    float64  `json:"low"`
	Close  float64  `json:"close"`
	Volume uint64   `json:"volume"`
	MA5    *float64 `json:"ma5,omitempty"`
	MA20   *float64 `json:"ma20,omitempty"`
	MA50   *float64 `json:"ma50,omitempty"`
	RSI14  *float64 `json:"rsi14,omitempty"`
}

// Compute calculates a Snapshot as of the last bar in bars (must be sorted ascending by TradingDate).
// Explicit no-trade bars (IsNoTrade=true) are excluded from traded-bar technical oscillators
// so zero-volume placeholder sessions do not distort volume or momentum calculations.
func Compute(bars []Bar) (Snapshot, error) {
	if len(bars) == 0 {
		return Snapshot{}, fmt.Errorf("indicators: empty bar series")
	}
	for i := 1; i < len(bars); i++ {
		if !bars[i].TradingDate.After(bars[i-1].TradingDate) {
			return Snapshot{}, fmt.Errorf("indicators: bars must be strictly ascending by trading_date (index %d)", i)
		}
	}

	traded := make([]Bar, 0, len(bars))
	for _, b := range bars {
		if !b.IsNoTrade && b.Volume > 0 {
			traded = append(traded, b)
		}
	}
	if len(traded) == 0 {
		return Snapshot{}, fmt.Errorf("indicators: no active traded bars")
	}

	last := traded[len(traded)-1]
	n := len(traded)
	closes := make([]float64, n)
	highs := make([]float64, n)
	lows := make([]float64, n)
	opens := make([]float64, n)
	vols := make([]float64, n)
	for i, b := range traded {
		opens[i] = b.Open.Float64()
		highs[i] = b.High.Float64()
		lows[i] = b.Low.Float64()
		closes[i] = b.Close.Float64()
		vols[i] = float64(b.Volume)
	}

	snap := Snapshot{
		AsOfDate:     last.TradingDate.Format("2006-01-02"),
		TotalBars:    len(bars),
		TradedBars:   n,
		Close:        closes[n-1],
		VolumeLatest: last.Volume,
	}

	// Moving averages
	snap.MA5 = smaLast(closes, 5)
	snap.MA20 = smaLast(closes, 20)
	snap.MA50 = smaLast(closes, 50)

	// Wilder RSI(14) series
	rsiSeries := wilderRSISeries(closes, 14)
	snap.RSI14 = rsiSeries[n-1]
	if n >= 4 && rsiSeries[n-4] != nil && rsiSeries[n-1] != nil {
		snap.RSI14Prev3 = rsiSeries[n-4]
		slope := round4(*rsiSeries[n-1] - *rsiSeries[n-4])
		snap.RSISlope3 = &slope
	}

	// Relative Volume: Volume[T] / SMA20(Volume[T-20..T-1])
	if n >= 21 {
		avgVol := mean(vols[n-21 : n-1])
		if avgVol > 0 {
			avgR := round4(avgVol)
			rvol := round4(vols[n-1] / avgVol)
			snap.VolumeAvg20 = &avgR
			snap.RelativeVolume = &rvol
		}
	}

	// Daily change, ROC5, ROC10, and suspicious corporate-action jump detection
	if n >= 2 && closes[n-2] > 0 {
		chg := round4((closes[n-1] - closes[n-2]) / closes[n-2] * 100.0)
		snap.DailyChangePct = &chg
	}
	if n >= 6 && closes[n-6] > 0 {
		roc5 := round4((closes[n-1] - closes[n-6]) / closes[n-6] * 100.0)
		snap.ROC5 = &roc5
	}
	if n >= 11 && closes[n-11] > 0 {
		roc10 := round4((closes[n-1] - closes[n-11]) / closes[n-11] * 100.0)
		snap.ROC10 = &roc10
	}

	// Check for extreme single-day overnight ratio inside the last 50 bars (> 2.5x or < 0.40x)
	// which exceeds IDX ARA/ARB daily limits (max ~35% / -15%/-25%) and signals an unadjusted split/reverse split.
	lookbackStart := n - 50
	if lookbackStart < 1 {
		lookbackStart = 1
	}
	maxJumpRatio := 1.0
	for i := lookbackStart; i < n; i++ {
		if closes[i-1] <= 0 || closes[i] <= 0 {
			continue
		}
		ratio := closes[i] / closes[i-1]
		if ratio < 1.0 {
			ratio = 1.0 / ratio
		}
		if ratio > maxJumpRatio {
			maxJumpRatio = ratio
		}
	}
	snap.SuspiciousJumpRatio = round4(maxJumpRatio)

	// True range & ATR metrics
	trs := trueRangeSeries(highs, lows, closes)
	if n >= 15 {
		atr14 := wilderATRLast(trs, 14)
		if atr14 != nil {
			snap.ATR14 = atr14
			if closes[n-1] > 0 {
				pct := round4((*atr14 / closes[n-1]) * 100.0)
				snap.ATRPct = &pct
			}
		}
	}
	if n >= 6 {
		a5 := round4(mean(trs[n-5 : n]))
		snap.ATR5 = &a5
	}
	if n >= 21 {
		a20 := round4(mean(trs[n-20 : n]))
		snap.ATR20 = &a20
		if snap.ATR5 != nil && a20 > 0 {
			cr := round4(*snap.ATR5 / a20)
			snap.CompressionRatio = &cr
		}
	}

	// 20-session Support / Resistance / Proximity / Close position
	if n >= 20 {
		res20 := maxSlice(highs[n-20:])
		sup20 := minSlice(lows[n-20:])
		snap.Resistance20 = ptr(round4(res20))
		snap.Support20 = ptr(round4(sup20))
		if res20 > 0 {
			snap.ProximityToResistance = ptr(round4(closes[n-1] / res20))
		}
	}
	if highs[n-1] > lows[n-1] {
		pos := round4((closes[n-1] - lows[n-1]) / (highs[n-1] - lows[n-1]))
		snap.ClosePositionInRange = &pos
	} else {
		snap.ClosePositionInRange = ptr(0.5)
	}

	// Average overnight gap % over latest 20 sessions
	if n >= 21 {
		var gapSum float64
		for i := n - 20; i < n; i++ {
			if closes[i-1] > 0 {
				gapSum += math.Abs(opens[i]-closes[i-1]) / closes[i-1] * 100.0
			}
		}
		snap.AvgGapPct20 = ptr(round4(gapSum / 20.0))
	}

	// Accumulation: outlier-capped up-day vs down-day volume over latest 20 sessions
	if n >= 21 {
		medVol := medianFloat(vols[n-20:])
		capVol := medVol * 3.0
		if capVol <= 0 {
			capVol = math.MaxFloat64
		}
		var upVol, downVol float64
		for i := n - 20; i < n; i++ {
			v := vols[i]
			if v > capVol {
				v = capVol
			}
			if closes[i] > closes[i-1] {
				upVol += v
			} else if closes[i] < closes[i-1] {
				downVol += v
			}
		}
		if upVol+downVol > 0 {
			share := round4(upVol / (upVol + downVol))
			snap.BullishVolumeShare20 = &share
			if downVol > 0 {
				ratio := round4(upVol / downVol)
				snap.UpDownVolumeRatio20 = &ratio
			} else {
				snap.UpDownVolumeRatio20 = ptr(3.0)
			}
		}
	}

	// Pullback volume contraction over latest 10 sessions: avg(down-day vol) / avg(up-day vol)
	if n >= 11 {
		var upSum, downSum float64
		var upCnt, downCnt int
		for i := n - 10; i < n; i++ {
			if closes[i] > closes[i-1] {
				upSum += vols[i]
				upCnt++
			} else if closes[i] < closes[i-1] {
				downSum += vols[i]
				downCnt++
			}
		}
		if upCnt > 0 && downCnt > 0 {
			avgUp := upSum / float64(upCnt)
			avgDown := downSum / float64(downCnt)
			if avgUp > 0 {
				snap.PullbackVolumeRatio10 = ptr(round4(avgDown / avgUp))
			}
		}
	}

	// Higher-Low structure:
	// Recent 10-bar low > prior 10-bar low, and recent 5-bar low >= recent 10-bar low.
	if n >= 20 {
		priorLow := minSlice(lows[n-20 : n-10])
		recentLow := minSlice(lows[n-10 : n])
		last5Low := minSlice(lows[n-5 : n])
		if recentLow > priorLow && last5Low >= recentLow {
			snap.HigherLowDetected = true
		}
	}

	// Persistent downtrend / repeated lower lows:
	// 3 consecutive declining 10-session swing lows (block1 > block2 > block3)
	// AND price below MA20 AND MA20 below MA50.
	if n >= 50 && snap.MA20 != nil && snap.MA50 != nil {
		lowBlock1 := minSlice(lows[n-30 : n-20])
		lowBlock2 := minSlice(lows[n-20 : n-10])
		lowBlock3 := minSlice(lows[n-10 : n])
		highBlock1 := maxSlice(highs[n-30 : n-20])
		highBlock2 := maxSlice(highs[n-20 : n-10])
		highBlock3 := maxSlice(highs[n-10 : n])

		threeLowerLows := lowBlock1 > lowBlock2 && lowBlock2 > lowBlock3
		threeLowerHighs := highBlock1 > highBlock2 && highBlock2 > highBlock3
		if threeLowerLows && closes[n-1] < *snap.MA20 && *snap.MA20 < *snap.MA50 {
			snap.PersistentDowntrend = true
		} else if threeLowerLows && threeLowerHighs && closes[n-1] < *snap.MA20 {
			snap.PersistentDowntrend = true
		}
	}

	// Median daily traded value over latest 20 traded sessions using provider-supplied ValueTraded ONLY.
	windowStart := n - 20
	if windowStart < 0 {
		windowStart = 0
	}
	var values []decimal.Fixed
	for i := windowStart; i < n; i++ {
		if traded[i].ValueTraded != nil && *traded[i].ValueTraded > 0 {
			values = append(values, *traded[i].ValueTraded)
		}
	}
	snap.ValueTradedCoverage20 = len(values)
	// Require at least 15 reliable traded-value observations in the 20-bar window.
	if len(values) >= 15 {
		med := medianFixed(values)
		snap.MedianValueTraded20 = &med
	}

	return snap, nil
}

// ComputeSeries produces per-day OHLCV + MA5/MA20/MA50 + RSI14 points for charting.
func ComputeSeries(bars []Bar) ([]SeriesPoint, error) {
	if len(bars) == 0 {
		return nil, nil
	}
	n := len(bars)
	closes := make([]float64, n)
	for i, b := range bars {
		closes[i] = b.Close.Float64()
	}
	rsi := wilderRSISeries(closes, 14)

	out := make([]SeriesPoint, n)
	for i, b := range bars {
		pt := SeriesPoint{
			Date:   b.TradingDate.Format("2006-01-02"),
			Open:   b.Open.Float64(),
			High:   b.High.Float64(),
			Low:    b.Low.Float64(),
			Close:  closes[i],
			Volume: b.Volume,
			RSI14:  rsi[i],
		}
		if i >= 4 {
			pt.MA5 = ptr(round4(mean(closes[i-4 : i+1])))
		}
		if i >= 19 {
			pt.MA20 = ptr(round4(mean(closes[i-19 : i+1])))
		}
		if i >= 49 {
			pt.MA50 = ptr(round4(mean(closes[i-49 : i+1])))
		}
		out[i] = pt
	}
	return out, nil
}

func smaLast(vals []float64, period int) *float64 {
	if len(vals) < period || period <= 0 {
		return nil
	}
	v := round4(mean(vals[len(vals)-period:]))
	return &v
}

// wilderRSISeries computes Wilder's smoothed RSI for every index (nil during warm-up).
func wilderRSISeries(closes []float64, period int) []*float64 {
	n := len(closes)
	out := make([]*float64, n)
	if n <= period || period <= 0 {
		return out
	}

	var gainSum, lossSum float64
	for i := 1; i <= period; i++ {
		diff := closes[i] - closes[i-1]
		if diff > 0 {
			gainSum += diff
		} else {
			lossSum -= diff
		}
	}
	avgGain := gainSum / float64(period)
	avgLoss := lossSum / float64(period)
	out[period] = ptr(round4(rsiFromAvg(avgGain, avgLoss)))

	for i := period + 1; i < n; i++ {
		diff := closes[i] - closes[i-1]
		var gain, loss float64
		if diff > 0 {
			gain = diff
		} else {
			loss = -diff
		}
		avgGain = (avgGain*float64(period-1) + gain) / float64(period)
		avgLoss = (avgLoss*float64(period-1) + loss) / float64(period)
		out[i] = ptr(round4(rsiFromAvg(avgGain, avgLoss)))
	}
	return out
}

func rsiFromAvg(avgGain, avgLoss float64) float64 {
	if avgLoss == 0 {
		if avgGain == 0 {
			return 50.0
		}
		return 100.0
	}
	rs := avgGain / avgLoss
	return 100.0 - (100.0 / (1.0 + rs))
}

func trueRangeSeries(highs, lows, closes []float64) []float64 {
	n := len(closes)
	trs := make([]float64, n)
	for i := 0; i < n; i++ {
		hl := highs[i] - lows[i]
		if i == 0 {
			trs[i] = hl
			continue
		}
		hc := math.Abs(highs[i] - closes[i-1])
		lc := math.Abs(lows[i] - closes[i-1])
		trs[i] = math.Max(hl, math.Max(hc, lc))
	}
	return trs
}

func wilderATRLast(trs []float64, period int) *float64 {
	if len(trs) <= period || period <= 0 {
		return nil
	}
	// Seed ATR with simple average of trs[1..period]
	atr := mean(trs[1 : period+1])
	for i := period + 1; i < len(trs); i++ {
		atr = (atr*float64(period-1) + trs[i]) / float64(period)
	}
	return ptr(round4(atr))
}

func mean(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	var sum float64
	for _, v := range vals {
		sum += v
	}
	return sum / float64(len(vals))
}

func minSlice(vals []float64) float64 {
	m := vals[0]
	for _, v := range vals[1:] {
		if v < m {
			m = v
		}
	}
	return m
}

func maxSlice(vals []float64) float64 {
	m := vals[0]
	for _, v := range vals[1:] {
		if v > m {
			m = v
		}
	}
	return m
}

func medianFloat(vals []float64) float64 {
	cp := append([]float64(nil), vals...)
	sort.Float64s(cp)
	m := len(cp) / 2
	if len(cp)%2 == 1 {
		return cp[m]
	}
	return (cp[m-1] + cp[m]) / 2.0
}

func medianFixed(vals []decimal.Fixed) decimal.Fixed {
	cp := append([]decimal.Fixed(nil), vals...)
	sort.Slice(cp, func(i, j int) bool { return cp[i] < cp[j] })
	m := len(cp) / 2
	if len(cp)%2 == 1 {
		return cp[m]
	}
	return (cp[m-1] + cp[m]) / 2
}

func round4(v float64) float64 {
	return math.Round(v*10000) / 10000
}

func ptr(v float64) *float64 {
	return &v
}
