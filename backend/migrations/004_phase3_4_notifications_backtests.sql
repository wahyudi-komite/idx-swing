-- Phase 3 & Phase 4: Telegram Notification Deduplication Logs and Backtesting Persistence

CREATE TABLE IF NOT EXISTS idx_notification_logs (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    channel VARCHAR(32) NOT NULL DEFAULT 'telegram',
    notification_type VARCHAR(32) NOT NULL,
    dedup_key VARCHAR(128) NOT NULL,
    status VARCHAR(20) NOT NULL,
    message_preview VARCHAR(255) NULL,
    error_message TEXT NULL,
    sent_at DATETIME NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uk_notification_dedup (notification_type, dedup_key),
    KEY idx_notification_status (status, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS idx_backtest_runs (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(128) NOT NULL,
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    provider VARCHAR(32) NOT NULL,
    adjustment_type VARCHAR(16) NOT NULL DEFAULT 'raw',
    strategy_config_id BIGINT UNSIGNED NOT NULL,
    cost_config_json JSON NOT NULL,
    status VARCHAR(20) NOT NULL,
    summary_json JSON NULL,
    walk_forward_json JSON NULL,
    equity_curve_json JSON NULL,
    coverage_disclosure_json JSON NULL,
    started_at DATETIME NOT NULL,
    finished_at DATETIME NULL,
    error_message TEXT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_backtest_config FOREIGN KEY (strategy_config_id) REFERENCES idx_strategy_configs(id),
    KEY idx_backtest_status_created (status, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS idx_backtest_trades (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    backtest_run_id BIGINT UNSIGNED NOT NULL,
    symbol VARCHAR(16) NOT NULL,
    signal_date DATE NOT NULL,
    entry_date DATE NULL,
    exit_date DATE NULL,
    entry_price DECIMAL(18,4) NULL,
    exit_price DECIMAL(18,4) NULL,
    stop_loss_price DECIMAL(18,4) NULL,
    tp1_price DECIMAL(18,4) NULL,
    tp2_price DECIMAL(18,4) NULL,
    status VARCHAR(32) NOT NULL,
    exit_reason VARCHAR(32) NOT NULL,
    holding_sessions INT UNSIGNED NOT NULL DEFAULT 0,
    gross_return_pct DECIMAL(8,4) NOT NULL DEFAULT 0.0000,
    net_return_pct DECIMAL(8,4) NOT NULL DEFAULT 0.0000,
    costs_pct DECIMAL(8,4) NOT NULL DEFAULT 0.0000,
    mae_pct DECIMAL(8,4) NOT NULL DEFAULT 0.0000,
    mfe_pct DECIMAL(8,4) NOT NULL DEFAULT 0.0000,
    score DECIMAL(6,2) NOT NULL DEFAULT 0.00,
    score_band VARCHAR(20) NOT NULL,
    fold_name VARCHAR(64) NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_backtest_trade_run FOREIGN KEY (backtest_run_id) REFERENCES idx_backtest_runs(id),
    KEY idx_backtest_trades_run (backtest_run_id, signal_date),
    KEY idx_backtest_trades_symbol (symbol, signal_date)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
