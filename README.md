# IDX Penny Stock Swing Scanner

Early-accumulation swing scanner for IDX equities priced Rp50–250, targeting a 10–15% move over up to 15 trading sessions. This is a research and screening tool, not an automated trading system or a return guarantee.

## Approved stack
- Backend: Go + Chi, compiled single static binary (`idx-scanner`)
- Frontend: Svelte 5 + Vite + TypeScript + Lightweight Charts v5
- Database: MySQL 8
- VPS deployment: systemd + Nginx (no Docker, no Node.js runtime on production)
- Timezone: Asia/Jakarta
- Market data: DataCedar primary; API.co.id fallback after response-contract verification
- Notifications: Telegram Bot API (server-side, deduplicated)

## Implemented Phases
- **Phase 1 — Data Foundation**: Go API & CLI, embedded MySQL migrations (`001`–`004`), decimal-safe arithmetic + IDX tick sizes, resilient rate-limited HTTP client, contract-guarded provider adapters, idempotent instrument & OHLCV sync, health/data-health endpoints.
- **Phase 2 — Scanner Engine**: IDX trading calendar, strictly point-in-time indicators (MA5/20/50, Wilder RSI14, RVOL, outlier-capped accumulation, ATR compression, higher-low/downtrend), 8 hard eligibility filters with rejection audit codes, deterministic 0–100 weighted scorer (max 4 candidates), versioned strategy configs, and signal lifecycle tracking.
- **Phase 3 — Dashboard & Notifications**: 6-page responsive Svelte 5 UI with Lightweight Charts candlesticks/volume/MA/RSI & equity curve, plus deduplicated server-side Telegram daily summaries & operational alerts.
- **Phase 4 — Backtesting & Validation**: Conservative next-session open execution, same-candle SL-before-TP, gap-down fills, brokerage fees & slippage, suspension safety, full performance metrics, 60/20/20 walk-forward validation, coverage/survivorship disclosures, and CSV export.
- **Phase 5 — Production Hardening**: Admin token auth guard, per-IP rate limiter, security headers, hardened Nginx & systemd units, MySQL backup/restore scripts, GitHub Actions CI with MySQL 8 integration tests, security review, and deployment runbook.

## CLI commands
```bash
idx-scanner version
idx-scanner migrate
idx-scanner serve
idx-scanner sync --type=all --provider=datacedar --adjustment=raw
idx-scanner scan --date=2026-12-17 --notify=true
idx-scanner backtest --from=2025-01-02 --to=2026-12-16 --walk-forward=true --csv=trades.csv
```

## Local development & verification
Requirements: Go 1.23+, Node.js 20+ (development/build only), MySQL 8.

1. Copy `.env.example` to `.env` and configure credentials (pick a free `APP_PORT` if `3100` is occupied).
2. Create database `idx_scanner` (see [Deployment Runbook](docs/DEPLOYMENT_RUNBOOK.md)).
3. Backend:
   ```bash
   cd backend
   gofmt -l .
   go vet ./...
   go test -race -cover ./...
   CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o bin/idx-scanner ./cmd/scanner
   ./bin/idx-scanner migrate
   ./bin/idx-scanner serve
   ```
4. Frontend:
   ```bash
   cd frontend
   npm ci
   npm run check
   npm run build
   ```
5. Live MySQL integration test (optional, runs automatically in CI):
   ```bash
   cd backend
   MYSQL_TEST_DSN="idx_scanner_app:PASS@tcp(127.0.0.1:3306)/idx_scanner?parseTime=true&charset=utf8mb4&collation=utf8mb4_unicode_ci" \
     go test -v -run TestMySQLMigrationsAndIdempotency ./internal/database/...
   ```

## Project documentation
- [Product Requirements Document (PRD)](docs/PRD.md)
- [Implementation Status](docs/IMPLEMENTATION_STATUS.md) — completed milestones, exact test results, and remaining external blockers.
- [Architecture](docs/ARCHITECTURE.md)
- [Strategy Indicators, Scoring & Backtest Spec](docs/STRATEGY_INDICATORS.md)
- [Phase 1 Acceptance Checklist](docs/PHASE1_ACCEPTANCE.md)
- [Security Review](docs/SECURITY_REVIEW.md)
- [Deployment & Operations Runbook](docs/DEPLOYMENT_RUNBOOK.md)
