package backtest

import (
	"context"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/wahyudi-komite/idx-swing/backend/internal/calendar"
	"github.com/wahyudi-komite/idx-swing/backend/internal/decimal"
	"github.com/wahyudi-komite/idx-swing/backend/internal/indicators"
	"github.com/wahyudi-komite/idx-swing/backend/internal/scanner"
)

// SimulateTrade executes a conservative next-session trade simulation for a single signal.
//
// Rules enforced (PRD Section 5.1):
//  1. Entry is strictly on futureBars[0] (session T+1 open + entry slippage), NEVER session T close.
//  2. If futureBars is empty or futureBars[0] is suspended/no-trade, trade is marked invalidated.
//  3. Same-candle ambiguity: if a bar touches BOTH stop-loss and target, stop-loss occurs FIRST.
//  4. Opening gaps below stop-loss fill at the worse opening price (minus exit slippage), never at SL.
//  5. Targets cap fills at target level minus exit slippage (never assuming windfall fills beyond target).
//  6. Suspended/no-trade bars during hold never fabricate fills.
func SimulateTrade(sig scanner.ScanResult, futureBars []indicators.Bar, strat scanner.StrategyConfig, cost CostConfig, regime string) SimulatedTrade {
	tr := SimulatedTrade{
		Symbol:       sig.Symbol,
		SignalDate:   sig.TradingDate,
		Score:        sig.TotalScore,
		ScoreBand:    sig.ScoreBand,
		MarketRegime: regime,
		Status:       scanner.SignalInvalidated,
		ExitReason:   "invalidated_no_entry",
	}

	if len(futureBars) == 0 {
		return tr
	}

	entryBar := futureBars[0]
	if entryBar.IsNoTrade || entryBar.Volume == 0 || entryBar.Open <= 0 {
		return tr
	}

	entryOpen := entryBar.Open.Float64()
	entryFill := entryOpen * (1.0 + cost.EntrySlippagePct/100.0)
	slPrice := entryFill * (1.0 - strat.StopLossPct/100.0)
	tp1Price := entryFill * (1.0 + strat.TP1Pct/100.0)
	tp2Price := entryFill * (1.0 + strat.TP2Pct/100.0)

	entryDtStr := entryBar.TradingDate.Format("2006-01-02")
	entryDec, _ := decimal.FromFloat(entryFill)
	slDec, _ := decimal.FromFloat(slPrice)
	tp1Dec, _ := decimal.FromFloat(tp1Price)
	tp2Dec, _ := decimal.FromFloat(tp2Price)

	tr.EntryDate = &entryDtStr
	tr.EntryPrice = &entryDec
	tr.StopLossPrice = &slDec
	tr.TP1Price = &tp1Dec
	tr.TP2Price = &tp2Dec

	partialFrac := cost.PartialTP1Fraction
	if partialFrac < 0 {
		partialFrac = 0
	}
	if partialFrac > 1 {
		partialFrac = 1
	}

	remainingFrac := 1.0
	weightedExitPrice := 0.0
	tp1Hit := false
	tp2Hit := false
	mae := 0.0
	mfe := 0.0
	holding := 0
	exited := false
	exitDateStr := ""
	exitReason := ""
	status := scanner.SignalActiveEvaluation

	maxSessions := strat.MaxHoldSessions
	if maxSessions <= 0 {
		maxSessions = 15
	}

	for i := 0; i < len(futureBars) && holding < maxSessions; i++ {
		bar := futureBars[i]
		holding++

		// Never fabricate fills on suspended / no-trade sessions
		if bar.IsNoTrade || bar.Volume == 0 {
			continue
		}

		openF := bar.Open.Float64()
		highF := bar.High.Float64()
		lowF := bar.Low.Float64()
		closeF := bar.Close.Float64()

		// Update MAE/MFE relative to entry fill
		adv := (lowF - entryFill) / entryFill * 100.0
		fav := (highF - entryFill) / entryFill * 100.0
		if adv < mae {
			mae = adv
		}
		if fav > mfe {
			mfe = fav
		}

		// 1. Opening gap below stop-loss (bars after entry open) -> conservative gap fill
		if i > 0 && openF <= slPrice {
			fill := openF * (1.0 - cost.ExitSlippagePct/100.0)
			weightedExitPrice += remainingFrac * fill
			remainingFrac = 0
			exitDateStr = bar.TradingDate.Format("2006-01-02")
			if tp1Hit {
				exitReason = "tp1_then_gap_sl"
			} else {
				exitReason = "gap_stop_loss"
			}
			status = scanner.SignalStopLossReached
			exited = true
			break
		}

		// 2. Conservative same-candle rule: if bar touches SL (even if it also touches TP1/TP2), SL triggers FIRST.
		if lowF <= slPrice {
			fill := slPrice * (1.0 - cost.ExitSlippagePct/100.0)
			weightedExitPrice += remainingFrac * fill
			remainingFrac = 0
			exitDateStr = bar.TradingDate.Format("2006-01-02")
			if tp1Hit {
				exitReason = "tp1_then_sl"
			} else {
				exitReason = "stop_loss"
			}
			status = scanner.SignalStopLossReached
			exited = true
			break
		}

		// 3. Check TP1 hit (if not yet taken)
		if !tp1Hit && highF >= tp1Price {
			tp1Hit = true
			if partialFrac > 0 {
				take := partialFrac
				if take > remainingFrac {
					take = remainingFrac
				}
				fill := tp1Price * (1.0 - cost.ExitSlippagePct/100.0)
				weightedExitPrice += take * fill
				remainingFrac -= take
				if remainingFrac <= 1e-9 {
					exitDateStr = bar.TradingDate.Format("2006-01-02")
					exitReason = "tp1_reached"
					status = scanner.SignalTP1Reached
					exited = true
					break
				}
			}
		}

		// 4. Check TP2 hit for remaining position
		if remainingFrac > 1e-9 && highF >= tp2Price {
			tp2Hit = true
			fill := tp2Price * (1.0 - cost.ExitSlippagePct/100.0)
			weightedExitPrice += remainingFrac * fill
			remainingFrac = 0
			exitDateStr = bar.TradingDate.Format("2006-01-02")
			exitReason = "tp2_reached"
			status = scanner.SignalTP2Reached
			exited = true
			break
		}

		// 5. Final holding session -> time exit at close minus exit slippage
		if holding == maxSessions {
			fill := closeF * (1.0 - cost.ExitSlippagePct/100.0)
			weightedExitPrice += remainingFrac * fill
			remainingFrac = 0
			exitDateStr = bar.TradingDate.Format("2006-01-02")
			if tp1Hit {
				exitReason = "tp1_then_expired"
				status = scanner.SignalTP1Reached
			} else {
				exitReason = "expired"
				status = scanner.SignalExpired
			}
			exited = true
			break
		}
	}

	if !exited {
		// Horizon ran out of tradable bars (e.g. end of dataset or prolonged suspension)
		tr.Status = scanner.SignalInvalidated
		tr.ExitReason = "invalidated_suspended_or_incomplete"
		tr.HoldingSessions = holding
		tr.TP1Hit = tp1Hit
		tr.TP2Hit = tp2Hit
		tr.MAEPct = round4(mae)
		tr.MFEPct = round4(mfe)
		return tr
	}

	exitDec, _ := decimal.FromFloat(weightedExitPrice)
	grossRetPct := (weightedExitPrice - entryFill) / entryFill * 100.0
	// Also capture explicit round-trip fee + slippage transparency
	feesPct := cost.BuyFeePct + cost.SellFeePct
	netRetPct := grossRetPct - feesPct
	rawUnadjustedRet := (weightedExitPrice/(1.0-cost.ExitSlippagePct/100.0) - entryOpen) / entryOpen * 100.0
	totalCostsPct := rawUnadjustedRet - netRetPct

	tr.ExitDate = &exitDateStr
	tr.ExitPrice = &exitDec
	tr.Status = status
	tr.ExitReason = exitReason
	tr.TP1Hit = tp1Hit
	tr.TP2Hit = tp2Hit
	tr.HoldingSessions = holding
	tr.GrossReturnPct = round4(grossRetPct)
	tr.NetReturnPct = round4(netRetPct)
	tr.CostsPct = round4(math.Max(feesPct, totalCostsPct))
	tr.MAEPct = round4(mae)
	tr.MFEPct = round4(mfe)
	return tr
}

