package scanner

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/wahyudi-komite/idx-swing/backend/internal/decimal"
	"github.com/wahyudi-komite/idx-swing/backend/internal/indicators"
)

// Repository defines persistence operations for Phase 2 scanner tables.
type Repository interface {
	EnsureStrategyConfig(ctx context.Context, cfg StrategyConfig, setActive bool) (uint64, error)
	GetActiveStrategyConfig(ctx context.Context) (uint64, StrategyConfig, error)
	CreateScanRun(ctx context.Context, run ScanRun) (uint64, error)
	CompleteScanRun(ctx context.Context, run ScanRun) error
	FailScanRun(ctx context.Context, runID uint64, finishedAt time.Time, errMsg string) error
	SaveScanResultsAndSignals(ctx context.Context, runID uint64, results []ScanResult, cfg StrategyConfig) error
	GetLatestScanRun(ctx context.Context) (*ScanRun, error)
	ListScanRuns(ctx context.Context, limit int) ([]ScanRun, error)
	ListScanResults(ctx context.Context, runID uint64, minScore float64, includeRejected bool) ([]ScanResult, error)
	GetLatestResultBySymbol(ctx context.Context, symbol string) (*ScanResult, error)
	ListSignals(ctx context.Context, symbol string, limit int) ([]SignalRecord, error)
}

// MySQLRepository implements Repository backed by MySQL 8.
type MySQLRepository struct {
	db *sql.DB
}

func NewMySQLRepository(db *sql.DB) *MySQLRepository {
	return &MySQLRepository{db: db}
}

func (r *MySQLRepository) EnsureStrategyConfig(ctx context.Context, cfg StrategyConfig, setActive bool) (uint64, error) {
	hash, err := cfg.Hash()
	if err != nil {
		return 0, err
	}
	raw, err := json.Marshal(cfg)
	if err != nil {
		return 0, err
	}

	var id uint64
	err = r.db.QueryRowContext(ctx, `SELECT id FROM idx_strategy_configs WHERE config_hash = ?`, hash).Scan(&id)
	if err == nil {
		if setActive {
			_, _ = r.db.ExecContext(ctx, `UPDATE idx_strategy_configs SET is_active = (id = ?)`, id)
		}
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, fmt.Errorf("lookup strategy config: %w", err)
	}

	if setActive {
		_, _ = r.db.ExecContext(ctx, `UPDATE idx_strategy_configs SET is_active = FALSE WHERE is_active = TRUE`)
	}
	res, err := r.db.ExecContext(ctx, `
INSERT INTO idx_strategy_configs (version_name, config_hash, config_json, is_active)
VALUES (?, ?, ?, ?)
`, cfg.VersionName, hash, string(raw), setActive)
	if err != nil {
		return 0, fmt.Errorf("insert strategy config: %w", err)
	}
	insertedID, err := res.LastInsertId()
	return uint64(insertedID), err
}

func (r *MySQLRepository) GetActiveStrategyConfig(ctx context.Context) (uint64, StrategyConfig, error) {
	var id uint64
	var raw []byte
	err := r.db.QueryRowContext(ctx, `
SELECT id, config_json FROM idx_strategy_configs WHERE is_active = TRUE ORDER BY id DESC LIMIT 1
`).Scan(&id, &raw)
	if err == sql.ErrNoRows {
		return 0, DefaultConfig(), nil
	}
	if err != nil {
		return 0, StrategyConfig{}, err
	}
	var cfg StrategyConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return 0, StrategyConfig{}, err
	}
	return id, cfg, nil
}

func (r *MySQLRepository) CreateScanRun(ctx context.Context, run ScanRun) (uint64, error) {
	res, err := r.db.ExecContext(ctx, `
INSERT INTO idx_scan_runs (
    scan_date, strategy_config_id, provider, adjustment_type,
    input_data_latest_date, status, started_at
) VALUES (?, ?, ?, ?, ?, ?, ?)
`, run.ScanDate, run.StrategyConfigID, run.Provider, run.AdjustmentType,
		run.InputDataLatestDate, run.Status, run.StartedAt.UTC())
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return uint64(id), err
}

func (r *MySQLRepository) CompleteScanRun(ctx context.Context, run ScanRun) error {
	brkJSON, _ := json.Marshal(run.RejectionBreakdown)
	var finished any
	if run.FinishedAt != nil {
		finished = run.FinishedAt.UTC()
	}
	_, err := r.db.ExecContext(ctx, `
UPDATE idx_scan_runs
SET input_data_latest_date = ?, status = ?, universe_count = ?, eligible_count = ?,
    qualified_count = ?, rejection_breakdown = ?, finished_at = ?
WHERE id = ?
`, run.InputDataLatestDate, run.Status, run.UniverseCount, run.EligibleCount,
		run.QualifiedCount, string(brkJSON), finished, run.ID)
	return err
}

