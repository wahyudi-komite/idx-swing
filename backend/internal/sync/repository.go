package sync

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

const (
	StatusRunning = "running"
	StatusSuccess = "success"
	StatusPartial = "partial"
	StatusFailed  = "failed"

	HealthHealthy  = "healthy"
	HealthDegraded = "degraded"
	HealthFailing  = "failing"
	HealthUnknown  = "unknown"
)

// SyncLog represents a row in idx_data_sync_logs.
type SyncLog struct {
	ID              uint64         `json:"id"`
	Provider        string         `json:"provider"`
	SyncType        string         `json:"sync_type"`
	StartedAt       time.Time      `json:"started_at"`
	FinishedAt      *time.Time     `json:"finished_at"`
	Status          string         `json:"status"`
	RecordsRead     int            `json:"records_read"`
	RecordsInserted int            `json:"records_inserted"`
	RecordsUpdated  int            `json:"records_updated"`
	ErrorMessage    string         `json:"error_message,omitempty"`
	Metadata        map[string]any `json:"metadata,omitempty"`
}

// ProviderHealth represents a row in idx_provider_health.
type ProviderHealth struct {
	Provider            string     `json:"provider"`
	LastSuccessAt       *time.Time `json:"last_success_at"`
	LastFailureAt       *time.Time `json:"last_failure_at"`
	LastStatus          string     `json:"last_status"`
	ConsecutiveFailures int        `json:"consecutive_failures"`
	LastError           string     `json:"last_error,omitempty"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

// Repository persists sync run logs and provider health metrics.
type Repository interface {
	StartRun(ctx context.Context, provider, syncType string, startedAt time.Time, meta map[string]any) (uint64, error)
	FinishRun(ctx context.Context, id uint64, finishedAt time.Time, status string, read, inserted, updated int, errMsg string, meta map[string]any) error
	RecordProviderSuccess(ctx context.Context, provider string, at time.Time) error
	RecordProviderFailure(ctx context.Context, provider string, at time.Time, errMsg string) error
	ListRecentLogs(ctx context.Context, limit int, provider string) ([]SyncLog, error)
	ListProviderHealth(ctx context.Context) ([]ProviderHealth, error)
}

// MySQLRepository implements Repository backed by MySQL 8.
type MySQLRepository struct {
	db *sql.DB
}

func NewMySQLRepository(db *sql.DB) *MySQLRepository {
	return &MySQLRepository{db: db}
}

func (r *MySQLRepository) StartRun(ctx context.Context, provider, syncType string, startedAt time.Time, meta map[string]any) (uint64, error) {
	var metaJSON any
	if len(meta) > 0 {
		b, err := json.Marshal(meta)
		if err != nil {
			return 0, err
		}
		metaJSON = string(b)
	}
	res, err := r.db.ExecContext(ctx, `
INSERT INTO idx_data_sync_logs (provider, sync_type, started_at, status, metadata)
VALUES (?, ?, ?, ?, ?)
`, provider, syncType, startedAt.UTC(), StatusRunning, metaJSON)
	if err != nil {
		return 0, fmt.Errorf("insert sync log: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return uint64(id), nil
}

func (r *MySQLRepository) FinishRun(ctx context.Context, id uint64, finishedAt time.Time, status string, read, inserted, updated int, errMsg string, meta map[string]any) error {
	var metaJSON any
	if len(meta) > 0 {
		b, err := json.Marshal(meta)
		if err != nil {
			return err
		}
		metaJSON = string(b)
	}
	var errNullable any
	if errMsg != "" {
		errNullable = errMsg
	}
	_, err := r.db.ExecContext(ctx, `
UPDATE idx_data_sync_logs
SET finished_at = ?, status = ?, records_read = ?, records_inserted = ?, records_updated = ?,
    error_message = ?, metadata = COALESCE(?, metadata)
WHERE id = ?
`, finishedAt.UTC(), status, read, inserted, updated, errNullable, metaJSON, id)
	if err != nil {
		return fmt.Errorf("finish sync log %d: %w", id, err)
	}
	return nil
}

func (r *MySQLRepository) RecordProviderSuccess(ctx context.Context, provider string, at time.Time) error {
	_, err := r.db.ExecContext(ctx, `
INSERT INTO idx_provider_health (provider, last_success_at, last_status, consecutive_failures, last_error)
VALUES (?, ?, ?, 0, NULL)
ON DUPLICATE KEY UPDATE
    last_success_at = VALUES(last_success_at),
    last_status = VALUES(last_status),
    consecutive_failures = 0,
    last_error = NULL
`, provider, at.UTC(), HealthHealthy)
	if err != nil {
		return fmt.Errorf("record provider success: %w", err)
	}
	return nil
}

func (r *MySQLRepository) RecordProviderFailure(ctx context.Context, provider string, at time.Time, errMsg string) error {
	_, err := r.db.ExecContext(ctx, `
INSERT INTO idx_provider_health (provider, last_failure_at, last_status, consecutive_failures, last_error)
VALUES (?, ?, ?, 1, ?)
ON DUPLICATE KEY UPDATE
    last_failure_at = VALUES(last_failure_at),
    consecutive_failures = consecutive_failures + 1,
    last_status = CASE WHEN consecutive_failures + 1 >= 3 THEN 'failing' ELSE 'degraded' END,
    last_error = VALUES(last_error)
`, provider, at.UTC(), HealthDegraded, errMsg)
	if err != nil {
		return fmt.Errorf("record provider failure: %w", err)
	}
	return nil
}

func (r *MySQLRepository) ListRecentLogs(ctx context.Context, limit int, provider string) ([]SyncLog, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	var rows *sql.Rows
	var err error
	if provider != "" {
		rows, err = r.db.QueryContext(ctx, `
SELECT id, provider, sync_type, started_at, finished_at, status,
       records_read, records_inserted, records_updated, COALESCE(error_message, ''), metadata
FROM idx_data_sync_logs
WHERE provider = ?
ORDER BY started_at DESC, id DESC
LIMIT ?
`, provider, limit)
	} else {
		rows, err = r.db.QueryContext(ctx, `
SELECT id, provider, sync_type, started_at, finished_at, status,
       records_read, records_inserted, records_updated, COALESCE(error_message, ''), metadata
FROM idx_data_sync_logs
ORDER BY started_at DESC, id DESC
LIMIT ?
`, limit)
	}
	if err != nil {
		return nil, fmt.Errorf("list sync logs: %w", err)
	}
	defer rows.Close()

	out := make([]SyncLog, 0)
	for rows.Next() {
		var l SyncLog
		var finished sql.NullTime
		var rawMeta []byte
		if err := rows.Scan(
			&l.ID, &l.Provider, &l.SyncType, &l.StartedAt, &finished, &l.Status,
			&l.RecordsRead, &l.RecordsInserted, &l.RecordsUpdated, &l.ErrorMessage, &rawMeta,
		); err != nil {
			return nil, err
		}
		if finished.Valid {
			t := finished.Time
			l.FinishedAt = &t
		}
		if len(rawMeta) > 0 {
			_ = json.Unmarshal(rawMeta, &l.Metadata)
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (r *MySQLRepository) ListProviderHealth(ctx context.Context) ([]ProviderHealth, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT provider, last_success_at, last_failure_at, last_status,
       consecutive_failures, COALESCE(last_error, ''), updated_at
FROM idx_provider_health
ORDER BY provider ASC
`)
	if err != nil {
		return nil, fmt.Errorf("list provider health: %w", err)
	}
	defer rows.Close()

	out := make([]ProviderHealth, 0)
	for rows.Next() {
		var h ProviderHealth
		var lastSuccess, lastFailure sql.NullTime
		if err := rows.Scan(
			&h.Provider, &lastSuccess, &lastFailure, &h.LastStatus,
			&h.ConsecutiveFailures, &h.LastError, &h.UpdatedAt,
		); err != nil {
			return nil, err
		}
		if lastSuccess.Valid {
			t := lastSuccess.Time
			h.LastSuccessAt = &t
		}
		if lastFailure.Valid {
			t := lastFailure.Time
			h.LastFailureAt = &t
		}
		out = append(out, h)
	}
	return out, rows.Err()
}
