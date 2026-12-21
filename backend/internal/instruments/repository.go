package instruments

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/wahyudi-komite/idx-swing/backend/internal/marketdata"
)

// Record represents a persisted row in idx_instruments.
type Record struct {
	ID              uint64     `json:"id"`
	Symbol          string     `json:"symbol"`
	CompanyName     string     `json:"company_name"`
	ExchangeCode    string     `json:"exchange_code"`
	AssetClass      string     `json:"asset_class"`
	ListingStatus   string     `json:"listing_status"`
	SpecialNotation string     `json:"special_notation"`
	IsActive        bool       `json:"is_active"`
	SourceProvider  string     `json:"source_provider"`
	SourceSymbolID  string     `json:"source_symbol_id"`
	LastSyncedAt    *time.Time `json:"last_synced_at"`
}

// Stats summarizes instrument master health.
type Stats struct {
	Total        int64      `json:"total"`
	Active       int64      `json:"active"`
	Inactive     int64      `json:"inactive"`
	LastSyncedAt *time.Time `json:"last_synced_at"`
}

// UpsertResult reports counts produced by an idempotent batch upsert.
type UpsertResult struct {
	Inserted int
	Updated  int
}

// ListFilter configures paginated instrument queries.
type ListFilter struct {
	ExactSymbol string
	Query       string
	ActiveOnly  bool
	Limit       int
	Offset      int
}

// Repository defines persistence operations for idx_instruments.
type Repository interface {
	UpsertBatch(ctx context.Context, items []marketdata.Instrument, syncedAt time.Time) (UpsertResult, error)
	GetIDMap(ctx context.Context, symbols []string) (map[string]uint64, error)
	List(ctx context.Context, filter ListFilter) ([]Record, int64, error)
	Stats(ctx context.Context) (Stats, error)
}

// MySQLRepository implements Repository backed by MySQL 8.
type MySQLRepository struct {
	db *sql.DB
}

func NewMySQLRepository(db *sql.DB) *MySQLRepository {
	return &MySQLRepository{db: db}
}

