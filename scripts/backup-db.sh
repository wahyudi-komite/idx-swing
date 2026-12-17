#!/usr/bin/env bash
set -euo pipefail

# Non-destructive MySQL 8 logical backup for idx_scanner.
# Reads DB credentials from ENV_FILE (default /etc/idx-swing/idx-swing.env)
# and passes password via MYSQL_PWD so secrets never appear in `ps` output.

ENV_FILE="${ENV_FILE:-/etc/idx-swing/idx-swing.env}"
BACKUP_DIR="${BACKUP_DIR:-/var/backups/idx-swing}"
RETENTION_DAYS="${RETENTION_DAYS:-14}"

if [[ -f "$ENV_FILE" ]]; then
  set -a
  # shellcheck disable=SC1090
  source "$ENV_FILE"
  set +a
fi

DB_HOST="${DB_HOST:-127.0.0.1}"
DB_PORT="${DB_PORT:-3306}"
DB_USER="${DB_USER:-idx_scanner_app}"
DB_NAME="${DB_NAME:-idx_scanner}"

mkdir -p "$BACKUP_DIR"
STAMP="$(date -u +%Y%m%d_%H%M%SZ)"
OUT_FILE="${BACKUP_DIR}/${DB_NAME}_${STAMP}.sql.gz"

export MYSQL_PWD="${DB_PASSWORD:-}"
mysqldump \
  --host="$DB_HOST" \
  --port="$DB_PORT" \
  --user="$DB_USER" \
  --single-transaction \
  --routines \
  --triggers \
  --set-gtid-purged=OFF \
  "$DB_NAME" | gzip -9 > "$OUT_FILE"
unset MYSQL_PWD

chmod 600 "$OUT_FILE"
echo "Backup written to $OUT_FILE ($(du -h "$OUT_FILE" | cut -f1))"

find "$BACKUP_DIR" -type f -name "${DB_NAME}_*.sql.gz" -mtime +"$RETENTION_DAYS" -delete
