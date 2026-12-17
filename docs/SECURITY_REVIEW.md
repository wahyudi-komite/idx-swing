# Security Review & Hardening Checklist (Phase 5)

## 1. Secret Management
- [x] `.gitignore` excludes `.env` and `.env.*` (except `.env.example`), binaries, `node_modules`, and `dist`.
- [x] API keys (`DATACEDAR_API_KEY`, `APICOID_API_KEY`), `TELEGRAM_BOT_TOKEN`, `TELEGRAM_CHAT_ID`, `DB_PASSWORD`, and `ADMIN_API_TOKEN` are kept strictly server-side in `/etc/idx-swing/idx-swing.env` (`chmod 600`).
- [x] Frontend bundle contains zero secrets; `GET /api/v1/settings` returns only boolean configuration flags (verified by `TestSettingsNeverLeaksSecretsAndAdminAuthEnforcesToken`).
- [x] `config.Config.Redact` and `ResilientClient` scrub configured secrets from HTTP errors, sync logs, provider health errors, and Telegram failure logs (verified by unit tests).
- [x] Backup/restore scripts (`scripts/backup-db.sh`, `scripts/restore-db.sh`) pass `DB_PASSWORD` via `MYSQL_PWD` rather than command-line flags so secrets do not appear in process lists.

## 2. Database & SQL Safety
- [x] All MySQL queries across `database`, `instruments`, `ohlcv`, `sync`, `scanner`, `notify`, and `backtest` use parameterized SQL placeholders (`?`).
- [x] Dedicated least-privilege MySQL user (`idx_scanner_app@127.0.0.1`) scoped exclusively to `idx_scanner.*` (documented in `docs/DEPLOYMENT_RUNBOOK.md`).
- [x] Migrations are additive, backward-compatible, embedded in the binary, and tracked in `schema_migrations`; no destructive auto-migrations exist.

## 3. Network, API & Host Hardening
- [x] Go HTTP server binds to loopback (`127.0.0.1:APP_PORT`) by default behind Nginx.
- [x] Request timeouts (`ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout`, Chi `Timeout(20s)`), 1 MiB max body size (`MaxBodyBytes`), and bounded per-IP rate limiting (`RateLimiter`) are enforced.
- [x] Mutating/administrative endpoints (`POST /api/v1/backtests`, `POST /api/v1/settings/strategy`) are protected by `AdminAuth` using constant-time token comparison and are disabled (`403 Forbidden`) in production when `ADMIN_API_TOKEN` is unset.
- [x] Defensive HTTP headers applied both at Go middleware and Nginx (`X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: strict-origin-when-cross-origin`).
- [x] systemd services run as unprivileged `idxscanner` user with `NoNewPrivileges=true`, `PrivateTmp=true`, `ProtectSystem=strict`, and `ProtectHome=true`.
- [x] No brokerage credentials are stored or accepted anywhere in the system.
- [x] No Node.js runtime or `node_modules` is deployed to production (Nginx serves static `frontend/dist/`).

## 4. Residual Operational Responsibilities (Before Going Live)
- Enable TLS/HTTPS at Nginx (Certbot / Cloudflare origin certificate) before exposing publicly.
- Set a strong random `ADMIN_API_TOKEN` in `/etc/idx-swing/idx-swing.env` before enabling `APP_ENV=production`.
- Restrict Nginx `/api/v1/backtests` and `/api/v1/settings/strategy` by IP allowlist or VPN if used solely by an individual researcher.