// Run executes a full chronological backtest over dataset using the exact live scanner rules.
func Run(ctx context.Context, dataset []TickerSeries, opts RunOptions, cal *calendar.Calendar) (RunRecord, error) {
	if err := opts.Strategy.Validate(); err != nil {
		return RunRecord{}, err
	}
	if opts.StartDate.IsZero() || opts.EndDate.IsZero() || opts.StartDate.After(opts.EndDate) {
		return RunRecord{}, fmt.Errorf("invalid backtest date range")
	}

	costs := opts.Costs
	if costs.InitialCapital <= 0 {
		costs = DefaultCostConfig()
	}
	if costs.MaxConcurrentPositions <= 0 {
		costs.MaxConcurrentPositions = 4
	}

	started := time.Now().UTC()
	startNorm := calendar.NormalizeDate(opts.StartDate)
	endNorm := calendar.NormalizeDate(opts.EndDate)

	// Index trading dates present in [startNorm, endNorm]
	dateSet := make(map[string]time.Time)
	inactiveCount := 0
	for _, ts := range dataset {
		if !ts.Instrument.IsActive {
			inactiveCount++
		}
		for _, b := range ts.Bars {
			d := calendar.NormalizeDate(b.TradingDate)
			if !d.Before(startNorm) && !d.After(endNorm) && cal.IsTradingDay(d) {
				dateSet[d.Format("2006-01-02")] = d
			}
		}
	}
	tradingDates := make([]time.Time, 0, len(dateSet))
	for _, d := range dateSet {
		tradingDates = append(tradingDates, d)
	}
	sort.Slice(tradingDates, func(i, j int) bool { return tradingDates[i].Before(tradingDates[j]) })

	// Precompute date -> index per ticker for fast strictly point-in-time slicing
	type indexedSeries struct {
		series TickerSeries
		dates  []time.Time
	}
	indexed := make([]indexedSeries, len(dataset))
	for i, ts := range dataset {
		dts := make([]time.Time, len(ts.Bars))
		for j, b := range ts.Bars {
			dts[j] = calendar.NormalizeDate(b.TradingDate)
		}
		indexed[i] = indexedSeries{series: ts, dates: dts}
	}

	var allTrades []SimulatedTrade
	// Track active open positions by exitDate so we never exceed MaxConcurrentPositions
	type activePos struct {
		symbol   string
		exitDate string
	}
	var openPositions []activePos

	for _, scanDate := range tradingDates {
		if err := ctx.Err(); err != nil {
			return RunRecord{}, err
		}
		scanStr := scanDate.Format("2006-01-02")

		// Prune positions that closed on or before scanDate
		kept := openPositions[:0]
		openSyms := make(map[string]bool)
		for _, p := range openPositions {
			if p.exitDate > scanStr {
				kept = append(kept, p)
				openSyms[p.symbol] = true
			}
		}
		openPositions = kept

		// Build strictly point-in-time inputs (bars <= scanDate) + compute breadth regime
		inputs := make([]scanner.TickerInput, 0, len(indexed))
		futureBySymbol := make(map[string][]indicators.Bar)
		aboveMA20 := 0
		breadthDenom := 0

		for _, idxS := range indexed {
			// Binary search first bar strictly after scanDate
			cut := sort.Search(len(idxS.dates), func(k int) bool {
				return idxS.dates[k].After(scanDate)
			})
			if cut == 0 {
				continue
			}
			hist := idxS.series.Bars[:cut]
			// Market regime breadth check (active tickers with >= 20 bars)
			if len(hist) >= 20 {
				var sum20 float64
				for k := len(hist) - 20; k < len(hist); k++ {
					sum20 += hist[k].Close.Float64()
				}
				if hist[len(hist)-1].Close.Float64() >= sum20/20.0 {
					aboveMA20++
				}
				breadthDenom++
			}
			inputs = append(inputs, scanner.TickerInput{
				Instrument: idxS.series.Instrument,
				Bars:       hist,
				ScanDate:   scanDate,
			})
			if cut < len(idxS.series.Bars) {
				futureBySymbol[idxS.series.Instrument.Symbol] = idxS.series.Bars[cut:]
			}
		}

		regime := "sideways"
		if breadthDenom > 0 {
			breadth := float64(aboveMA20) / float64(breadthDenom)
			if breadth >= 0.60 {
				regime = "bull"
			} else if breadth <= 0.40 {
				regime = "bear"
			}
		}

		batch, err := scanner.EvaluateUniverse(inputs, opts.Strategy, cal)
		if err != nil {
			return RunRecord{}, err
		}

		for _, cand := range batch.Qualified {
			if openSyms[cand.Symbol] {
				continue
			}
			if len(openPositions) >= costs.MaxConcurrentPositions {
				break
			}
			tr := SimulateTrade(cand, futureBySymbol[cand.Symbol], opts.Strategy, costs, regime)
			allTrades = append(allTrades, tr)
			if tr.Status != scanner.SignalInvalidated && tr.ExitDate != nil {
				openPositions = append(openPositions, activePos{symbol: cand.Symbol, exitDate: *tr.ExitDate})
				openSyms[cand.Symbol] = true
			}
		}
	}

	summary, curve := ComputeMetrics(allTrades, costs)

	calDays := int(endNorm.Sub(startNorm).Hours()/24) + 1
	disclosure := CoverageDisclosure{
		StartDate:               startNorm.Format("2006-01-02"),
		EndDate:                 endNorm.Format("2006-01-02"),
		CalendarDays:            calDays,
		TradingSessions:         len(tradingDates),
		TickersEvaluated:        len(dataset),
		InactiveTickersIncluded: inactiveCount,
		ExecutionAssumptions: fmt.Sprintf(
			"Next-session open entry; buy fee %.2f%%, sell fee %.2f%%, entry/exit slippage %.2f%%/%.2f%%; SL -%.1f%% before TP1 +%.1f%%/TP2 +%.1f%% on same-candle conflict; partial TP1 %.0f%%; max %d sessions.",
			costs.BuyFeePct, costs.SellFeePct, costs.EntrySlippagePct, costs.ExitSlippagePct,
			opts.Strategy.StopLossPct, opts.Strategy.TP1Pct, opts.Strategy.TP2Pct,
			costs.PartialTP1Fraction*100, opts.Strategy.MaxHoldSessions,
		),
	}
	if calDays < 700 {
		disclosure.LimitedHistoryWarning = fmt.Sprintf(
			"Evaluated span is %d calendar days (%d trading sessions), below the 2–3 year target; interpret statistics cautiously.",
			calDays, len(tradingDates),
		)
	}
	if inactiveCount == 0 {
		disclosure.SurvivorshipNote = "No delisted/inactive historical securities were present in this dataset; results may carry survivorship bias."
	} else {
		disclosure.SurvivorshipNote = fmt.Sprintf("Included %d inactive/delisted securities to mitigate survivorship bias.", inactiveCount)
	}

	var wf *WalkForwardReport
	if opts.WalkForwardFold {
		report := BuildWalkForwardReport(allTrades, tradingDates, costs)
		wf = &report
	}

	finished := time.Now().UTC()
	return RunRecord{
		Name:               opts.Name,
		StartDate:          startNorm.Format("2006-01-02"),
		EndDate:            endNorm.Format("2006-01-02"),
		Provider:           opts.Provider,
		AdjustmentType:     opts.AdjustmentType,
		StrategyVersion:    opts.Strategy.VersionName,
		CostConfig:         costs,
		Status:             "completed",
		Summary:            &summary,
		WalkForward:        wf,
		EquityCurve:        curve,
		CoverageDisclosure: disclosure,
		Trades:             allTrades,
		StartedAt:          started,
		FinishedAt:         &finished,
	}, nil
}

