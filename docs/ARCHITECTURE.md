# Technical Architecture

## Runtime
One Go codebase compiled into a single static Linux binary (`idx-scanner`) supporting six CLI commands:
- `idx-scanner serve`: hardened Chi HTTP API (bound to `127.0.0.1` loopback behind Nginx)
- `idx-scanner migrate`: applies embedded SQL migrations (`001`–`004`) idempotently via `schema_migrations`
- `idx-scanner sync`: market-data synchronization worker (`--type`, `--provider`, `--adjustment`, `--from`, `--to`, `--symbols`, `--resume`)
- `idx-scanner scan`: daily scanner engine (`--date`, `--provider`, `--adjustment`, `--notify`)
- `idx-scanner backtest`: historical & walk-forward backtest runner (`--from`, `--to`, `--provider`, `--adjustment`, `--walk-forward`, `--csv`)
- `idx-scanner version`: prints version and stack metadata

API, sync, and scan workers share configuration, exact decimal math, calendar, indicators, scanner engine, backtest simulator, and MySQL repositories, managed by separate systemd units.

## Request flow
Browser -> Nginx -> Svelte 5 static assets (`/var/www/idx-swing`)
Browser -> Nginx `/api` -> Go API (`127.0.0.1:<APP_PORT>`) -> MySQL 8 (`idx_scanner`)

## Backend modules (`backend/internal/`)
- `config`: env + optional `.env` loader, `Asia/Jakarta` timezone, pool sizing, Telegram/admin config, secret redaction
- `decimal`: exact 4-decimal fixed-point arithmetic (`DECIMAL(18,4)`) and BEI/IDX tick-size helpers
- `database`: bounded MySQL connection pool, embedded migration runner (`backend/migrations`), and `MYSQL_TEST_DSN` integration tests
- `calendar`: IDX trading-session calendar (weekends + `idx_trading_calendar` holidays, 16:30 WIB close buffer)
- `marketdata`: normalized `Instrument`, `DailyBar`, `Provider` interfaces, strict OHLCV validation (`is_no_trade` modeling), resilient rate-limited HTTP client, and contract-guarded provider adapters (`datacedar`, `apicoid`)
- `instruments` & `ohlcv`: idempotent MySQL repositories preserving history and strictly separating `(instrument_id, trading_date, provider, adjustment_type)` series
- `sync`: validated, batched, resumable sync orchestrator + `idx_data_sync_logs` and `idx_provider_health` persistence
- `indicators`: strictly point-in-time MA5/20/50, Wilder RSI(14), RVOL, outlier-capped accumulation, ATR/compression, S/R, higher-low/downtrend detection, and provider-only median traded value
- `scanner`: all 8 hard eligibility filters, deterministic 5-category weighted scorer (25/25/15/20/15 = 100, top-4 cap), versioned strategy configs, and signal lifecycle persistence
- `notify`: server-side Telegram Bot API client with DB-enforced deduplication (`idx_notification_logs`) and best-effort failure isolation
- `backtest`: conservative next-session trade simulator (same-candle SL-first, gap-down fills, fees+slippage, suspension safety), full metrics + equity curve + walk-forward splits + CSV export
- `health` & `api`: Chi router with rate limiting, admin token guard, security headers, background backtest queue, and complete REST endpoints for all 6 UI views

## Frontend (`frontend/`)
Svelte 5 + Vite + TypeScript + Lightweight Charts v5. Builds into pure static assets (`frontend/dist/`) served by Nginx; no Node.js runtime or `node_modules` is required on production VPS.

## Data source policy
DataCedar is primary; API.co.id is fallback only after live response schema, pagination, quota, and symbol mapping verification. Adapters refuse live execution until verified against real authenticated responses with sanitized fixtures. Never silently merge raw and adjusted series.
