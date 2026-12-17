# Phase 1 Acceptance Criteria

- [ ] Go service compiles into a Linux binary.
- [ ] Health endpoint reports API and MySQL status accurately.
- [ ] MySQL migrations apply cleanly on an empty database.
- [ ] Instrument sync is idempotent.
- [ ] Daily OHLCV sync is idempotent.
- [ ] Raw and adjusted price series remain separate.
- [ ] OHLCV validation rejects malformed candles.
- [ ] Provider pagination and rate limits are respected.
- [ ] API.co.id adapter is enabled only after live response schema verification.
- [ ] Provider errors and sync metrics are persisted without leaking API keys.
- [ ] Svelte production build is served by Nginx.
- [ ] No Node.js runtime or node_modules is required on the production VPS.
