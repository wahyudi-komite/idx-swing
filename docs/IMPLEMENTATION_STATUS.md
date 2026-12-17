# Implementation Status

Last updated: 2026-12-17  
Status: **Phases 1–5 Complete (Software Implementation, Unit Tests, Hardening, CI & Static Builds)**; awaiting external credentials/live provider fixtures for production ingestion & live VPS deployment.  
Repository path (VPS): `/home/wahyudi/.gemini/antigravity-cli/scratch/idx-swing`

## 1. Baseline Repository Audit (Before Changes)

Audited at commit `494a952`.
- Fixed duplicate `DailyBar` declaration in `backend/internal/marketdata` (`provider.go` & `validate.go`).
- Fixed `gofmt` formatting and generated `backend/go.sum`.
- Installed Go `1.23.6` locally in `/home/wahyudi/.local/go` (non-root) without modifying system packages or disrupting existing services on ports `3100` and `3306`.

## 2. Completed Milestones

### Phase 1 — Data Foundation
- `internal/config`: env + optional `.env` loader, loopback default `127.0.0.1:3100`, `Asia/Jakarta` timezone, pool settings, Telegram/admin config, secret redaction.
- `internal/decimal`: 4-decimal exact fixed-point arithmetic (`DECIMAL(18,4)`) + BEI/IDX tick-size schedule.
- `internal/database` + `backend/migrations/001..004`: embedded idempotent SQL migration runner tracked via `schema_migrations`, plus `MYSQL_TEST_DSN` live MySQL integration test suite.
- `internal/marketdata`: strict OHLCV validation (including `is_no_trade` sessions), ticker normalization, rate-limited/retry `ResilientClient` with `Retry-After` and secret redaction, and contract-guarded `datacedar` & `apicoid` adapters.
- `internal/instruments`, `internal/ohlcv`, `internal/sync`, `internal/health`: idempotent upserts, raw-vs-adjusted separation, resumable sync, provider health/sync logs, `/api/health` and `/api/v1/data-health`.

### Phase 2 — Scanner Engine
- `internal/calendar`: IDX trading-session calendar (weekends + `idx_trading_calendar` holidays, 16:30 WIB close buffer).
- `internal/indicators`: strictly point-in-time MA5/MA20/MA50, Wilder RSI(14), RVOL, outlier-capped up/down volume accumulation, pullback contraction, ATR/compression, 20d S/R, higher-low & persistent-downtrend detection, provider-supplied median traded value, and chart overlay series.
- `internal/scanner`: all 8 hard filters with audit rejection codes, deterministic 0–100 weighted scorer (Trend 25 / Accumulation 25 / Momentum 15 / Breakout 20 / Liquidity 15), top-4 cap without relaxing filters, versioned strategy configs (`idx_strategy_configs`), scan persistence (`idx_scan_runs`, `idx_scan_results`), and signal lifecycle (`idx_signals`).
- Documented in `docs/STRATEGY_INDICATORS.md`.

### Phase 3 — Dashboard and Notifications
- `internal/notify`: server-side Telegram Bot API client (`idx_notification_logs` deduplication, completed-scan & qualifying-score gating, operational alerts, best-effort isolation, token redaction).
- `internal/api`: full REST API serving Dashboard, Daily Scanner, Candidate Detail, Signals, Backtests (async background execution + CSV export), Data Health, and secret-free Settings.
- `frontend/`: responsive 6-page Svelte 5 + TypeScript + **Lightweight Charts v5** web dashboard (Dashboard, Daily Scanner, Candidate Detail with candlesticks + volume + MA5/20/50 + RSI14 + S/R lines, Backtest with equity curve + walk-forward + CSV export, Data Health, Settings).

### Phase 4 — Backtesting and Validation
- `internal/backtest`: reuses live `scanner.EvaluateUniverse`, enforces next-session open entry (no look-ahead), same-candle SL-before-TP, conservative opening gap-down fills, configurable brokerage fees & slippage, suspension/no-trade safety, all PRD Section 5.2 metrics (win rate, TP1/TP2/SL/expiry, avg/median net return, profit factor, expectancy, max drawdown, MAE/MFE, holding sessions, breakdowns by year/regime/score band/ticker), chronological 60/20/20 walk-forward validation, data/survivorship disclosures, MySQL persistence, and RFC 4180 CSV export.

