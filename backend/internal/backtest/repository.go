package backtest

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/wahyudi-komite/idx-swing/backend/internal/decimal"
)

// Repository persists backtest runs and trade simulations.
type Repository interface {
	CreateRun(ctx context.Context, run RunRecord) (uint64, error)
	CompleteRun(ctx context.Context, run RunRecord) error
	FailRun(ctx context.Context, runID uint64, finishedAt time.Time, errMsg string) error
	ListRuns(ctx context.Context, limit int) ([]RunRecord, error)
	GetRun(ctx context.Context, runID uint64, includeTrades bool) (*RunRecord, error)
	ListTrades(ctx context.Context, runID uint64) ([]SimulatedTrade, error)
}

// MySQLRepository implements Repository backed by MySQL 8.
type MySQLRepository struct {
	db *sql.DB
}

func NewMySQLRepository(db *sql.DB) *MySQLRepository {
	return &MySQLRepository{db: db}
}

func (r *MySQLRepository) CreateRun(ctx context.Context, run RunRecord) (uint64, error) {
	costJSON, _ := json.Marshal(run.CostConfig)
	res, err := r.db.ExecContext(ctx, `
INSERT INTO idx_backtest_runs (
    name, start_date, end_date, provider, adjustment_type,
    strategy_config_id, cost_config_json, status, started_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
`, run.Name, run.StartDate, run.EndDate, run.Provider, run.AdjustmentType,
		run.StrategyConfigID, string(costJSON), run.Status, run.StartedAt.UTC())
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return uint64(id), err
}

func (r *MySQLRepository) CompleteRun(ctx context.Context, run RunRecord) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	sumJSON, _ := json.Marshal(run.Summary)
	wfJSON, _ := json.Marshal(run.WalkForward)
	eqJSON, _ := json.Marshal(run.EquityCurve)
	covJSON, _ := json.Marshal(run.CoverageDisclosure)

	var finished any
	if run.FinishedAt != nil {
		finished = run.FinishedAt.UTC()
	}
	if _, err := tx.ExecContext(ctx, `
UPDATE idx_backtest_runs
SET status = ?, summary_json = ?, walk_forward_json = ?,
    equity_curve_json = ?, coverage_disclosure_json = ?, finished_at = ?
WHERE id = ?
`, run.Status, string(sumJSON), string(wfJSON), string(eqJSON), string(covJSON), finished, run.ID); err != nil {
		return err
	}

	if len(run.Trades) > 0 {
		stmt, err := tx.PrepareContext(ctx, `
INSERT INTO idx_backtest_trades (
    backtest_run_id, symbol, signal_date, entry_date, exit_date,
    entry_price, exit_price, stop_loss_price, tp1_price, tp2_price,
    status, exit_reason, holding_sessions, gross_return_pct, net_return_pct,
    costs_pct, mae_pct, mfe_pct, score, score_band, fold_name
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
`)
		if err != nil {
			return err
		}
		defer stmt.Close()

		for _, t := range run.Trades {
			if _, err := stmt.ExecContext(ctx,
				run.ID, t.Symbol, t.SignalDate, t.EntryDate, t.ExitDate,
				nullFixedVal(t.EntryPrice), nullFixedVal(t.ExitPrice),
				nullFixedVal(t.StopLossPrice), nullFixedVal(t.TP1Price), nullFixedVal(t.TP2Price),
				t.Status, t.ExitReason, t.HoldingSessions, t.GrossReturnPct, t.NetReturnPct,
				t.CostsPct, t.MAEPct, t.MFEPct, t.Score, t.ScoreBand, t.FoldName,
			); err != nil {
				return fmt.Errorf("insert backtest trade %s: %w", t.Symbol, err)
			}
		}
	}

	return tx.Commit()
}

func (r *MySQLRepository) FailRun(ctx context.Context, runID uint64, finishedAt time.Time, errMsg string) error {
	_, err := r.db.ExecContext(ctx, `
UPDATE idx_backtest_runs SET status = 'failed', finished_at = ?, error_message = ? WHERE id = ?
`, finishedAt.UTC(), errMsg, runID)
	return err
}

