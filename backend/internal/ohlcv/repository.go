package ohlcv

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/wahyudi-komite/idx-swing/backend/internal/decimal"
	"github.com/wahyudi-komite/idx-swing/backend/internal/indicators"
	"github.com/wahyudi-komite/idx-swing/backend/internal/marketdata"
)

// UpsertResult tracks rows written during a batch OHLCV upsert.
type UpsertResult struct {
	Inserted int
	Updated  int
}

// SeriesStat reports coverage for a single (provider, adjustment_type) series.
// Raw and adjusted series are reported separately.
type SeriesStat struct {
	Provider       string  `json:"provider"`
	AdjustmentType string  `json:"adjustment_type"`
	BarCount       int64   `json:"bar_count"`
	InstrumentCnt  int64   `json:"instrument_count"`
	LatestDate     *string `json:"latest_date"`
}

// Stats summarizes stored daily OHLCV coverage.
type Stats struct {
	TotalBars           int64        `json:"total_bars"`
	InstrumentsWithBars int64        `json:"instruments_with_bars"`
	LatestTradingDate   *string      `json:"latest_trading_date"`
	Series              []SeriesStat `json:"series"`
}

// Repository defines persistence operations for idx_ohlcv_daily.
type Repository interface {
	UpsertBatch(ctx context.Context, instrumentIDs map[string]uint64, bars []marketdata.DailyBar) (UpsertResult, error)
	LatestDateByInstrument(ctx context.Context, instrumentID uint64, provider, adjustmentType string) (*time.Time, error)
	ListBarsUpTo(ctx context.Context, instrumentID uint64, provider, adjustmentType string, upTo time.Time, limit int) ([]indicators.Bar, error)
	ListBarsInRange(ctx context.Context, instrumentID uint64, provider, adjustmentType string, from, to time.Time) ([]indicators.Bar, error)
	Stats(ctx context.Context) (Stats, error)
}

// MySQLRepository implements Repository backed by MySQL 8.
type MySQLRepository struct {
	db *sql.DB
}

func NewMySQLRepository(db *sql.DB) *MySQLRepository {
	return &MySQLRepository{db: db}
}

