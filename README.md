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
1. Go service bootstrap and health endpoint
2. MySQL schema and migrations
3. Provider adapters and instrument synchronization
4. Daily OHLCV ingestion, validation and idempotent upsert
5. Provider health and sync logs
6. Svelte data-health dashboard

## Local development
Requirements: Go 1.23+, Node.js 20+ (development/build only), MySQL 8.

1. Copy `.env.example` to `.env` and configure credentials.
2. Create database `idx_scanner` and apply SQL files in `backend/migrations`.
3. Backend:
   ```bash
   cd backend
   go mod tidy
   go run ./cmd/scanner serve
   ```
4. Frontend:
   ```bash
   cd frontend
   npm install
   npm run dev
   ```
5. Health check: `GET http://localhost:3100/api/health`.

## Data integrity rules
- Keep raw and adjusted OHLCV series separate.
- Persist provider and adjustment mode with each bar.
- Validate OHLC relationships before persistence.
- Make sync idempotent and respect provider rate limits.
- Never emit trading signals from stale, incomplete or mismatched market data.
- Keep API keys out of source control and frontend bundles.
- Apply the Rp50–250 price universe filter in scanner logic, not by deleting other instruments from the master.

## Status
Phase 1 bootstrap is being implemented. Provider endpoints and JSON response contracts must be tested against authenticated live responses before enabling production ingestion.

## Project documentation

- [Product Requirements Document (PRD)](docs/PRD.md) — full product scope, strategy rules, data requirements, architecture, milestones, acceptance criteria, and Antigravity implementation instructions.
- [Architecture](docs/ARCHITECTURE.md)
- [Phase 1 acceptance checklist](docs/PHASE1_ACCEPTANCE.md)
