# Technical Architecture

## Runtime
One Go codebase compiled into a single static binary (`idx-scanner`) with four CLI commands:
- `idx-scanner serve`: HTTP API (bound to `127.0.0.1` loopback behind Nginx)
- `idx-scanner migrate`: applies embedded SQL migrations idempotently via `schema_migrations`
- `idx-scanner sync`: market-data synchronization worker (`--type`, `--provider`, `--adjustment`, `--from`, `--to`, `--symbols`, `--resume`)
- `idx-scanner version`: prints version and stack metadata

The API and sync worker share configuration, decimal utilities, provider clients, validation, and MySQL repositories. They run as separate systemd units (`idx-swing.service` and `idx-swing-sync.service` + `idx-swing-sync.timer`).

## Request flow
Browser -> Nginx -> Svelte static assets (`/var/www/idx-swing`)
Browser -> Nginx `/api` -> Go API (`127.0.0.1:<APP_PORT>`) -> MySQL 8 (`idx_scanner`)

## Backend modules (`backend/internal/`)
- `config`: env + optional `.env` loading, `Asia/Jakarta` timezone, pool sizing, secret redaction
- `decimal`: exact 4-decimal fixed-point arithmetic (`DECIMAL(18,4)`) and IDX equity tick-size rules
- `database`: bounded MySQL connection pool and embedded SQL migration runner (`backend/migrations`)
- `marketdata`: normalized `Instrument`, `DailyBar`, `Provider` interfaces, strict OHLCV validation (`is_no_trade` support), resilient rate-limited/retry HTTP client
- `marketdata/providers/datacedar` & `apicoid`: provider adapters guarded until live authenticated response contracts are verified and fixture-tested
- `instruments`: idempotent MySQL repository (`idx_instruments`, never deletes historical instruments)
- `ohlcv`: idempotent MySQL repository (`idx_ohlcv_daily`, strict `(instrument_id, trading_date, provider, adjustment_type)` separation)
- `sync`: validated, batched, resumable sync orchestrator + `idx_data_sync_logs` and `idx_provider_health` persistence
- `health`: Chi HTTP router, security headers, timeouts, structured JSON logging, `/api/health`, `/api/v1/data-health`, `/api/v1/instruments`, `/api/v1/sync-logs`

## Frontend
Svelte 5 + Vite + TypeScript. Build output (`frontend/dist/`) is static and served by Nginx. Node.js is a development/CI build dependency only and is not required on the production VPS.

## Security baseline
- Bind Go API to loopback (`127.0.0.1`) behind Nginx.
- Use a dedicated MySQL application account with least privilege.
- Use parameterized SQL exclusively.
- Keep provider keys in server-side environment files (`/etc/idx-swing/idx-swing.env`) and redact secrets from logs and persisted errors.
- Run services as a non-root user (`idxscanner`) with systemd hardening (`NoNewPrivileges`, `ProtectSystem=strict`, `ProtectHome=true`).
- Apply request timeouts, body size limits (1 MiB), and security headers.

## Data source policy
DataCedar is primary; API.co.id is fallback only after live response schema, pagination, quota, and symbol mapping verification. Adapters refuse live execution until verified against real authenticated responses with sanitized fixtures. Never silently merge raw and adjusted series.