func (r *MySQLRepository) FailScanRun(ctx context.Context, runID uint64, finishedAt time.Time, errMsg string) error {
	_, err := r.db.ExecContext(ctx, `
UPDATE idx_scan_runs SET status = 'failed', finished_at = ?, error_message = ? WHERE id = ?
`, finishedAt.UTC(), errMsg, runID)
	return err
}

func (r *MySQLRepository) SaveScanResultsAndSignals(ctx context.Context, runID uint64, results []ScanResult, cfg StrategyConfig) error {
	if len(results) == 0 {
		return nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	resStmt, err := tx.PrepareContext(ctx, `
INSERT INTO idx_scan_results (
    scan_run_id, instrument_id, symbol, company_name, trading_date,
    close_price, median_value_traded, active_sessions_20d,
    hard_filter_passed, rejection_reasons, total_score, score_band,
    rank_position, qualified, component_scores, indicators_json,
    evidence_json, risk_warnings_json
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
`)
	if err != nil {
		return err
	}
	defer resStmt.Close()

	sigStmt, err := tx.PrepareContext(ctx, `
INSERT INTO idx_signals (
    scan_result_id, instrument_id, symbol, signal_date, signal_close,
    total_score, score_band, status, stop_loss_price, tp1_price, tp2_price, max_hold_sessions
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
`)
	if err != nil {
		return err
	}
	defer sigStmt.Close()

	slFactor, _ := decimal.FromFloat(1.0 - cfg.StopLossPct/100.0)
	tp1Factor, _ := decimal.FromFloat(1.0 + cfg.TP1Pct/100.0)
	tp2Factor, _ := decimal.FromFloat(1.0 + cfg.TP2Pct/100.0)

	for _, item := range results {
		rejJSON, _ := json.Marshal(item.RejectionReasons)
		compJSON, _ := json.Marshal(item.Components)
		indJSON, _ := json.Marshal(item.Indicators)
		evJSON, _ := json.Marshal(item.Evidence)
		warnJSON, _ := json.Marshal(item.RiskWarnings)

		var medVal any
		if item.MedianValueTraded != nil {
			medVal = item.MedianValueTraded.String2()
		}
		var rankVal any
		if item.RankPosition != nil {
			rankVal = *item.RankPosition
		}

		execRes, err := resStmt.ExecContext(ctx,
			runID, item.InstrumentID, item.Symbol, item.CompanyName, item.TradingDate,
			item.ClosePrice.String(), medVal, item.ActiveSessions20,
			item.HardFilterPassed, string(rejJSON), item.TotalScore, item.ScoreBand,
			rankVal, item.Qualified, string(compJSON), string(indJSON),
			string(evJSON), string(warnJSON),
		)
		if err != nil {
			return fmt.Errorf("insert scan result %s: %w", item.Symbol, err)
		}

		if item.Qualified {
			resID, _ := execRes.LastInsertId()
			sl := decimal.RoundDownToIDXTick(item.ClosePrice.Mul(slFactor))
			tp1 := decimal.RoundUpToIDXTick(item.ClosePrice.Mul(tp1Factor))
			tp2 := decimal.RoundUpToIDXTick(item.ClosePrice.Mul(tp2Factor))
			if _, err := sigStmt.ExecContext(ctx,
				resID, item.InstrumentID, item.Symbol, item.TradingDate, item.ClosePrice.String(),
				item.TotalScore, item.ScoreBand, SignalEntryPending,
				sl.String(), tp1.String(), tp2.String(), cfg.MaxHoldSessions,
			); err != nil {
				return fmt.Errorf("insert signal %s: %w", item.Symbol, err)
			}
		}
	}

	return tx.Commit()
}

func (r *MySQLRepository) GetLatestScanRun(ctx context.Context) (*ScanRun, error) {
	runs, err := r.ListScanRuns(ctx, 1)
	if err != nil || len(runs) == 0 {
		return nil, err
	}
	return &runs[0], nil
}

func (r *MySQLRepository) ListScanRuns(ctx context.Context, limit int) ([]ScanRun, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows, err := r.db.QueryContext(ctx, `
SELECT r.id, r.scan_date, r.strategy_config_id, COALESCE(c.version_name, ''),
       r.provider, r.adjustment_type, r.input_data_latest_date,
       r.status, r.universe_count, r.eligible_count, r.qualified_count,
       r.rejection_breakdown, r.started_at, r.finished_at, COALESCE(r.error_message, '')
FROM idx_scan_runs r
LEFT JOIN idx_strategy_configs c ON c.id = r.strategy_config_id
ORDER BY r.scan_date DESC, r.id DESC
LIMIT ?
`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]ScanRun, 0)
	for rows.Next() {
		var run ScanRun
		var scanDt time.Time
		var inputDt sql.NullTime
		var finished sql.NullTime
		var rawBrk []byte
		if err := rows.Scan(
			&run.ID, &scanDt, &run.StrategyConfigID, &run.StrategyVersion,
			&run.Provider, &run.AdjustmentType, &inputDt,
			&run.Status, &run.UniverseCount, &run.EligibleCount, &run.QualifiedCount,
			&rawBrk, &run.StartedAt, &finished, &run.ErrorMessage,
		); err != nil {
			return nil, err
		}
		run.ScanDate = scanDt.Format("2006-01-02")
		if inputDt.Valid {
			d := inputDt.Time.Format("2006-01-02")
			run.InputDataLatestDate = &d
		}
		if finished.Valid {
			t := finished.Time
			run.FinishedAt = &t
		}
		run.RejectionBreakdown = make(map[string]int)
		if len(rawBrk) > 0 {
			_ = json.Unmarshal(rawBrk, &run.RejectionBreakdown)
		}
		out = append(out, run)
	}
	return out, rows.Err()
}