// ComputeMetrics calculates all PRD Section 5.2 statistics and the portfolio equity curve.
func ComputeMetrics(trades []SimulatedTrade, costs CostConfig) (MetricsSummary, []EquityPoint) {
	summary := MetricsSummary{
		SignalCount: len(trades),
		ByYear:      make(map[string]SliceMetrics),
		ByRegime:    make(map[string]SliceMetrics),
		ByScoreBand: make(map[string]SliceMetrics),
		ByTicker:    make(map[string]SliceMetrics),
	}

	var completed []SimulatedTrade
	for _, t := range trades {
		if t.Status == scanner.SignalInvalidated || t.ExitDate == nil {
			summary.InvalidatedSignals++
			continue
		}
		completed = append(completed, t)
	}
	summary.CompletedTrades = len(completed)
	if len(completed) == 0 {
		return summary, []EquityPoint{}
	}

	// Sort completed trades chronologically by exit date for equity curve calculation
	sortedByExit := append([]SimulatedTrade(nil), completed...)
	sort.Slice(sortedByExit, func(i, j int) bool {
		if *sortedByExit[i].ExitDate != *sortedByExit[j].ExitDate {
			return *sortedByExit[i].ExitDate < *sortedByExit[j].ExitDate
		}
		return sortedByExit[i].Symbol < sortedByExit[j].Symbol
	})

	var (
		wins, tp1Hits, tp2Hits, slHits, expHits int
		grossWins, grossLosses                  float64
		netReturns                              = make([]float64, 0, len(completed))
		maes                                    = make([]float64, 0, len(completed))
		mfes                                    = make([]float64, 0, len(completed))
		holds                                   = make([]float64, 0, len(completed))
	)

	byYear := make(map[string][]SimulatedTrade)
	byRegime := make(map[string][]SimulatedTrade)
	byBand := make(map[string][]SimulatedTrade)
	byTicker := make(map[string][]SimulatedTrade)

	for _, t := range completed {
		if t.NetReturnPct > 0 {
			wins++
			grossWins += t.NetReturnPct
		} else if t.NetReturnPct < 0 {
			grossLosses += math.Abs(t.NetReturnPct)
		}
		if t.TP1Hit {
			tp1Hits++
		}
		if t.TP2Hit {
			tp2Hits++
		}
		if t.Status == scanner.SignalStopLossReached {
			slHits++
		}
		if t.ExitReason == "expired" || t.ExitReason == "tp1_then_expired" {
			expHits++
		}

		netReturns = append(netReturns, t.NetReturnPct)
		maes = append(maes, t.MAEPct)
		mfes = append(mfes, t.MFEPct)
		holds = append(holds, float64(t.HoldingSessions))

		yr := t.SignalDate
		if len(yr) >= 4 {
			yr = yr[:4]
		}
		byYear[yr] = append(byYear[yr], t)
		if t.MarketRegime != "" {
			byRegime[t.MarketRegime] = append(byRegime[t.MarketRegime], t)
		}
		byBand[t.ScoreBand] = append(byBand[t.ScoreBand], t)
		byTicker[t.Symbol] = append(byTicker[t.Symbol], t)
	}

	n := float64(len(completed))
	summary.WinRatePct = round2(float64(wins) / n * 100.0)
	summary.TP1HitRatePct = round2(float64(tp1Hits) / n * 100.0)
	summary.TP2HitRatePct = round2(float64(tp2Hits) / n * 100.0)
	summary.StopLossRatePct = round2(float64(slHits) / n * 100.0)
	summary.ExpiryRatePct = round2(float64(expHits) / n * 100.0)

	avgNet := avgFloat(netReturns)
	summary.AvgNetReturnPct = round4(avgNet)
	summary.MedianNetReturnPct = round4(medianFloat(netReturns))
	summary.ExpectancyPct = round4(avgNet)
	if grossLosses > 0 {
		summary.ProfitFactor = round4(grossWins / grossLosses)
	} else if grossWins > 0 {
		summary.ProfitFactor = 99.99
	}

	summary.AvgMAEPct = round4(avgFloat(maes))
	summary.MedianMAEPct = round4(medianFloat(maes))
	summary.AvgMFEPct = round4(avgFloat(mfes))
	summary.MedianMFEPct = round4(medianFloat(mfes))
	summary.AvgHoldingSessions = round2(avgFloat(holds))
	summary.MedianHoldingSessions = round2(medianFloat(holds))

	// Equal-weight slot portfolio equity curve (each slot allocates equity / MaxConcurrentPositions)
	capStart := costs.InitialCapital
	if capStart <= 0 {
		capStart = 100_000_000
	}
	slots := float64(costs.MaxConcurrentPositions)
	if slots <= 0 {
		slots = 4
	}
	equity := capStart
	peak := capStart
	maxDD := 0.0
	curve := make([]EquityPoint, 0, len(sortedByExit))

	for _, t := range sortedByExit {
		alloc := equity / slots
		pnl := alloc * (t.NetReturnPct / 100.0)
		equity += pnl
		if equity > peak {
			peak = equity
		}
		dd := 0.0
		if peak > 0 {
			dd = (peak - equity) / peak * 100.0
		}
		if dd > maxDD {
			maxDD = dd
		}
		curve = append(curve, EquityPoint{
			Date:        *t.ExitDate,
			Equity:      math.Round(equity*100) / 100,
			DrawdownPct: round2(dd),
		})
	}
	summary.MaxDrawdownPct = round2(maxDD)
	summary.TotalPortfolioReturnPct = round2((equity - capStart) / capStart * 100.0)

	for k, v := range byYear {
		summary.ByYear[k] = computeSliceMetrics(v)
	}
	for k, v := range byRegime {
		summary.ByRegime[k] = computeSliceMetrics(v)
	}
	for k, v := range byBand {
		summary.ByScoreBand[k] = computeSliceMetrics(v)
	}
	for k, v := range byTicker {
		summary.ByTicker[k] = computeSliceMetrics(v)
	}

	return summary, curve
}