// UpsertBatch idempotently writes bars keyed by (instrument_id, trading_date, provider, adjustment_type).
func (r *MySQLRepository) UpsertBatch(ctx context.Context, instrumentIDs map[string]uint64, bars []marketdata.DailyBar) (UpsertResult, error) {
	if len(bars) == 0 {
		return UpsertResult{}, nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return UpsertResult{}, fmt.Errorf("begin ohlcv upsert tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.PrepareContext(ctx, `
INSERT INTO idx_ohlcv_daily (
    instrument_id, trading_date,
    open_price, high_price, low_price, close_price,
    volume, value_traded, is_no_trade,
    adjustment_type, provider, source_timestamp
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
    open_price = VALUES(open_price),
    high_price = VALUES(high_price),
    low_price = VALUES(low_price),
    close_price = VALUES(close_price),
    volume = VALUES(volume),
    value_traded = VALUES(value_traded),
    is_no_trade = VALUES(is_no_trade),
    source_timestamp = VALUES(source_timestamp)
`)
	if err != nil {
		return UpsertResult{}, fmt.Errorf("prepare ohlcv upsert: %w", err)
	}
	defer stmt.Close()

	var res UpsertResult
	for _, bar := range bars {
		sym, err := marketdata.NormalizeSymbol(bar.Symbol)
		if err != nil {
			return res, err
		}
		instID, ok := instrumentIDs[sym]
		if !ok {
			return res, fmt.Errorf("unknown instrument_id for symbol %s", sym)
		}

		var valTraded any
		if bar.ValueTraded != nil {
			valTraded = bar.ValueTraded.String2()
		}
		var srcTS any
		if bar.SourceTimestamp != nil {
			srcTS = bar.SourceTimestamp.UTC()
		}

		execRes, err := stmt.ExecContext(ctx,
			instID,
			bar.TradingDate.Format("2006-01-02"),
			bar.Open.String(),
			bar.High.String(),
			bar.Low.String(),
			bar.Close.String(),
			bar.Volume,
			valTraded,
			bar.IsNoTrade,
			bar.AdjustmentType,
			bar.Provider,
			srcTS,
		)
		if err != nil {
			return res, fmt.Errorf("upsert bar %s %s: %w", sym, bar.TradingDate.Format("2006-01-02"), err)
		}
		affected, _ := execRes.RowsAffected()
		if affected == 1 {
			res.Inserted++
		} else if affected >= 2 {
			res.Updated++
		}
	}

	if err := tx.Commit(); err != nil {
		return res, fmt.Errorf("commit ohlcv upsert: %w", err)
	}
	return res, nil
}

// LatestDateByInstrument returns the latest stored trading_date for resumable incremental sync.
func (r *MySQLRepository) LatestDateByInstrument(ctx context.Context, instrumentID uint64, provider, adjustmentType string) (*time.Time, error) {
	var latest sql.NullTime
	err := r.db.QueryRowContext(ctx, `
SELECT MAX(trading_date)
FROM idx_ohlcv_daily
WHERE instrument_id = ? AND provider = ? AND adjustment_type = ?
`, instrumentID, provider, adjustmentType).Scan(&latest)
	if err != nil {
		return nil, fmt.Errorf("query latest trading_date: %w", err)
	}
	if !latest.Valid {
		return nil, nil
	}
	t := latest.Time
	return &t, nil
}

// ListBarsUpTo returns up to limit bars on or before upTo, sorted ascending by trading_date.
// This guarantees strictly point-in-time reads with zero look-ahead bias.
func (r *MySQLRepository) ListBarsUpTo(ctx context.Context, instrumentID uint64, provider, adjustmentType string, upTo time.Time, limit int) ([]indicators.Bar, error) {
	if limit <= 0 || limit > 1500 {
		limit = 260
	}
	rows, err := r.db.QueryContext(ctx, `
SELECT trading_date, open_price, high_price, low_price, close_price, volume, value_traded, is_no_trade
FROM (
    SELECT trading_date, open_price, high_price, low_price, close_price, volume, value_traded, is_no_trade
    FROM idx_ohlcv_daily
    WHERE instrument_id = ? AND provider = ? AND adjustment_type = ? AND trading_date <= ?
    ORDER BY trading_date DESC
    LIMIT ?
) AS recent
ORDER BY trading_date ASC
`, instrumentID, provider, adjustmentType, upTo.Format("2006-01-02"), limit)
	if err != nil {
		return nil, fmt.Errorf("list bars up to %s: %w", upTo.Format("2006-01-02"), err)
	}
	defer rows.Close()
	return scanIndicatorBars(rows)
}

// ListBarsInRange returns bars within [from, to] inclusive, sorted ascending by trading_date.
func (r *MySQLRepository) ListBarsInRange(ctx context.Context, instrumentID uint64, provider, adjustmentType string, from, to time.Time) ([]indicators.Bar, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT trading_date, open_price, high_price, low_price, close_price, volume, value_traded, is_no_trade
FROM idx_ohlcv_daily
WHERE instrument_id = ? AND provider = ? AND adjustment_type = ?
  AND trading_date >= ? AND trading_date <= ?
ORDER BY trading_date ASC
`, instrumentID, provider, adjustmentType, from.Format("2006-01-02"), to.Format("2006-01-02"))
	if err != nil {
		return nil, fmt.Errorf("list bars in range: %w", err)
	}
	defer rows.Close()
	return scanIndicatorBars(rows)
}

func scanIndicatorBars(rows *sql.Rows) ([]indicators.Bar, error) {
	out := make([]indicators.Bar, 0)
	for rows.Next() {
		var b indicators.Bar
		var rawVal sql.NullString
		if err := rows.Scan(&b.TradingDate, &b.Open, &b.High, &b.Low, &b.Close, &b.Volume, &rawVal, &b.IsNoTrade); err != nil {
			return nil, err
		}
		if rawVal.Valid && rawVal.String != "" {
			parsed, err := decimal.Parse(rawVal.String)
			if err == nil {
				b.ValueTraded = &parsed
			}
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// Stats returns overall and per-(provider, adjustment_type) OHLCV coverage.
func (r *MySQLRepository) Stats(ctx context.Context) (Stats, error) {
	var out Stats
	var maxDate sql.NullTime
	err := r.db.QueryRowContext(ctx, `
SELECT COUNT(*), COUNT(DISTINCT instrument_id), MAX(trading_date)
FROM idx_ohlcv_daily
`).Scan(&out.TotalBars, &out.InstrumentsWithBars, &maxDate)
	if err != nil {
		return Stats{}, fmt.Errorf("query ohlcv totals: %w", err)
	}
	if maxDate.Valid {
		formatted := maxDate.Time.Format("2006-01-02")
		out.LatestTradingDate = &formatted
	}

	rows, err := r.db.QueryContext(ctx, `
SELECT provider, adjustment_type, COUNT(*), COUNT(DISTINCT instrument_id), MAX(trading_date)
FROM idx_ohlcv_daily
GROUP BY provider, adjustment_type
ORDER BY provider ASC, adjustment_type ASC
`)
	if err != nil {
		return Stats{}, fmt.Errorf("query ohlcv series breakdown: %w", err)
	}
	defer rows.Close()

	out.Series = make([]SeriesStat, 0)
	for rows.Next() {
		var s SeriesStat
		var dt sql.NullTime
		if err := rows.Scan(&s.Provider, &s.AdjustmentType, &s.BarCount, &s.InstrumentCnt, &dt); err != nil {
			return Stats{}, err
		}
		if dt.Valid {
			formatted := dt.Time.Format("2006-01-02")
			s.LatestDate = &formatted
		}
		out.Series = append(out.Series, s)
	}
	return out, rows.Err()
}
