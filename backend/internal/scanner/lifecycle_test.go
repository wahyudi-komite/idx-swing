package scanner_test

import (
	"testing"
	"time"

	"github.com/wahyudi-komite/idx-swing/backend/internal/decimal"
	"github.com/wahyudi-komite/idx-swing/backend/internal/indicators"
	"github.com/wahyudi-komite/idx-swing/backend/internal/scanner"
)

func makeSig(sl, tp1, tp2 int64, maxHold int) scanner.SignalRecord {
	slD := decimal.FromInt(sl)
	tp1D := decimal.FromInt(tp1)
	tp2D := decimal.FromInt(tp2)
	return scanner.SignalRecord{
		ID:              1,
		Symbol:          "INDO",
		SignalDate:      "2026-12-17",
		SignalClose:     decimal.FromInt(147),
		Status:          scanner.SignalEntryPending,
		StopLossPrice:   &slD,
		TP1Price:        &tp1D,
		TP2Price:        &tp2D,
		MaxHoldSessions: maxHold,
	}
}

func barOn(date string, o, h, l, c int64, vol uint64) indicators.Bar {
	dt, _ := time.Parse("2006-01-02", date)
	return indicators.Bar{
		TradingDate: dt,
		Open:        decimal.FromInt(o),
		High:        decimal.FromInt(h),
		Low:         decimal.FromInt(l),
		Close:       decimal.FromInt(c),
		Volume:      vol,
	}
}

func TestEvaluateSignalLifecycleStopLoss(t *testing.T) {
	sig := makeSig(139, 162, 170, 15)
	bars := []indicators.Bar{
		barOn("2026-12-18", 148, 152, 138, 140, 10_000_000),
	}
	next, evs, changed := scanner.EvaluateSignalLifecycle(sig, bars)
	if !changed {
		t.Fatal("expected state change")
	}
	if next.Status != scanner.SignalStopLossReached {
		t.Fatalf("expected stop_loss_reached, got %s", next.Status)
	}
	if len(evs) != 2 || evs[0].EventType != scanner.EventEntryFilled || evs[1].EventType != scanner.EventStopLossReached {
		t.Fatalf("unexpected events: %+v", evs)
	}
}

func TestEvaluateSignalLifecycleTP1ThenExpiry(t *testing.T) {
	sig := makeSig(139, 162, 170, 3)
	bars := []indicators.Bar{
		barOn("2026-12-18", 148, 155, 147, 152, 5_000_000),
		barOn("2026-12-21", 152, 163, 151, 160, 6_000_000), // hits TP1=162
		barOn("2026-12-22", 160, 164, 155, 158, 4_000_000), // day 3 expiry at 158
	}
	next, evs, changed := scanner.EvaluateSignalLifecycle(sig, bars)
	if !changed {
		t.Fatal("expected state change")
	}
	if next.Status != scanner.SignalExpired || next.HoldingSessions != 3 {
		t.Fatalf("expected expired after 3 sessions, got status=%s hold=%d", next.Status, next.HoldingSessions)
	}
	if next.ExitPrice == nil || *next.ExitPrice != decimal.FromInt(158) {
		t.Fatalf("expected exit price 158, got %v", next.ExitPrice)
	}
	if len(evs) != 3 || evs[1].EventType != scanner.EventTP1Reached || evs[2].EventType != scanner.EventExpired {
		t.Fatalf("unexpected events: %+v", evs)
	}
}

func TestEvaluateSignalLifecycleTP2(t *testing.T) {
	sig := makeSig(139, 162, 170, 15)
	bars := []indicators.Bar{
		barOn("2026-12-18", 148, 152, 147, 151, 5_000_000),
		barOn("2026-12-21", 152, 171, 151, 170, 8_000_000),
	}
	next, evs, _ := scanner.EvaluateSignalLifecycle(sig, bars)
	if next.Status != scanner.SignalTP2Reached {
		t.Fatalf("expected tp2_reached, got %s", next.Status)
	}
	if len(evs) != 2 || evs[1].EventType != scanner.EventTP2Reached {
		t.Fatalf("unexpected events: %+v", evs)
	}
}
