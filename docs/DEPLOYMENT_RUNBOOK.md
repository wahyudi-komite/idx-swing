# VPS Deployment & Operations Runbook

Target stack: Go single binary + Svelte 5 static assets + MySQL 8 + systemd + Nginx (no Docker, no Node.js runtime on production).

## 1. Standard Production Paths
- Binary: `/opt/idx-swing/bin/idx-scanner`
- Environment file: `/etc/idx-swing/idx-swing.env` (`chmod 600`, owned by `root:idxscanner` or `idxscanner:idxscanner`)
- Static frontend: `/var/www/idx-swing`
- Nginx site: `/etc/nginx/sites-available/idx-swing`
- systemd units:
  - `/etc/systemd/system/idx-swing.service`
  - `/etc/systemd/system/idx-swing-sync.service`
  - `/etc/systemd/system/idx-swing-sync.timer`

> [!WARNING]
> Before deploying on a shared VPS, verify that `APP_PORT` (default `3100`) is not already used by another service (`ss -tlnp`). Never modify or stop unrelated services or databases.

## 2. Database Provisioning (MySQL 8)
Create a dedicated database and least-privilege user (adjust password):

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

## 3. Build Artifacts
Backend (Linux static binary):
```bash
cd backend
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o bin/idx-scanner ./cmd/scanner
```

Frontend (static bundle; Node.js only needed at build time):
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
   sudo mkdir -p /opt/idx-swing/bin /etc/idx-swing /var/www/idx-swing
   ```
2. Copy binary and static assets:
   ```bash
   sudo install -m 0755 backend/bin/idx-scanner /opt/idx-swing/bin/idx-scanner
   sudo rsync -a --delete frontend/dist/ /var/www/idx-swing/
   ```
3. Configure `/etc/idx-swing/idx-swing.env` based on `.env.example` (never commit secrets).
4. Back up database (for existing deployments), then apply backward-compatible migrations:
   ```bash
   mysqldump -h 127.0.0.1 -u idx_scanner_app -p idx_scanner > idx_scanner_backup_$(date +%Y%m%d_%H%M%S).sql
   sudo -u idxscanner ENV_FILE=/etc/idx-swing/idx-swing.env /opt/idx-swing/bin/idx-scanner migrate
   ```
5. Install systemd units and Nginx config from `deployments/`, validate Nginx (`sudo nginx -t`), and reload:
   ```bash
   sudo systemctl daemon-reload
   sudo systemctl enable --now idx-swing.service
   sudo nginx -t && sudo systemctl reload nginx
   ```

## 5. Smoke Test
```bash
curl -i http://127.0.0.1:3100/api/health
curl -i http://127.0.0.1:3100/api/v1/data-health
```
Verify:
- `/api/health` returns `200 OK` with `"status":"ok"` and `"database":"connected"`.
- `/api/v1/data-health` returns `200 OK` with accurate instrument, OHLCV, provider, and sync status.
- Static frontend loads cleanly via Nginx with no Node.js runtime running.

## 6. Controlled Manual Sync (Only After Provider Verification)
Do **not** enable `idx-swing-sync.timer` until DataCedar (and/or API.co.id) live contracts are verified:
```bash
sudo -u idxscanner ENV_FILE=/etc/idx-swing/idx-swing.env \
  /opt/idx-swing/bin/idx-scanner sync --type=instruments --provider=datacedar

sudo -u idxscanner ENV_FILE=/etc/idx-swing/idx-swing.env \
  /opt/idx-swing/bin/idx-scanner sync --type=ohlcv --provider=datacedar --adjustment=raw --from=2026-11-01
```
Inspect `idx_data_sync_logs` and `idx_provider_health` before enabling:
```bash
sudo systemctl enable --now idx-swing-sync.timer
```

## 7. Rollback
1. Restore previous `/opt/idx-swing/bin/idx-scanner` binary and `/var/www/idx-swing/` directory.
2. Restart `idx-swing.service` (`sudo systemctl restart idx-swing.service`).
3. Because migrations are additive and backward-compatible, previous binaries continue operating safely. If a schema rollback is ever required, restore from the pre-deployment `mysqldump` snapshot.
