# IDX Penny Stock Swing Scanner

Early-accumulation swing scanner for IDX equities priced Rp50–250, targeting a 10–15% move over up to 15 trading sessions. This is a research and screening tool, not an automated trading system or a return guarantee.

## Approved stack
- Backend: Go + Chi, compiled single binary
- Frontend: Svelte 5 + Vite + TypeScript
- Database: MySQL 8
- VPS deployment: systemd + Nginx
- Timezone: Asia/Jakarta
- Market data: DataCedar primary; API.co.id fallback after response-contract verification

## Phase 1 — Data Foundation
1. Go service bootstrap, config, decimal arithmetic, and health/data-health endpoints
2. MySQL schema and embedded idempotent migration runner (`idx-scanner migrate`)
3. Resilient provider HTTP client and guarded provider adapters (`datacedar`, `apicoid`)
4. Daily OHLCV ingestion, strict validation (`is_no_trade` support), and idempotent resumable upsert
5. Provider health, secret redaction, and sync audit logs
6. Svelte 5 data-health dashboard

## Local development
Requirements: Go 1.23+, Node.js 20+ (development/build only), MySQL 8.

1. Copy `.env.example` to `.env` and configure credentials (set a non-conflicting `APP_PORT` if `3100` is in use).
2. Create database `idx_scanner` (see [Deployment Runbook](docs/DEPLOYMENT_RUNBOOK.md)).
3. Run migrations and start backend:
   ```bash
   cd backend
   go run ./cmd/scanner migrate
   go run ./cmd/scanner serve
   ```
4. Frontend:
   ```bash
   cd frontend
   npm ci
   npm run check
   npm run dev
   ```
5. Verify API endpoints:
   - `GET http://127.0.0.1:3100/api/health`
   - `GET http://127.0.0.1:3100/api/v1/data-health`
   - `GET http://127.0.0.1:3100/api/v1/instruments`
   - `GET http://127.0.0.1:3100/api/v1/sync-logs`

## Build & test
Backend:
```bash
cd backend
gofmt -l .
go vet ./...
go test -race -v ./...
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o bin/idx-scanner ./cmd/scanner
```

Frontend:
```bash
cd frontend
npm ci
npm run check
npm run build
```

## Data integrity rules
- Keep raw and adjusted OHLCV series separate.
- Persist provider and adjustment mode with each bar.
- Validate OHLC relationships before persistence and model zero-volume no-trade sessions explicitly.
- Make sync idempotent, resumable, and compliant with provider rate limits (`Retry-After`).
- Never emit trading signals from stale, incomplete, or mismatched market data.
- Keep API keys out of source control, frontend bundles, logs, and persisted error messages.
- Apply the Rp50–250 price universe filter in scanner logic, not by deleting other instruments from the master.

## Status
Phase 1 foundation (backend modules, migrations, validation, sync engine, health/data-health API, Svelte 5 data-health dashboard, CI workflow, and deployment runbook) is implemented and unit-tested. Live provider ingestion awaits authenticated API keys and live response verification for DataCedar and/or API.co.id, plus MySQL `idx_scanner` credentials. See [Implementation Status](docs/IMPLEMENTATION_STATUS.md).

## Project documentation

- [Product Requirements Document (PRD)](docs/PRD.md) — full product scope, strategy rules, data requirements, architecture, milestones, acceptance criteria, and implementation instructions.
- [Implementation Status](docs/IMPLEMENTATION_STATUS.md) — baseline audit, completed work, exact test commands/results, blockers, and next actions.
- [Architecture](docs/ARCHITECTURE.md)
- [Phase 1 acceptance checklist](docs/PHASE1_ACCEPTANCE.md)
- [Deployment & operations runbook](docs/DEPLOYMENT_RUNBOOK.md)
