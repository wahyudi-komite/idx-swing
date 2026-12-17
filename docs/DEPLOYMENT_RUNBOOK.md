# VPS Deployment & Operations Runbook

Target stack: Go single binary + Svelte 5 static assets + MySQL 8 + systemd + Nginx (no Docker, no Node.js runtime on production).

## 1. Standard Production Paths
- Binary: `/opt/idx-swing/bin/idx-scanner`
- Environment file: `/etc/idx-swing/idx-swing.env` (`chmod 600`, owned by `root:idxscanner`)
- Static frontend: `/var/www/idx-swing`
- Nginx site: `/etc/nginx/sites-available/idx-swing`
- systemd units:
  - `/etc/systemd/system/idx-swing.service` (API server)
  - `/etc/systemd/system/idx-swing-sync.service` + `idx-swing-sync.timer` (17:00 WIB market-data sync)
  - `/etc/systemd/system/idx-swing-scan.service` + `idx-swing-scan.timer` (17:30 WIB daily scan + Telegram)

> [!WARNING]
> Before deploying on a shared VPS, verify that `APP_PORT` (default `3100`) is not already used by another service (`ss -tlnp`). Never modify or stop unrelated services or databases.

## 2. Database Provisioning (MySQL 8)
```sql
CREATE DATABASE IF NOT EXISTS idx_scanner
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_unicode_ci;

CREATE USER IF NOT EXISTS 'idx_scanner_app'@'127.0.0.1'
  IDENTIFIED BY 'STRONG_RANDOM_PASSWORD';

GRANT SELECT, INSERT, UPDATE, DELETE, CREATE, ALTER, INDEX, REFERENCES
  ON idx_scanner.* TO 'idx_scanner_app'@'127.0.0.1';
FLUSH PRIVILEGES;
```

## 3. Build Production Artifacts
Backend (static Linux binary):
```bash
cd backend
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o bin/idx-scanner ./cmd/scanner
```

Frontend (pure static bundle; Node.js only needed at build time):
```bash
cd frontend
npm ci
npm run check
npm run build
# Output: frontend/dist/
```

## 4. Deploy & Migrate
1. Create system user and directories:
   ```bash
   sudo useradd --system --no-create-home --shell /usr/sbin/nologin idxscanner || true
   sudo mkdir -p /opt/idx-swing/bin /etc/idx-swing /var/www/idx-swing /var/backups/idx-swing
   ```
2. Install binary and static frontend:
   ```bash
   sudo install -m 0755 backend/bin/idx-scanner /opt/idx-swing/bin/idx-scanner
   sudo rsync -a --delete frontend/dist/ /var/www/idx-swing/
   ```
3. Configure `/etc/idx-swing/idx-swing.env` from `.env.example` (set `APP_ENV=production`, `ADMIN_API_TOKEN`, `DB_PASSWORD`, verified provider key, and optional `TELEGRAM_BOT_TOKEN` + `TELEGRAM_CHAT_ID`).
4. Back up existing database, then apply additive migrations (`001`–`004`):
   ```bash
   sudo ENV_FILE=/etc/idx-swing/idx-swing.env ./scripts/backup-db.sh
   sudo -u idxscanner ENV_FILE=/etc/idx-swing/idx-swing.env /opt/idx-swing/bin/idx-scanner migrate
   ```
5. Install systemd units from `deployments/systemd/` and Nginx config from `deployments/nginx/idx-swing.conf`:
   ```bash
   sudo systemctl daemon-reload
   sudo systemctl enable --now idx-swing.service
   sudo nginx -t && sudo systemctl reload nginx
   ```

## 5. Production Smoke Test
```bash
curl -i http://127.0.0.1:3100/api/health
curl -i http://127.0.0.1:3100/api/v1/data-health
curl -i http://127.0.0.1:3100/api/v1/settings
```
Verify:
- `/api/health` returns `200 OK` with `"status":"ok"` and `"database":"connected"`.
- `/api/v1/settings` returns `200 OK` without exposing any secret values.
- Static Svelte UI loads cleanly over HTTPS via Nginx.

## 6. Controlled Manual Sync & Scan (Only After Provider Verification)
Do **not** enable scheduled timers until live provider schemas are verified and tested:
```bash
sudo -u idxscanner ENV_FILE=/etc/idx-swing/idx-swing.env \
  /opt/idx-swing/bin/idx-scanner sync --type=instruments --provider=datacedar

sudo -u idxscanner ENV_FILE=/etc/idx-swing/idx-swing.env \
  /opt/idx-swing/bin/idx-scanner sync --type=ohlcv --provider=datacedar --adjustment=raw --from=2024-01-02

sudo -u idxscanner ENV_FILE=/etc/idx-swing/idx-swing.env \
  /opt/idx-swing/bin/idx-scanner scan --notify=true
```
After confirming sync logs, provider health, and Telegram delivery, enable timers:
```bash
sudo systemctl enable --now idx-swing-sync.timer idx-swing-scan.timer
```

## 7. Backup, Restore & Rollback
- Automated daily backup: run `scripts/backup-db.sh` via cron/systemd timer (gzipped, `chmod 600`, 14-day retention).
- Restore: `ENV_FILE=/etc/idx-swing/idx-swing.env ./scripts/restore-db.sh <archive.sql.gz>`.
- Application rollback: restore previous `/opt/idx-swing/bin/idx-scanner` and `/var/www/idx-swing/`, then `sudo systemctl restart idx-swing.service`. Migrations are strictly additive so previous binaries continue functioning safely.
