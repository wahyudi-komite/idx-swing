CREATE TABLE IF NOT EXISTS idx_instruments (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    symbol VARCHAR(16) NOT NULL,
    company_name VARCHAR(255) NULL,
    exchange_code VARCHAR(16) NOT NULL DEFAULT 'IDX',
    asset_class VARCHAR(32) NOT NULL DEFAULT 'equity',
    listing_status VARCHAR(32) NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    source_provider VARCHAR(32) NOT NULL,
    source_symbol_id VARCHAR(64) NULL,
    last_synced_at DATETIME NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_idx_instruments_symbol (symbol),
    KEY idx_instruments_active (is_active, symbol)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS idx_ohlcv_daily (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    instrument_id BIGINT UNSIGNED NOT NULL,
    trading_date DATE NOT NULL,
    open_price DECIMAL(18,4) NOT NULL,
    high_price DECIMAL(18,4) NOT NULL,
    low_price DECIMAL(18,4) NOT NULL,
    close_price DECIMAL(18,4) NOT NULL,
    volume BIGINT UNSIGNED NOT NULL,
    value_traded DECIMAL(22,2) NULL,
    adjustment_type VARCHAR(16) NOT NULL DEFAULT 'raw',
    provider VARCHAR(32) NOT NULL,
    source_timestamp DATETIME NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT fk_ohlcv_instrument FOREIGN KEY (instrument_id) REFERENCES idx_instruments(id),
    UNIQUE KEY uk_ohlcv_provider_series (instrument_id, trading_date, provider, adjustment_type),
    KEY idx_ohlcv_date (trading_date),
    KEY idx_ohlcv_symbol_date (instrument_id, trading_date)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS idx_data_sync_logs (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    provider VARCHAR(32) NOT NULL,
    sync_type VARCHAR(32) NOT NULL,
    started_at DATETIME NOT NULL,
    finished_at DATETIME NULL,
    status VARCHAR(20) NOT NULL,
    records_read INT UNSIGNED NOT NULL DEFAULT 0,
    records_inserted INT UNSIGNED NOT NULL DEFAULT 0,
    records_updated INT UNSIGNED NOT NULL DEFAULT 0,
    error_message TEXT NULL,
    metadata JSON NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    KEY idx_sync_provider_started (provider, started_at),
    KEY idx_sync_status (status, started_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS idx_provider_health (
    provider VARCHAR(32) NOT NULL PRIMARY KEY,
    last_success_at DATETIME NULL,
    last_failure_at DATETIME NULL,
    last_status VARCHAR(20) NOT NULL DEFAULT 'unknown',
    consecutive_failures INT UNSIGNED NOT NULL DEFAULT 0,
    last_error TEXT NULL,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
