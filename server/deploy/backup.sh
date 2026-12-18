#!/usr/bin/env bash
# Nightly backup of the PostgreSQL database and uploaded pictures: ./deploy/backup.sh
# Run by deploy/systemd/prostuti-backup.timer. Keeps KEEP_DAYS days of backups.
set -Eeuo pipefail

APP_DIR="${APP_DIR:-$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)}"

env_value() {
	sed -n "s/^$1=//p" "$APP_DIR/.env" 2>/dev/null | tail -n 1 | sed -e 's/^"\(.*\)"$/\1/' -e "s/^'\(.*\)'$/\1/"
}

DATABASE_URL="${DATABASE_URL:-$(env_value DATABASE_URL)}"
BACKUP_DIR="${BACKUP_DIR:-$(env_value BACKUP_DIR)}"
BACKUP_DIR="${BACKUP_DIR:-/var/backups/prostuti}"
KEEP_DAYS="${KEEP_DAYS:-14}"
UPLOADS="$APP_DIR/storage/app/public"

if [ -z "$DATABASE_URL" ]; then
	echo "Set DATABASE_URL in $APP_DIR/.env or the environment." >&2
	exit 1
fi

mkdir -p "$BACKUP_DIR"
stamp="$(date +%Y-%m-%d-%H%M)"
dump="$BACKUP_DIR/prostuti-$stamp.dump"

# Write to a temporary name first, so a half-written file never looks like the latest backup...
pg_dump --format=custom --compress=9 --no-owner --dbname="$DATABASE_URL" --file="$dump.partial"
mv "$dump.partial" "$dump"
chmod 640 "$dump"

if [ -d "$UPLOADS" ]; then
	tar -czf "$BACKUP_DIR/uploads-$stamp.tar.gz.partial" -C "$UPLOADS" .
	mv "$BACKUP_DIR/uploads-$stamp.tar.gz.partial" "$BACKUP_DIR/uploads-$stamp.tar.gz"
fi

find "$BACKUP_DIR" -maxdepth 1 -type f \( -name 'prostuti-*.dump' -o -name 'uploads-*.tar.gz' \) -mtime "+$((KEEP_DAYS - 1))" -delete
find "$BACKUP_DIR" -maxdepth 1 -type f -name '*.partial' -mmin +120 -delete

echo "Backup written: $dump ($(du -h "$dump" | cut -f1))"
