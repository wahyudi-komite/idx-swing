-- Widen exit_reason to accommodate descriptive exit codes such as invalidated_suspended_or_incomplete (35 chars).
ALTER TABLE idx_backtest_trades
    MODIFY COLUMN exit_reason VARCHAR(64) NOT NULL;
