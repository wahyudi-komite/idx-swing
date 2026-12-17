# Phase 1 Acceptance Criteria

- [x] Go service compiles into a Linux binary (`backend/bin/idx-scanner`, static `CGO_ENABLED=0`).
- [x] Health endpoint reports API and MySQL status accurately (unit-tested for both `200 OK` connected and `503 Service Unavailable` degraded; binary smoke-tested in degraded mode; live MySQL `200 OK` pending `idx_scanner` DB credentials).
- [ ] MySQL migrations apply cleanly on an empty database (idempotent embedded runner `idx-scanner migrate` implemented and SQL parsing tested; live MySQL execution blocked on `idx_scanner` DB credentials).
- [x] Instrument sync is idempotent (implemented with `ON DUPLICATE KEY UPDATE` and verified via `internal/sync` unit tests; live MySQL verification pending DB credentials).
- [x] Daily OHLCV sync is idempotent (implemented with `ON DUPLICATE KEY UPDATE` + resumable ranges and verified via `internal/sync` unit tests; live MySQL verification pending DB credentials).
- [x] Raw and adjusted price series remain separate (enforced by unique key `(instrument_id, trading_date, provider, adjustment_type)`, adjustment mismatch rejection in sync service, and unit tests).
- [x] OHLCV validation rejects malformed candles (verified by 11 malformed/edge cases in `internal/marketdata/validate_test.go`, including explicit `is_no_trade` modeling).
- [x] Provider pagination and rate limits are respected (`ResilientClient` rate limiting, `Retry-After` honoring, and transient-only backoff verified in `httpclient_test.go`; live pagination pending verified provider contract).
- [x] API.co.id adapter is enabled only after live response schema verification (explicitly guarded via `ErrProviderContractUnverified` and tested in `providers_test.go`).
- [x] Provider errors and sync metrics are persisted without leaking API keys (redaction verified in `config_test.go`, `httpclient_test.go`, and `service_test.go`).
- [ ] Svelte production build is served by Nginx (production static build verified in `frontend/dist/`; Nginx deployment awaits VPS port/domain confirmation so existing apps are not disrupted).
- [x] No Node.js runtime or `node_modules` is required on the production VPS (`frontend/dist/` is pure static HTML/CSS/JS; `docs/DEPLOYMENT_RUNBOOK.md` documents static deployment).