// UpsertBatch idempotently inserts or updates instruments without ever deleting historical rows.
func (r *MySQLRepository) UpsertBatch(ctx context.Context, items []marketdata.Instrument, syncedAt time.Time) (UpsertResult, error) {
	if len(items) == 0 {
		return UpsertResult{}, nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return UpsertResult{}, fmt.Errorf("begin instrument upsert tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.PrepareContext(ctx, `
INSERT INTO idx_instruments (
    symbol, company_name, exchange_code, asset_class,
    listing_status, special_notation, is_active,
    source_provider, source_symbol_id, last_synced_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
    company_name = COALESCE(NULLIF(VALUES(company_name), ''), company_name),
    exchange_code = VALUES(exchange_code),
    asset_class = VALUES(asset_class),
    listing_status = VALUES(listing_status),
    special_notation = VALUES(special_notation),
    is_active = VALUES(is_active),
    source_provider = VALUES(source_provider),
    source_symbol_id = COALESCE(NULLIF(VALUES(source_symbol_id), ''), source_symbol_id),
    last_synced_at = VALUES(last_synced_at)
`)
	if err != nil {
		return UpsertResult{}, fmt.Errorf("prepare instrument upsert: %w", err)
	}
	defer stmt.Close()

	var res UpsertResult
	for _, item := range items {
		symbol, err := marketdata.NormalizeSymbol(item.Symbol)
		if err != nil {
			return res, err
		}
		execRes, err := stmt.ExecContext(ctx,
			symbol,
			nullableString(item.CompanyName),
			item.ExchangeCode,
			item.AssetClass,
			nullableString(item.ListingStatus),
			nullableString(item.SpecialNotation),
			item.IsActive,
			item.SourceProvider,
			nullableString(item.SourceID),
			syncedAt.UTC(),
		)
		if err != nil {
			return res, fmt.Errorf("upsert instrument %s: %w", symbol, err)
		}
		// MySQL RowsAffected returns 1 for insert, 2 for update, 0 if unchanged.
		affected, _ := execRes.RowsAffected()
		if affected == 1 {
			res.Inserted++
		} else if affected >= 2 {
			res.Updated++
		}
	}

	if err := tx.Commit(); err != nil {
		return res, fmt.Errorf("commit instrument upsert: %w", err)
	}
	return res, nil
}

// GetIDMap resolves normalized ticker symbols to their primary keys.
func (r *MySQLRepository) GetIDMap(ctx context.Context, symbols []string) (map[string]uint64, error) {
	out := make(map[string]uint64)
	if len(symbols) == 0 {
		rows, err := r.db.QueryContext(ctx, `SELECT id, symbol FROM idx_instruments WHERE is_active = TRUE ORDER BY symbol`)
		if err != nil {
			return nil, fmt.Errorf("query active instruments: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var id uint64
			var sym string
			if err := rows.Scan(&id, &sym); err != nil {
				return nil, err
			}
			out[sym] = id
		}
		return out, rows.Err()
	}

	placeholders := make([]string, len(symbols))
	args := make([]any, len(symbols))
	for i, s := range symbols {
		placeholders[i] = "?"
		args[i] = strings.ToUpper(strings.TrimSpace(s))
	}

	query := fmt.Sprintf(`SELECT id, symbol FROM idx_instruments WHERE symbol IN (%s)`, strings.Join(placeholders, ","))
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query instrument ids: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id uint64
		var sym string
		if err := rows.Scan(&id, &sym); err != nil {
			return nil, err
		}
		out[sym] = id
	}
	return out, rows.Err()
}

// List returns paginated instrument records matching filter.
func (r *MySQLRepository) List(ctx context.Context, filter ListFilter) ([]Record, int64, error) {
	limit := filter.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	var where []string
	var args []any
	if filter.ActiveOnly {
		where = append(where, "is_active = TRUE")
	}
	if sym := strings.ToUpper(strings.TrimSpace(filter.ExactSymbol)); sym != "" {
		where = append(where, "symbol = ?")
		args = append(args, sym)
	}
	if q := strings.TrimSpace(filter.Query); q != "" {
		like := "%" + q + "%"
		where = append(where, "(symbol LIKE ? OR company_name LIKE ?)")
		args = append(args, like, like)
	}

	whereSQL := ""
	if len(where) > 0 {
		whereSQL = " WHERE " + strings.Join(where, " AND ")
	}

	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM idx_instruments"+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count instruments: %w", err)
	}

	querySQL := `
SELECT id, symbol, COALESCE(company_name, ''), exchange_code, asset_class,
       COALESCE(listing_status, ''), COALESCE(special_notation, ''),
       is_active, source_provider, COALESCE(source_symbol_id, ''), last_synced_at
FROM idx_instruments` + whereSQL + ` ORDER BY symbol ASC LIMIT ? OFFSET ?`

	queryArgs := append(append([]any{}, args...), limit, offset)
	rows, err := r.db.QueryContext(ctx, querySQL, queryArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list instruments: %w", err)
	}
	defer rows.Close()

	records := make([]Record, 0)
	for rows.Next() {
		var rec Record
		var synced sql.NullTime
		if err := rows.Scan(
			&rec.ID, &rec.Symbol, &rec.CompanyName, &rec.ExchangeCode, &rec.AssetClass,
			&rec.ListingStatus, &rec.SpecialNotation, &rec.IsActive,
			&rec.SourceProvider, &rec.SourceSymbolID, &synced,
		); err != nil {
			return nil, 0, err
		}
		if synced.Valid {
			t := synced.Time
			rec.LastSyncedAt = &t
		}
		records = append(records, rec)
	}
	return records, total, rows.Err()
}

// Stats returns aggregate instrument counts and most recent sync timestamp.
func (r *MySQLRepository) Stats(ctx context.Context) (Stats, error) {
	var s Stats
	var lastSynced sql.NullTime
	err := r.db.QueryRowContext(ctx, `
SELECT
    COUNT(*) AS total,
    COALESCE(SUM(CASE WHEN is_active = TRUE THEN 1 ELSE 0 END), 0) AS active_cnt,
    COALESCE(SUM(CASE WHEN is_active = FALSE THEN 1 ELSE 0 END), 0) AS inactive_cnt,
    MAX(last_synced_at) AS last_synced_at
FROM idx_instruments
`).Scan(&s.Total, &s.Active, &s.Inactive, &lastSynced)
	if err != nil {
		return Stats{}, fmt.Errorf("query instrument stats: %w", err)
	}
	if lastSynced.Valid {
		t := lastSynced.Time
		s.LastSyncedAt = &t
	}
	return s, nil
}

func nullableString(s string) sql.NullString {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: trimmed, Valid: true}
}
