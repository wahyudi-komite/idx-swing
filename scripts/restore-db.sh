#!/usr/bin/env bash
set -euo pipefail

# Restores a gzipped mysqldump archive into idx_scanner.
# Usage: ENV_FILE=/etc/idx-swing/idx-swing.env ./scripts/restore-db.sh /var/backups/idx-swing/idx_scanner_YYYYMMDD_HHMMSSZ.sql.gz

if [[ $# -ne 1 ]]; then
  echo "Usage: $0 <backup.sql.gz>" >&2
  exit 2
fi

ARCHIVE="$1"
if [[ ! -f "$ARCHIVE" ]]; then
  echo "Backup file not found: $ARCHIVE" >&2
  exit 1
fi

ENV_FILE="${ENV_FILE:-/etc/idx-swing/idx-swing.env}"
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

echo "Restoring $ARCHIVE into ${DB_NAME}@${DB_HOST}:${DB_PORT}..."
export MYSQL_PWD="${DB_PASSWORD:-}"
gzip -dc "$ARCHIVE" | mysql --host="$DB_HOST" --port="$DB_PORT" --user="$DB_USER" "$DB_NAME"
unset MYSQL_PWD
echo "Restore complete."
