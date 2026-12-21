package scanner

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/wahyudi-komite/idx-swing/backend/internal/decimal"
	"github.com/wahyudi-komite/idx-swing/backend/internal/indicators"
	"github.com/wahyudi-komite/idx-swing/backend/internal/ohlcv"
)

// LifecycleEventType describes a notable transition in a tracked signal.
const (
	EventEntryFilled     = "entry_filled"
	EventTP1Reached      = "tp1_reached"
	EventTP2Reached      = "tp2_reached"
	EventStopLossReached = "stop_loss_reached"
	EventExpired         = "expired"
)

// LifecycleEvent represents one alertable state transition for a tracked signal.
type LifecycleEvent struct {
	SignalID        uint64         `json:"signal_id"`
	Symbol          string         `json:"symbol"`
	EventType       string         `json:"event_type"`
	EventDate       string         `json:"event_date"`
	SignalDate      string         `json:"signal_date"`
	EntryPrice      *decimal.Fixed `json:"entry_price,omitempty"`
	ExitPrice       *decimal.Fixed `json:"exit_price,omitempty"`
	StopLossPrice   *decimal.Fixed `json:"stop_loss_price,omitempty"`
	TP1Price        *decimal.Fixed `json:"tp1_price,omitempty"`
	TP2Price        *decimal.Fixed `json:"tp2_price,omitempty"`
	HoldingSessions int            `json:"holding_sessions"`
	MaxHoldSessions int            `json:"max_hold_sessions"`
	NetReturnPct    *float64       `json:"net_return_pct,omitempty"`
	Detail          string         `json:"detail"`
}

// LifecycleRepository persists signal lifecycle updates for active/pending signals.
type LifecycleRepository interface {
	ListOpenSignals(ctx context.Context) ([]SignalRecord, error)
	UpdateSignalLifecycle(ctx context.Context, sig SignalRecord) error
}

