#!/usr/bin/env bash
# Apiloom Postgres backup script.
# Usage: DATABASE_URL=postgres://... BACKUP_DIR=/backups RETENTION_DAYS=7 ./deploy/backup.sh
set -euo pipefail

DATABASE_URL="${DATABASE_URL:?DATABASE_URL required}"
BACKUP_DIR="${BACKUP_DIR:-/tmp/apiloom-backups}"
RETENTION_DAYS="${RETENTION_DAYS:-7}"
TIMESTAMP=$(date +%Y%m%d_%H%M%S)
BACKUP_FILE="${BACKUP_DIR}/apiloom_${TIMESTAMP}.pgdump"

mkdir -p "${BACKUP_DIR}"

echo "[backup] Starting pg_dump at ${TIMESTAMP}"
pg_dump --format=custom --compress=9 --no-acl --no-owner \
    "${DATABASE_URL}" \
    --file="${BACKUP_FILE}"

SIZE=$(du -sh "${BACKUP_FILE}" | cut -f1)
echo "[backup] Backup complete: ${BACKUP_FILE} (${SIZE})"

# Retention: delete backups older than RETENTION_DAYS
find "${BACKUP_DIR}" -name "apiloom_*.pgdump" -mtime "+${RETENTION_DAYS}" -delete
echo "[backup] Cleaned up backups older than ${RETENTION_DAYS} days"