// BuildWalkForwardReport partitions trading dates chronologically into train/validation/test
// folds so out-of-sample trades are evaluated strictly without holdout leakage.
func BuildWalkForwardReport(trades []SimulatedTrade, tradingDates []time.Time, costs CostConfig) WalkForwardReport {
	report := WalkForwardReport{
		Method: "chronological_walk_forward_60_20_20",
		Folds:  make([]WalkForwardFold, 0),
		Note:   "Parameters are fixed prior to test evaluation; final holdout split is never used for parameter tuning.",
	}
	if len(tradingDates) < 10 {
		report.Note = "Insufficient trading sessions for multi-fold walk-forward split."
		return report
	}

	n := len(tradingDates)
	// Standard chronological 60% train / 20% validation / 20% holdout test split
	trainEndIdx := int(float64(n)*0.60) - 1
	valEndIdx := int(float64(n)*0.80) - 1
	if trainEndIdx < 1 {
		trainEndIdx = 1
	}
	if valEndIdx <= trainEndIdx {
		valEndIdx = trainEndIdx + 1
	}
	if valEndIdx >= n-1 {
		valEndIdx = n - 2
	}

	valStartStr := tradingDates[trainEndIdx+1].Format("2006-01-02")
	valEndStr := tradingDates[valEndIdx].Format("2006-01-02")
	testStartStr := tradingDates[valEndIdx+1].Format("2006-01-02")
	testEndStr := tradingDates[n-1].Format("2006-01-02")

	var valTrades, testTrades []SimulatedTrade
	for _, t := range trades {
		if t.SignalDate >= valStartStr && t.SignalDate <= valEndStr {
			valTrades = append(valTrades, t)
		} else if t.SignalDate >= testStartStr && t.SignalDate <= testEndStr {
			testTrades = append(testTrades, t)
		}
	}

	valMetrics, _ := ComputeMetrics(valTrades, costs)
	testMetrics, _ := ComputeMetrics(testTrades, costs)

	report.Folds = append(report.Folds,
		WalkForwardFold{
			Name:               "validation_split",
			TrainStart:         tradingDates[0].Format("2006-01-02"),
			TrainEnd:           tradingDates[trainEndIdx].Format("2006-01-02"),
			ValidationStart:    valStartStr,
			ValidationEnd:      valEndStr,
			TestStart:          valStartStr,
			TestEnd:            valEndStr,
			OutOfSampleMetrics: valMetrics,
		},
		WalkForwardFold{
			Name:               "final_holdout_test",
			TrainStart:         tradingDates[0].Format("2006-01-02"),
			TrainEnd:           valEndStr,
			ValidationStart:    valStartStr,
			ValidationEnd:      valEndStr,
			TestStart:          testStartStr,
			TestEnd:            testEndStr,
			OutOfSampleMetrics: testMetrics,
		},
	)
	return report
}

