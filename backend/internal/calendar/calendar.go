// Package calendar provides Indonesia Stock Exchange (IDX / BEI) trading-day
// logic in Asia/Jakarta time, accounting for weekends and exchange holidays.
package calendar

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Calendar determines valid IDX trading sessions using weekday rules plus
// persisted exchange holidays from idx_trading_calendar.
type Calendar struct {
	holidays map[string]string // "YYYY-MM-DD" -> holiday name
	location *time.Location
}

// New constructs an IDX Calendar with optional holiday map ("YYYY-MM-DD" -> name).
func New(holidays map[string]string, loc *time.Location) *Calendar {
	if loc == nil {
		var err error
		loc, err = time.LoadLocation("Asia/Jakarta")
		if err != nil {
			loc = time.FixedZone("WIB", 7*3600)
		}
	}
	cp := make(map[string]string, len(holidays))
	for k, v := range holidays {
		cp[k] = v
	}
	return &Calendar{holidays: cp, location: loc}
}

// LoadFromDB loads non-trading holiday dates from idx_trading_calendar.
func LoadFromDB(ctx context.Context, db *sql.DB, loc *time.Location) (*Calendar, error) {
	holidays := make(map[string]string)
	if db != nil {
		rows, err := db.QueryContext(ctx, `
SELECT trading_date, COALESCE(holiday_name, 'IDX Holiday')
FROM idx_trading_calendar
WHERE is_trading_day = FALSE
`)
		if err != nil {
			return nil, fmt.Errorf("query idx_trading_calendar: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var dt time.Time
			var name string
			if err := rows.Scan(&dt, &name); err != nil {
				return nil, fmt.Errorf("scan idx_trading_calendar: %w", err)
			}
			holidays[dt.Format("2006-01-02")] = name
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	return New(holidays, loc), nil
}

// IsTradingDay reports whether date is a valid IDX trading session (Mon–Fri and not a holiday).
func (c *Calendar) IsTradingDay(d time.Time) bool {
	wd := d.Weekday()
	if wd == time.Saturday || wd == time.Sunday {
		return false
	}
	_, isHoliday := c.holidays[d.Format("2006-01-02")]
	return !isHoliday
}

// HolidayName returns the holiday description if date is a known IDX holiday.
func (c *Calendar) HolidayName(d time.Time) (string, bool) {
	name, ok := c.holidays[d.Format("2006-01-02")]
	return name, ok
}

// NormalizeDate truncates a timestamp to UTC midnight preserving its calendar YYYY-MM-DD.
func NormalizeDate(d time.Time) time.Time {
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)
}

// PreviousTradingDay returns the latest IDX trading session strictly before d.
func (c *Calendar) PreviousTradingDay(d time.Time) time.Time {
	cur := NormalizeDate(d).AddDate(0, 0, -1)
	for !c.IsTradingDay(cur) {
		cur = cur.AddDate(0, 0, -1)
	}
	return cur
}

// NextTradingDay returns the earliest IDX trading session strictly after d.
func (c *Calendar) NextTradingDay(d time.Time) time.Time {
	cur := NormalizeDate(d).AddDate(0, 0, 1)
	for !c.IsTradingDay(cur) {
		cur = cur.AddDate(0, 0, 1)
	}
	return cur
}

// AddTradingDays advances (n > 0) or rewinds (n < 0) by n IDX trading sessions.
func (c *Calendar) AddTradingDays(d time.Time, n int) time.Time {
	cur := NormalizeDate(d)
	if n > 0 {
		for i := 0; i < n; i++ {
			cur = c.NextTradingDay(cur)
		}
	} else if n < 0 {
		for i := 0; i < -n; i++ {
			cur = c.PreviousTradingDay(cur)
		}
	}
	return cur
}

// LatestCompletedSession returns the latest completed IDX session as of now.
// IDX regular session closes at 16:00 WIB; we apply a 30-minute post-close buffer (16:30 WIB).
func (c *Calendar) LatestCompletedSession(now time.Time) time.Time {
	local := now.In(c.location)
	cur := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)

	if c.IsTradingDay(cur) {
		closeBuffer := time.Date(local.Year(), local.Month(), local.Day(), 16, 30, 0, 0, c.location)
		if local.Before(closeBuffer) {
			return c.PreviousTradingDay(cur)
		}
		return cur
	}
	return c.PreviousTradingDay(cur)
}

// ExpectedSessionsEndingAt returns exactly count expected IDX trading dates ending on or before endDate,
// sorted in ascending chronological order.
func (c *Calendar) ExpectedSessionsEndingAt(endDate time.Time, count int) []time.Time {
	if count <= 0 {
		return nil
	}
	out := make([]time.Time, count)
	cur := NormalizeDate(endDate)
	if !c.IsTradingDay(cur) {
		cur = c.PreviousTradingDay(cur)
	}
	for i := count - 1; i >= 0; i-- {
		out[i] = cur
		if i > 0 {
			cur = c.PreviousTradingDay(cur)
		}
	}
	return out
}