// ListOpenSignals returns signals that are still waiting for entry or actively monitored.
func (r *MySQLRepository) ListOpenSignals(ctx context.Context) ([]SignalRecord, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT id, scan_result_id, instrument_id, symbol, signal_date, signal_close,
       total_score, score_band, status, entry_date, entry_price,
       stop_loss_price, tp1_price, tp2_price, max_hold_sessions,
       exit_date, exit_price, holding_sessions, net_return_pct, mae_pct, mfe_pct, COALESCE(notes, '')
FROM idx_signals
WHERE status IN (?, ?)
ORDER BY signal_date ASC, id ASC
`, SignalEntryPending, SignalActiveEvaluation)
	if err != nil {
		return nil, fmt.Errorf("list open signals: %w", err)
	}
	defer rows.Close()
	return scanSignalRows(rows)
}

// UpdateSignalLifecycle persists the latest evaluated state of a signal.
func (r *MySQLRepository) UpdateSignalLifecycle(ctx context.Context, s SignalRecord) error {
	var entDate, exitDate any
	if s.EntryDate != nil && *s.EntryDate != "" {
		entDate = *s.EntryDate
	}
	if s.ExitDate != nil && *s.ExitDate != "" {
		exitDate = *s.ExitDate
	}
	var entPrice, exitPrice any
	if s.EntryPrice != nil {
		entPrice = s.EntryPrice.String()
	}
	if s.ExitPrice != nil {
		exitPrice = s.ExitPrice.String()
	}
	var netRet, mae, mfe any
	if s.NetReturnPct != nil {
		netRet = *s.NetReturnPct
	}
	if s.MAEPct != nil {
		mae = *s.MAEPct
	}
	if s.MFEPct != nil {
		mfe = *s.MFEPct
	}
	var notes any
	if s.Notes != "" {
		n := s.Notes
		if len(n) > 255 {
			n = n[:255]
		}
		notes = n
	}

	_, err := r.db.ExecContext(ctx, `
UPDATE idx_signals
SET status = ?,
    entry_date = ?,
    entry_price = ?,
    exit_date = ?,
    exit_price = ?,
    holding_sessions = ?,
    net_return_pct = ?,
    mae_pct = ?,
    mfe_pct = ?,
    notes = ?
WHERE id = ?
`, s.Status, entDate, entPrice, exitDate, exitPrice, s.HoldingSessions, netRet, mae, mfe, notes, s.ID)
	if err != nil {
		return fmt.Errorf("update signal %d (%s): %w", s.ID, s.Symbol, err)
	}
	return nil
}

// EvaluateSignalLifecycle advances a pending or active signal across subsequent daily OHLCV bars.
// It checks conservative SL-before-TP ordering, records TP1 hit without prematurely closing,
// closes at TP2 / SL / gap-down SL, or expires at the Close of max_hold_sessions.
func EvaluateSignalLifecycle(sig SignalRecord, barsAfterSignal []indicators.Bar) (SignalRecord, []LifecycleEvent, bool) {
	updated := sig
	changed := false
	events := make([]LifecycleEvent, 0)

	if updated.Status != SignalEntryPending && updated.Status != SignalActiveEvaluation {
		return updated, events, false
	}
	maxHold := updated.MaxHoldSessions
	if maxHold < 1 {
		maxHold = 15
	}

	var mae float64
	if updated.MAEPct != nil {
		mae = *updated.MAEPct
	}
	var mfe float64
	if updated.MFEPct != nil {
		mfe = *updated.MFEPct
	}
	tp1Hit := strings.Contains(updated.Notes, "tp1_hit")

	holdSessions := 0
	for _, bar := range barsAfterSignal {
		dtStr := bar.TradingDate.Format("2006-01-02")
		if dtStr <= updated.SignalDate {
			continue
		}
		if bar.IsNoTrade || bar.Volume == 0 {
			continue
		}

		// Step 1: Fill entry on the first traded session after signal_date.
		if updated.EntryPrice == nil || updated.EntryDate == nil {
			entDt := dtStr
			entPrice := bar.Open
			updated.EntryDate = &entDt
			updated.EntryPrice = &entPrice
			updated.Status = SignalActiveEvaluation
			changed = true
			events = append(events, LifecycleEvent{
				SignalID:        updated.ID,
				Symbol:          updated.Symbol,
				EventType:       EventEntryFilled,
				EventDate:       dtStr,
				SignalDate:      updated.SignalDate,
				EntryPrice:      &entPrice,
				StopLossPrice:   updated.StopLossPrice,
				TP1Price:        updated.TP1Price,
				TP2Price:        updated.TP2Price,
				HoldingSessions: 1,
				MaxHoldSessions: maxHold,
				Detail:          fmt.Sprintf("Entry terisi di harga Open Rp%s", entPrice.String2()),
			})
		}

		holdSessions++
		entry := *updated.EntryPrice
		entryF := entry.Float64()
		if entryF <= 0 {
			continue
		}

		// Update MAE / MFE relative to entry.
		lowRet := (bar.Low.Float64() - entryF) / entryF * 100.0
		highRet := (bar.High.Float64() - entryF) / entryF * 100.0
		if holdSessions == 1 || lowRet < mae {
			mae = round2Pct(lowRet)
		}
		if holdSessions == 1 || highRet > mfe {
			mfe = round2Pct(highRet)
		}
		updated.MAEPct = &mae
		updated.MFEPct = &mfe
		updated.HoldingSessions = holdSessions
		changed = true

		// Step 2: Check conservative SL-before-TP.
		if updated.StopLossPrice != nil {
			sl := *updated.StopLossPrice
			if bar.Open <= sl {
				exitDt := dtStr
				exitPrice := bar.Open
				ret := round2Pct((exitPrice.Float64() - entryF) / entryF * 100.0)
				updated.Status = SignalStopLossReached
				updated.ExitDate = &exitDt
				updated.ExitPrice = &exitPrice
				updated.NetReturnPct = &ret
				updated.Notes = appendNote(updated.Notes, "gap_stop_loss")
				events = append(events, LifecycleEvent{
					SignalID:        updated.ID,
					Symbol:          updated.Symbol,
					EventType:       EventStopLossReached,
					EventDate:       dtStr,
					SignalDate:      updated.SignalDate,
					EntryPrice:      &entry,
					ExitPrice:       &exitPrice,
					StopLossPrice:   updated.StopLossPrice,
					HoldingSessions: holdSessions,
					MaxHoldSessions: maxHold,
					NetReturnPct:    &ret,
					Detail:          fmt.Sprintf("Gap-down Stop Loss tersentuh di Open Rp%s", exitPrice.String2()),
				})
				return updated, events, true
			}
			if bar.Low <= sl {
				exitDt := dtStr
				exitPrice := sl
				ret := round2Pct((exitPrice.Float64() - entryF) / entryF * 100.0)
				updated.Status = SignalStopLossReached
				updated.ExitDate = &exitDt
				updated.ExitPrice = &exitPrice
				updated.NetReturnPct = &ret
				updated.Notes = appendNote(updated.Notes, "stop_loss")
				events = append(events, LifecycleEvent{
					SignalID:        updated.ID,
					Symbol:          updated.Symbol,
					EventType:       EventStopLossReached,
					EventDate:       dtStr,
					SignalDate:      updated.SignalDate,
					EntryPrice:      &entry,
					ExitPrice:       &exitPrice,
					StopLossPrice:   updated.StopLossPrice,
					HoldingSessions: holdSessions,
					MaxHoldSessions: maxHold,
					NetReturnPct:    &ret,
					Detail:          fmt.Sprintf("Stop Loss tersentuh di Rp%s", exitPrice.String2()),
				})
				return updated, events, true
			}
		}

		// Step 3: Check TP2 (full target exit).
		if updated.TP2Price != nil && bar.High >= *updated.TP2Price {
			exitDt := dtStr
			exitPrice := *updated.TP2Price
			ret := round2Pct((exitPrice.Float64() - entryF) / entryF * 100.0)
			updated.Status = SignalTP2Reached
			updated.ExitDate = &exitDt
			updated.ExitPrice = &exitPrice
			updated.NetReturnPct = &ret
			updated.Notes = appendNote(updated.Notes, "tp2_reached")
			events = append(events, LifecycleEvent{
				SignalID:        updated.ID,
				Symbol:          updated.Symbol,
				EventType:       EventTP2Reached,
				EventDate:       dtStr,
				SignalDate:      updated.SignalDate,
				EntryPrice:      &entry,
				ExitPrice:       &exitPrice,
				TP2Price:        updated.TP2Price,
				HoldingSessions: holdSessions,
				MaxHoldSessions: maxHold,
				NetReturnPct:    &ret,
				Detail:          fmt.Sprintf("Target TP2 tercapai di Rp%s", exitPrice.String2()),
			})
			return updated, events, true
		}

		// Step 4: Check TP1 (milestone alert; keep tracking until TP2/SL/expiry).
		if updated.TP1Price != nil && !tp1Hit && bar.High >= *updated.TP1Price {
			tp1Hit = true
			tp1 := *updated.TP1Price
			ret := round2Pct((tp1.Float64() - entryF) / entryF * 100.0)
			updated.Notes = appendNote(updated.Notes, "tp1_hit")
			events = append(events, LifecycleEvent{
				SignalID:        updated.ID,
				Symbol:          updated.Symbol,
				EventType:       EventTP1Reached,
				EventDate:       dtStr,
				SignalDate:      updated.SignalDate,
				EntryPrice:      &entry,
				ExitPrice:       &tp1,
				TP1Price:        updated.TP1Price,
				TP2Price:        updated.TP2Price,
				HoldingSessions: holdSessions,
				MaxHoldSessions: maxHold,
				NetReturnPct:    &ret,
				Detail:          fmt.Sprintf("Target TP1 tersentuh di Rp%s (posisi tetap dipantau menuju TP2/SL/max hold)", tp1.String2()),
			})
		}

		// Step 5: Time-based exit at max_hold_sessions.
		if holdSessions >= maxHold {
			exitDt := dtStr
			exitPrice := bar.Close
			ret := round2Pct((exitPrice.Float64() - entryF) / entryF * 100.0)
			updated.Status = SignalExpired
			updated.ExitDate = &exitDt
			updated.ExitPrice = &exitPrice
			updated.NetReturnPct = &ret
			if tp1Hit {
				updated.Notes = appendNote(updated.Notes, "tp1_then_expired")
			} else {
				updated.Notes = appendNote(updated.Notes, "expired")
			}
			events = append(events, LifecycleEvent{
				SignalID:        updated.ID,
				Symbol:          updated.Symbol,
				EventType:       EventExpired,
				EventDate:       dtStr,
				SignalDate:      updated.SignalDate,
				EntryPrice:      &entry,
				ExitPrice:       &exitPrice,
				HoldingSessions: holdSessions,
				MaxHoldSessions: maxHold,
				NetReturnPct:    &ret,
				Detail:          fmt.Sprintf("Max hold %d hari bursa tercapai tanpa kena SL/TP2; exit evaluasi di Close Rp%s", maxHold, exitPrice.String2()),
			})
			return updated, events, true
		}
	}

	return updated, events, changed
}

// TrackOpenSignals evaluates all pending/active signals against persisted OHLCV up to asOfDate.
func TrackOpenSignals(
	ctx context.Context,
	lifeRepo LifecycleRepository,
	ohlcvRepo ohlcv.Repository,
	provider, adjType string,
	asOfDate time.Time,
) ([]LifecycleEvent, int, error) {
	openSigs, err := lifeRepo.ListOpenSignals(ctx)
	if err != nil {
		return nil, 0, err
	}
	var allEvents []LifecycleEvent
	updatedCount := 0
	for _, sig := range openSigs {
		sigDt, err := time.Parse("2006-01-02", sig.SignalDate)
		if err != nil {
			continue
		}
		bars, err := ohlcvRepo.ListBarsInRange(ctx, sig.InstrumentID, provider, adjType, sigDt.AddDate(0, 0, 1), asOfDate)
		if err != nil {
			return allEvents, updatedCount, fmt.Errorf("load bars for signal %s: %w", sig.Symbol, err)
		}
		next, evs, changed := EvaluateSignalLifecycle(sig, bars)
		if changed {
			if err := lifeRepo.UpdateSignalLifecycle(ctx, next); err != nil {
				return allEvents, updatedCount, err
			}
			updatedCount++
		}
		allEvents = append(allEvents, evs...)
	}
	return allEvents, updatedCount, nil
}

func appendNote(existing, tag string) string {
	if existing == "" {
		return tag
	}
	if strings.Contains(existing, tag) {
		return existing
	}
	return existing + "," + tag
}

func round2Pct(v float64) float64 {
	return math.Round(v*100) / 100
}