func computeSliceMetrics(trades []SimulatedTrade) SliceMetrics {
	if len(trades) == 0 {
		return SliceMetrics{}
	}
	wins := 0
	var sum, gWin, gLoss float64
	for _, t := range trades {
		sum += t.NetReturnPct
		if t.NetReturnPct > 0 {
			wins++
			gWin += t.NetReturnPct
		} else if t.NetReturnPct < 0 {
			gLoss += math.Abs(t.NetReturnPct)
		}
	}
	pf := 0.0
	if gLoss > 0 {
		pf = round4(gWin / gLoss)
	} else if gWin > 0 {
		pf = 99.99
	}
	return SliceMetrics{
		TradeCount:      len(trades),
		WinRatePct:      round2(float64(wins) / float64(len(trades)) * 100.0),
		AvgNetReturnPct: round4(sum / float64(len(trades))),
		ProfitFactor:    pf,
	}
}

func avgFloat(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	var sum float64
	for _, v := range vals {
		sum += v
	}
	return sum / float64(len(vals))
}

func medianFloat(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	cp := append([]float64(nil), vals...)
	sort.Float64s(cp)
	m := len(cp) / 2
	if len(cp)%2 == 1 {
		return cp[m]
	}
	return (cp[m-1] + cp[m]) / 2.0
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }
func round4(v float64) float64 { return math.Round(v*10000) / 10000 }
