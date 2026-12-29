#!/usr/bin/env bash
# Nightly backup of the PostgreSQL database and uploaded pictures: ./deploy/backup.sh
# Run by deploy/systemd/prostuti-backup.timer. Keeps KEEP_DAYS days of backups.
# After deploy/setup-drive-backup.sh it also puts a locked copy in Google Drive and keeps DRIVE_KEEP_DAYS days there.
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
DRIVE_CONFIG="${DRIVE_CONFIG:-/etc/prostuti-drive}"
DRIVE_KEEP_DAYS="${DRIVE_KEEP_DAYS:-30}"
DRIVE_FOLDER="gdrive:Prostuti backups"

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
find "$BACKUP_DIR" -maxdepth 1 -type d -name '.drive-*' -mmin +1440 -exec rm -rf {} +

echo "Backup written: $dump ($(du -h "$dump" | cut -f1))"

# lock encrypts a file with the backup password, so nobody who gets into the Drive can read students' data.
lock() {
	gpg --homedir "$work/gnupg" --batch --yes --quiet --pinentry-mode loopback --passphrase-file "$DRIVE_CONFIG/password" \
		--symmetric --cipher-algo AES256 --compress-algo none --output "$work/files/$(basename "$1").gpg" "$1"
}
drive() {
	rclone --config "$DRIVE_CONFIG/rclone.conf" "$@"
}
clean_up() {
	gpgconf --homedir "$work/gnupg" --kill all 2>/dev/null || true
	rm -rf "$work"
}

if [ -f "$DRIVE_CONFIG/ready" ]; then
	work="$(mktemp -d "$BACKUP_DIR/.drive-XXXXXX")"
	trap clean_up EXIT
	mkdir -m 700 "$work/gnupg" "$work/files"
	lock "$dump"
	if [ -f "$BACKUP_DIR/uploads-$stamp.tar.gz" ]; then lock "$BACKUP_DIR/uploads-$stamp.tar.gz"; fi

	# Old copies go only after the new one has arrived, and only files with our own names...
	drive copy "$work/files" "$DRIVE_FOLDER"
	drive delete "$DRIVE_FOLDER" --min-age "${DRIVE_KEEP_DAYS}d" --include 'prostuti-*.dump.gpg' --include 'uploads-*.tar.gz.gpg'

	# The admin dashboard reads the time of this file.
	touch "$BACKUP_DIR/drive-copy"
	echo "Copied to Google Drive: $(basename "$dump").gpg"
fi