func (r *MySQLRepository) ListRuns(ctx context.Context, limit int) ([]RunRecord, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows, err := r.db.QueryContext(ctx, `
SELECT b.id, b.name, b.start_date, b.end_date, b.provider, b.adjustment_type,
       b.strategy_config_id, COALESCE(c.version_name, ''), b.cost_config_json,
       b.status, b.summary_json, b.walk_forward_json, b.equity_curve_json,
       b.coverage_disclosure_json, b.started_at, b.finished_at, COALESCE(b.error_message, '')
FROM idx_backtest_runs b
LEFT JOIN idx_strategy_configs c ON c.id = b.strategy_config_id
ORDER BY b.id DESC
LIMIT ?
`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]RunRecord, 0)
	for rows.Next() {
		rec, err := scanRunRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (r *MySQLRepository) GetRun(ctx context.Context, runID uint64, includeTrades bool) (*RunRecord, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT b.id, b.name, b.start_date, b.end_date, b.provider, b.adjustment_type,
       b.strategy_config_id, COALESCE(c.version_name, ''), b.cost_config_json,
       b.status, b.summary_json, b.walk_forward_json, b.equity_curve_json,
       b.coverage_disclosure_json, b.started_at, b.finished_at, COALESCE(b.error_message, '')
FROM idx_backtest_runs b
LEFT JOIN idx_strategy_configs c ON c.id = b.strategy_config_id
WHERE b.id = ?
`, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, nil
	}
	rec, err := scanRunRow(rows)
	if err != nil {
		return nil, err
	}
	if includeTrades {
		trades, err := r.ListTrades(ctx, runID)
		if err != nil {
			return nil, err
		}
		rec.Trades = trades
	}
	return &rec, nil
}

func (r *MySQLRepository) ListTrades(ctx context.Context, runID uint64) ([]SimulatedTrade, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT symbol, signal_date, entry_date, exit_date,
       entry_price, exit_price, stop_loss_price, tp1_price, tp2_price,
       status, exit_reason, holding_sessions, gross_return_pct, net_return_pct,
       costs_pct, mae_pct, mfe_pct, score, score_band, COALESCE(fold_name, '')
FROM idx_backtest_trades
WHERE backtest_run_id = ?
ORDER BY signal_date ASC, id ASC
`, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]SimulatedTrade, 0)
	for rows.Next() {
		var t SimulatedTrade
		var sigDt time.Time
		var entDt, exitDt sql.NullTime
		var entP, exitP, slP, tp1P, tp2P sql.NullString
		if err := rows.Scan(
			&t.Symbol, &sigDt, &entDt, &exitDt,
			&entP, &exitP, &slP, &tp1P, &tp2P,
			&t.Status, &t.ExitReason, &t.HoldingSessions, &t.GrossReturnPct, &t.NetReturnPct,
			&t.CostsPct, &t.MAEPct, &t.MFEPct, &t.Score, &t.ScoreBand, &t.FoldName,
		); err != nil {
			return nil, err
		}
		t.SignalDate = sigDt.Format("2006-01-02")
		if entDt.Valid {
			s := entDt.Time.Format("2006-01-02")
			t.EntryDate = &s
		}
		if exitDt.Valid {
			s := exitDt.Time.Format("2006-01-02")
			t.ExitDate = &s
		}
		t.EntryPrice = parseNullFixed(entP)
		t.ExitPrice = parseNullFixed(exitP)
		t.StopLossPrice = parseNullFixed(slP)
		t.TP1Price = parseNullFixed(tp1P)
		t.TP2Price = parseNullFixed(tp2P)
		t.TP1Hit = t.ExitReason == "tp1_reached" || t.ExitReason == "tp2_reached" || t.ExitReason == "tp1_then_sl" || t.ExitReason == "tp1_then_expired" || t.ExitReason == "tp1_then_gap_sl"
		t.TP2Hit = t.ExitReason == "tp2_reached"
		out = append(out, t)
	}
	return out, rows.Err()
}

func scanRunRow(rows *sql.Rows) (RunRecord, error) {
	var rec RunRecord
	var startDt, endDt time.Time
	var finished sql.NullTime
	var costRaw, sumRaw, wfRaw, eqRaw, covRaw []byte
	if err := rows.Scan(
		&rec.ID, &rec.Name, &startDt, &endDt, &rec.Provider, &rec.AdjustmentType,
		&rec.StrategyConfigID, &rec.StrategyVersion, &costRaw,
		&rec.Status, &sumRaw, &wfRaw, &eqRaw, &covRaw,
		&rec.StartedAt, &finished, &rec.ErrorMessage,
	); err != nil {
		return RunRecord{}, err
	}
	rec.StartDate = startDt.Format("2006-01-02")
	rec.EndDate = endDt.Format("2006-01-02")
	if finished.Valid {
		t := finished.Time
		rec.FinishedAt = &t
	}
	if len(costRaw) > 0 {
		_ = json.Unmarshal(costRaw, &rec.CostConfig)
	}
	if len(sumRaw) > 0 && string(sumRaw) != "null" {
		var s MetricsSummary
		if err := json.Unmarshal(sumRaw, &s); err == nil {
			rec.Summary = &s
		}
	}
	if len(wfRaw) > 0 && string(wfRaw) != "null" {
		var w WalkForwardReport
		if err := json.Unmarshal(wfRaw, &w); err == nil {
			rec.WalkForward = &w
		}
	}
	if len(eqRaw) > 0 && string(eqRaw) != "null" {
		_ = json.Unmarshal(eqRaw, &rec.EquityCurve)
	}
	if len(covRaw) > 0 && string(covRaw) != "null" {
		_ = json.Unmarshal(covRaw, &rec.CoverageDisclosure)
	}
	return rec, nil
}

func nullFixedVal(f *decimal.Fixed) any {
	if f == nil {
		return nil
	}
	return f.String()
}

func parseNullFixed(s sql.NullString) *decimal.Fixed {
	if !s.Valid || s.String == "" {
		return nil
	}
	v, err := decimal.Parse(s.String)
	if err != nil {
		return nil
	}
	return &v
}
