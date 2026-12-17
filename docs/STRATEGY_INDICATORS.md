# Strategy Indicators, Scoring & Backtest Specification

This document specifies every mathematical formula, warm-up period, null policy, hard filter, weighted scoring rule, IDX tick-size rule, and backtest execution convention implemented in `backend/internal/{decimal,calendar,indicators,scanner,backtest}`.

All outputs are **research and screening tools** — never automated trading signals or guarantees of return.

## 1. Decimal Precision & IDX Tick-Size Schedule (`internal/decimal`)
- Prices are stored as 4-decimal fixed-point integers (`Fixed = value * 10,000`), matching MySQL `DECIMAL(18,4)`.
- Traded values format to 2 decimal places (`DECIMAL(22,2)`).
- Multiplication, division, and parsing beyond 4 decimal places round **half-away-from-zero**.
- Official BEI/IDX equity tick sizes (`IDXTickSize`):
  - Price `< Rp200`: `Rp1`
  - `Rp200 <= Price < Rp500`: `Rp2`
  - `Rp500 <= Price < Rp2,000`: `Rp5`
  - `Rp2,000 <= Price < Rp5,000`: `Rp10`
  - `Price >= Rp5,000`: `Rp25`

## 2. Point-in-Time Guarantee & No-Trade Handling
- Evaluating session `T` uses **only** bars with `trading_date <= T`, verified strictly ascending.
- Legitimate zero-volume sessions (`is_no_trade = true`, flat OHLC) are excluded from traded-bar oscillator calculations so placeholder bars do not distort volume averages or RSI.
- Active session counts compare traded bars against `Calendar.ExpectedSessionsEndingAt(T, 20)` which excludes weekends and `idx_trading_calendar` holidays.

## 3. Technical Indicators (`internal/indicators`)

| Indicator | Formula | Warm-Up (Traded Bars) | Null Policy |
|---|---|---:|---|
| `MA5`, `MA20`, `MA50` | Simple Moving Average of last `N` closes | `5`, `20`, `50` | `nil` if traded bars `< N` |
| `RSI14` | Wilder's smoothed RSI (seed = simple avg of first 14 diffs, then `(prev*13 + curr)/14`) | `15` | `nil` if `< 15` |
| `RSISlope3` | `RSI14[T] - RSI14[T-3]` | `18` | `nil` if either end `nil` |
| `RelativeVolume` | `Volume[T] / SMA20(Volume[T-20 .. T-1])` (excludes `T`) | `21` | `nil` if `< 21` or baseline `<= 0` |
| `BullishVolumeShare20` | `cappedUpVol / (cappedUpVol + cappedDownVol)` over 20 sessions; each bar's volume capped at `3 * median(Volume20)` to prevent one-off abnormal spikes from distorting accumulation | `21` | `nil` if `< 21` |
| `PullbackVolumeRatio10` | `avg(down-day volume, 10d) / avg(up-day volume, 10d)` | `11` | `nil` if no up or down days |
| `ROC5`, `ROC10` | `(Close[T] - Close[T-k]) / Close[T-k] * 100` | `6`, `11` | `nil` if `< k+1` |
| `ATR14`, `ATRPct` | Wilder's ATR(14); `ATRPct = ATR14 / Close * 100` | `15` | `nil` if `< 15` |
| `CompressionRatio` | `SMA5(TR) / SMA20(TR)` (`<= 0.80` indicates tightening volatility) | `21` | `nil` if `< 21` |
| `Resistance20`, `Support20` | `max(High)` and `min(Low)` over latest 20 traded bars | `20` | `nil` if `< 20` |
| `ProximityToResistance` | `Close[T] / Resistance20` | `20` | `nil` if `< 20` |
| `HigherLowDetected` | `min(Low[T-9..T]) > min(Low[T-19..T-10])` AND `min(Low[T-4..T]) >= min(Low[T-9..T])` | `20` | `false` |
| `PersistentDowntrend` | Three declining 10-bar swing lows (`block1 > block2 > block3`) AND `Close < MA20 < MA50` (or three lower lows + three lower highs with `Close < MA20`) | `50` | `false` |
| `MedianValueTraded20` | Median of **provider-supplied** `value_traded` over latest 20 traded sessions (never synthesized from `close * volume`) | `>= 15` non-null values in last 20 bars | `nil` (conservative reject) |