### Phase 5 — Production Hardening
- `internal/api/middleware.go`: constant-time `AdminAuth` guard (disabled in production if token unset), bounded per-IP rate limiter, 1 MiB body limit, security headers.
- `deployments/nginx/idx-swing.conf`: security headers, gzip, immutable asset cache, loopback proxy timeouts.
- `deployments/systemd/idx-swing-{sync,scan}.{service,timer}`: non-root sandboxed units for API, daily sync (17:00 WIB), and daily scan+notify (17:30 WIB).
- `scripts/backup-db.sh` & `scripts/restore-db.sh`: non-destructive gzipped MySQL backup/restore using `MYSQL_PWD`.
- `.github/workflows/ci.yml`: Go format/vet/race tests/Linux build + live MySQL 8 service container integration test + Svelte typecheck/static build.
- `docs/SECURITY_REVIEW.md` & `docs/DEPLOYMENT_RUNBOOK.md`.

## 3. Exact Verification Commands & Actual Results

All verified locally on the VPS (with `PATH="/home/wahyudi/.local/go/bin:$PATH"`):
- `cd backend && test -z "$(gofmt -l .)"` -> **PASSED**
- `cd backend && go vet ./...` -> **PASSED** (0 issues)
- `cd backend && go test -race -cover ./...` -> **PASSED** (all 10 test packages pass with `-race`, zero data races; `TestMySQLMigrationsAndIdempotency` skips cleanly when `MYSQL_TEST_DSN` is unset)
- `cd backend && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o bin/idx-scanner ./cmd/scanner` -> **PASSED** (static Linux binary ~11 MB)
- Binary smoke tests (`APP_HOST=127.0.0.1 APP_PORT=13100`): verified `/api/health`, `/api/v1/data-health`, `/api/v1/dashboard`, `/api/v1/settings` (zero secret leakage), admin auth enforcement, and unverified provider sync guard.
- `cd frontend && npm run check` -> **PASSED** (`svelte-check`: 0 errors, 0 warnings)
- `cd frontend && npm run build` -> **PASSED** (`vite build` -> static `frontend/dist/` including Lightweight Charts v5, no Node runtime needed in prod)

## 4. Remaining External Blockers (Evidence-Based — Cannot Fabricate)

Per PRD Section 14 Rules 4, 5, and 8, the following items require explicit user input/credentials before live market ingestion or VPS production cutover:

1. **Market Data Provider API Keys & Verified Live Response Contracts**:
   - **`DATACEDAR_API_KEY`** + official v3 IDX endpoint documentation (public web search did not expose authoritative v3 IDX JSON schemas for `api.datacedar.com`), and/or
   - **`APICOID_API_KEY`** (`https://use.api.co.id`, header `x-api-co-id`, `/idx/v2/...` confirmed; requires live authenticated response capture to lock down exact instrument & daily OHLCV JSON fields as fixture tests).
2. **MySQL 8 `idx_scanner` Database Credentials**:
   - Needed to execute `idx-scanner migrate`, run `MYSQL_TEST_DSN=... go test ./internal/database/...` live on this VPS, and verify `200 OK` connected responses without touching unrelated VPS databases.
3. **Optional Telegram Bot Credentials (`TELEGRAM_BOT_TOKEN`, `TELEGRAM_CHAT_ID`)**:
   - Needed to test live Telegram delivery (adapter is fully implemented and unit-tested against mock Bot API).
4. **VPS Production Cutover Approval**:
   - Confirm non-conflicting `APP_PORT` (port `3100` is currently in use on this VPS), Nginx domain/TLS target, and `ADMIN_API_TOKEN` before installing files under `/opt/idx-swing`, `/etc/idx-swing`, `/etc/systemd/system`, `/etc/nginx`, and `/var/www/idx-swing`.

## 5. Next Concrete Action
Provide `DATACEDAR_API_KEY` (or `APICOID_API_KEY`) and MySQL `idx_scanner` credentials so we can capture sanitized live provider fixtures, enable the verified live adapter(s), run live `migrate` + `sync` + `scan` + `backtest`, and complete VPS cutover.