func (r *MySQLRepository) ListScanResults(ctx context.Context, runID uint64, minScore float64, includeRejected bool) ([]ScanResult, error) {
	query := `
SELECT id, scan_run_id, instrument_id, symbol, COALESCE(company_name, ''), trading_date,
       close_price, median_value_traded, active_sessions_20d, hard_filter_passed,
       rejection_reasons, total_score, score_band, rank_position, qualified,
       component_scores, indicators_json, evidence_json, risk_warnings_json
FROM idx_scan_results
WHERE scan_run_id = ?`
	args := []any{runID}
	if !includeRejected {
		query += ` AND hard_filter_passed = TRUE AND total_score >= ?`
		args = append(args, minScore)
	}
	query += ` ORDER BY qualified DESC, COALESCE(rank_position, 999999) ASC, total_score DESC, symbol ASC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanResultRows(rows)
}

func (r *MySQLRepository) GetLatestResultBySymbol(ctx context.Context, symbol string) (*ScanResult, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT id, scan_run_id, instrument_id, symbol, COALESCE(company_name, ''), trading_date,
       close_price, median_value_traded, active_sessions_20d, hard_filter_passed,
       rejection_reasons, total_score, score_band, rank_position, qualified,
       component_scores, indicators_json, evidence_json, risk_warnings_json
FROM idx_scan_results
WHERE symbol = ?
ORDER BY trading_date DESC, id DESC
LIMIT 1
`, symbol)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items, err := scanResultRows(rows)
	if err != nil || len(items) == 0 {
		return nil, err
	}
	return &items[0], nil
}

