package calendar

import (
	"testing"
	"time"
)

func TestCalendarHolidaysAndSessions(t *testing.T) {
	jkt, _ := time.LoadLocation("Asia/Jakarta")
	cal := New(map[string]string{
		"2026-12-25": "Christmas Day",
		"2026-12-24": "Joint Leave",
	}, jkt)

	if cal.IsTradingDay(time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("expected Christmas Day to be non-trading")
	}
	if cal.IsTradingDay(time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("expected Saturday to be non-trading")
	}
	if !cal.IsTradingDay(time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("expected Wednesday Dec 23 to be trading")
	}

	next := cal.NextTradingDay(time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC))
	if next.Format("2006-01-02") != "2026-12-28" {
		t.Fatalf("expected next trading day after Dec 23 to skip holidays+weekend to 2026-12-28, got %s", next.Format("2006-01-02"))
	}

	// On Dec 28 at 10:00 WIB (before close), latest completed session should be Dec 23.
	latest := cal.LatestCompletedSession(time.Date(2026, 12, 28, 10, 0, 0, 0, jkt))
	if latest.Format("2006-01-02") != "2026-12-23" {
		t.Fatalf("expected latest completed session 2026-12-23, got %s", latest.Format("2006-01-02"))
	}

	sessions := cal.ExpectedSessionsEndingAt(time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC), 5)
	if len(sessions) != 5 {
		t.Fatalf("expected 5 sessions, got %d", len(sessions))
	}
	if sessions[0].Format("2006-01-02") != "2026-12-18" || sessions[4].Format("2006-01-02") != "2026-12-28" {
		t.Fatalf("unexpected 5-session window: first=%s last=%s", sessions[0].Format("2006-01-02"), sessions[4].Format("2006-01-02"))
	}
}