## 4. Hard Eligibility & Risk Filters (`internal/scanner/filters.go`)
A ticker is rejected (score = `0`, `qualified = false`) if any of the following fail:
1. `NON_EQUITY_ASSET_CLASS`: instrument is not ordinary equity.
2. `STATUS_EXCLUDED`: inactive, suspended, delisted, `special_monitoring`/`fca`, or has a special notation when excluded by policy.
3. `DATA_QUALITY_FAILED`: missing bars, future bars, or latest bar older than the expected session `T`.
4. `PRICE_OUT_OF_UNIVERSE`: latest valid close outside `Rp50–Rp250` inclusive.
5. `INSUFFICIENT_ACTIVE_SESSIONS`: fewer than `15` active traded sessions in latest `20` expected IDX sessions.
6. `INDICATORS_UNAVAILABLE`: fewer than `50` traded warm-up bars or required indicators missing.
7. `LIQUIDITY_UNKNOWN` / `LIQUIDITY_BELOW_MIN`: missing provider-supplied traded value (`< 15/20` bars) OR median 20d traded value `< Rp1,000,000,000`.
8. `PERSISTENT_DOWNTREND`: persistent downtrend / repeated lower lows detected.
9. `ADJUSTMENT_INCONSISTENT`: single-day price ratio `> 2.5x` within latest 50 sessions indicating an unadjusted corporate action.

## 5. Deterministic Weighted Scoring (`internal/scanner/score.go`)
Weights sum to **100**:
- **Trend / Higher Low (25)**: higher-low structure (`36%`), `Close >= MA20` (`24%`), `Close >= MA50` (`20%`), bullish MA alignment (`20%`).
- **Accumulation / Volume (25)**: relative volume `1.5x–4.0x` (`36%`), outlier-capped bullish volume share `>= 58%` (`36%`), pullback volume contraction `<= 0.80x` (`28%`).
- **Momentum (15)**: RSI(14) inside `45–60` (`48%`), positive 3-day RSI slope (`26%`), controlled `ROC5` `+1%..+12%` (`26%`); chasing penalties applied when `ROC5 > +18%` or single-day gain `> +12%` or `RSI > 70`.
- **Early Breakout Potential (20)**: volatility compression `ATR5/ATR20 <= 0.80` (`40%`), proximity to 20d resistance `0.92–1.00` (`35%`), close in top 35% of daily range (`25%`).
- **Liquidity / Risk (15)**: high median traded value (`>= Rp5B` = `40%`, `>= Rp2B` = `30%`, `>= Rp1B` = `20%`), active consistency `>= 19/20` (`30%`), controlled overnight gap `<= 1.5%` (`30%`).

Thresholds:
- Qualifying minimum: `75.0`
- Strong candidate cutoff: `85.0`
- Maximum daily candidates: `4` (ranked deterministically by `TotalScore DESC`, `MedianValueTraded DESC`, `Symbol ASC`). Never pads below 4 by relaxing filters.

## 6. Conservative Backtest Conventions (`internal/backtest`)
- **Entry**: next session `T+1` open + entry slippage (default `0.50%`), NEVER session `T` close.
- **Costs**: buy fee `0.15%`, sell fee + tax `0.25%`, entry/exit slippage `0.50% / 0.50%` (all configurable).
- **Same-candle conflict**: if a bar touches both SL and TP1/TP2, **stop-loss executes first**.
- **Opening gap-down below SL**: fills at `open * (1 - exit_slippage)`, never at SL.
- **Partial TP1 baseline**: takes `50%` at TP1 (`+10%`), holds remaining `50%` for TP2 (`+15%`), SL (`-5%`), or time exit (`15` trading sessions).
- **Suspensions / no-trade sessions**: never fabricates fills; marks `invalidated_no_entry` or `invalidated_suspended_or_incomplete`.
- **Walk-forward**: chronological `60% train / 20% validation / 20% final holdout test` split with mandatory history & survivorship disclosures.