func (r *MySQLRepository) ListSignals(ctx context.Context, symbol string, limit int) ([]SignalRecord, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var rows *sql.Rows
	var err error
	if symbol != "" {
		rows, err = r.db.QueryContext(ctx, `
SELECT id, scan_result_id, instrument_id, symbol, signal_date, signal_close,
       total_score, score_band, status, entry_date, entry_price,
       stop_loss_price, tp1_price, tp2_price, max_hold_sessions,
       exit_date, exit_price, holding_sessions, net_return_pct, mae_pct, mfe_pct, COALESCE(notes, '')
FROM idx_signals
WHERE symbol = ?
ORDER BY signal_date DESC, id DESC
LIMIT ?
`, symbol, limit)
	} else {
		rows, err = r.db.QueryContext(ctx, `
SELECT id, scan_result_id, instrument_id, symbol, signal_date, signal_close,
       total_score, score_band, status, entry_date, entry_price,
       stop_loss_price, tp1_price, tp2_price, max_hold_sessions,
       exit_date, exit_price, holding_sessions, net_return_pct, mae_pct, mfe_pct, COALESCE(notes, '')
FROM idx_signals
ORDER BY signal_date DESC, id DESC
LIMIT ?
`, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	signals, err := scanSignalRows(rows)
	if err != nil || len(signals) == 0 {
		return signals, err
	}
	// Populate latest close price for open signals so the dashboard shows live mark-to-market status.
	for i := range signals {
		s := &signals[i]
		if s.Status != SignalEntryPending && s.Status != SignalActiveEvaluation {
			continue
		}
		var closeStr sql.NullString
		var dt sql.NullTime
		qErr := r.db.QueryRowContext(ctx, `
SELECT close_price, trading_date
FROM idx_ohlcv_daily
WHERE instrument_id = ?
ORDER BY trading_date DESC
LIMIT 1
`, s.InstrumentID).Scan(&closeStr, &dt)
		if qErr != nil {
			continue
		}
		if lp := parseNullFixed(closeStr); lp != nil {
			s.LastPrice = lp
			if dt.Valid {
				d := dt.Time.Format("2006-01-02")
				s.LastPriceDate = &d
			}
			ref := s.SignalClose
			if s.EntryPrice != nil && *s.EntryPrice > 0 {
				ref = *s.EntryPrice
			}
			if ref > 0 {
				pct := round2Pct((lp.Float64() - ref.Float64()) / ref.Float64() * 100.0)
				s.UnrealizedReturnPct = &pct
			}
		}
	}
	return signals, nil
}

func scanSignalRows(rows *sql.Rows) ([]SignalRecord, error) {
	out := make([]SignalRecord, 0)
	for rows.Next() {
		var s SignalRecord
		var sigDt time.Time
		var entDt, exitDt sql.NullTime
		var entP, slP, tp1P, tp2P, exitP sql.NullString
		var netRet, mae, mfe sql.NullFloat64
		if err := rows.Scan(
			&s.ID, &s.ScanResultID, &s.InstrumentID, &s.Symbol, &sigDt, &s.SignalClose,
			&s.TotalScore, &s.ScoreBand, &s.Status, &entDt, &entP,
			&slP, &tp1P, &tp2P, &s.MaxHoldSessions,
			&exitDt, &exitP, &s.HoldingSessions, &netRet, &mae, &mfe, &s.Notes,
		); err != nil {
			return nil, err
		}
		s.SignalDate = sigDt.Format("2006-01-02")
		if entDt.Valid {
			d := entDt.Time.Format("2006-01-02")
			s.EntryDate = &d
		}
		if exitDt.Valid {
			d := exitDt.Time.Format("2006-01-02")
			s.ExitDate = &d
		}
		s.EntryPrice = parseNullFixed(entP)
		s.StopLossPrice = parseNullFixed(slP)
		s.TP1Price = parseNullFixed(tp1P)
		s.TP2Price = parseNullFixed(tp2P)
		s.ExitPrice = parseNullFixed(exitP)
		if netRet.Valid {
			v := netRet.Float64
			s.NetReturnPct = &v
		}
		if mae.Valid {
			v := mae.Float64
			s.MAEPct = &v
		}
		if mfe.Valid {
			v := mfe.Float64
			s.MFEPct = &v
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func scanResultRows(rows *sql.Rows) ([]ScanResult, error) {
	out := make([]ScanResult, 0)
	for rows.Next() {
		var res ScanResult
		var dt time.Time
		var medVal sql.NullString
		var rank sql.NullInt64
		var rejRaw, compRaw, indRaw, evRaw, warnRaw []byte
		if err := rows.Scan(
			&res.ID, &res.ScanRunID, &res.InstrumentID, &res.Symbol, &res.CompanyName, &dt,
			&res.ClosePrice, &medVal, &res.ActiveSessions20, &res.HardFilterPassed,
			&rejRaw, &res.TotalScore, &res.ScoreBand, &rank, &res.Qualified,
			&compRaw, &indRaw, &evRaw, &warnRaw,
		); err != nil {
			return nil, err
		}
		res.TradingDate = dt.Format("2006-01-02")
		res.MedianValueTraded = parseNullFixed(medVal)
		if rank.Valid {
			v := int(rank.Int64)
			res.RankPosition = &v
		}
		res.RejectionReasons = make([]RejectionReason, 0)
		res.Evidence = make([]EvidenceItem, 0)
		res.RiskWarnings = make([]string, 0)
		if len(rejRaw) > 0 {
			_ = json.Unmarshal(rejRaw, &res.RejectionReasons)
		}
		if len(compRaw) > 0 {
			_ = json.Unmarshal(compRaw, &res.Components)
		}
		if len(indRaw) > 0 && string(indRaw) != "null" {
			var snap indicators.Snapshot
			if err := json.Unmarshal(indRaw, &snap); err == nil {
				res.Indicators = &snap
			}
		}
		if len(evRaw) > 0 {
			_ = json.Unmarshal(evRaw, &res.Evidence)
		}
		if len(warnRaw) > 0 {
			_ = json.Unmarshal(warnRaw, &res.RiskWarnings)
		}
		out = append(out, res)
	}
	return out, rows.Err()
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
