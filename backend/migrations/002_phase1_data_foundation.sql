-- Additive Phase 1 schema extensions (backward-compatible).
-- Applied once and tracked via schema_migrations.

ALTER TABLE idx_instruments
    ADD COLUMN special_notation VARCHAR(64) NULL AFTER listing_status;

ALTER TABLE idx_ohlcv_daily
    ADD COLUMN is_no_trade BOOLEAN NOT NULL DEFAULT FALSE AFTER value_traded;

CREATE TABLE IF NOT EXISTS idx_trading_calendar (
    trading_date DATE NOT NULL PRIMARY KEY,
    is_trading_day BOOLEAN NOT NULL DEFAULT TRUE,
    holiday_name VARCHAR(128) NULL,
    source VARCHAR(32) NOT NULL DEFAULT 'manual',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    KEY idx_calendar_trading_day (is_trading_day, trading_date)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
