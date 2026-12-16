#!/bin/sh
set -e

# Config
TIMESTAMP=$(date +"%Y%m%d_%H%M%S")
BACKUP_FILE="/backups/prusika_backup_${TIMESTAMP}.sql.gz"

echo "[$(date)] Starting backup to $BACKUP_FILE"

# Run dump and compress
# We use PGPASSWORD env var which is passed to the container
export PGCLIENTENCODING=UTF8
pg_dump -h "$PGHOST" -U "$PGUSER" -d "$PGDATABASE" | gzip > "$BACKUP_FILE"

echo "[$(date)] Backup completed successfully."
ls -lh "$BACKUP_FILE"

# Optional: Cleanup old backups (keep last 10). Backups from before the rename
# to Prusika start with racklog_backup_ and count too.
echo "[$(date)] Cleaning up old backups..."
ls -t /backups/prusika_backup_*.sql.gz /backups/racklog_backup_*.sql.gz 2>/dev/null | tail -n +11 | xargs -r rm --
