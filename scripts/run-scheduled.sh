#!/usr/bin/env bash
set -euo pipefail

MODE="${1:-all}"
APP_DIR="/home/wahyudi/.gemini/antigravity-cli/scratch/idx-swing"
BIN="${APP_DIR}/backend/bin/idx-scanner"
ENV_FILE="${APP_DIR}/.env"
LOG_DIR="${APP_DIR}/logs"
LOG_FILE="${LOG_DIR}/cron.log"
LOCK_FILE="${LOG_DIR}/idx-swing-cron.lock"

mkdir -p "${LOG_DIR}"

exec >> "${LOG_FILE}" 2>&1
echo "[$(date -u '+%Y-%m-%dT%H:%M:%SZ')] starting scheduled job: mode=${MODE}"

exec 9>"${LOCK_FILE}"
if ! flock -n 9; then
  echo "[$(date -u '+%Y-%m-%dT%H:%M:%SZ')] skipped: previous job still running"
  exit 0
fi

cd "${APP_DIR}"
export ENV_FILE

case "${MODE}" in
  sync)
    "${BIN}" sync --type=ohlcv --provider=yahoo --adjustment=raw --resume=true
    ;;
  scan)
    "${BIN}" scan --notify=true
    ;;
  all)
    "${BIN}" sync --type=ohlcv --provider=yahoo --adjustment=raw --resume=true
    "${BIN}" scan --notify=true
    ;;
  *)
    echo "Unknown mode: ${MODE} (expected: sync, scan, all)"
    exit 2
    ;;
esac

echo "[$(date -u '+%Y-%m-%dT%H:%M:%SZ')] finished scheduled job: mode=${MODE}"
