#!/usr/bin/env bash
# Sends the nightly backup to Google Drive too. Run once on the server, as root: bash deploy/setup-drive-backup.sh
# Safe to run again: it shows the backup password and can connect the Drive again. See "Copy to Google Drive" in README.md.
set -Eeuo pipefail

APP_DIR="${APP_DIR:-$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)}"
APP_USER="${APP_USER:-prostuti}"
CONFIG=/etc/prostuti-drive
FOLDER="gdrive:Prostuti backups"
LISTENER="http://127.0.0.1:53682/"

say() { printf '\n\033[1m%s\033[0m\n' "$*"; }
stop() {
	printf '\n\033[1;31m%s\033[0m\n' "$*" >&2
	exit 1
}
as_app() { (cd / && runuser -u "$APP_USER" -- "$@"); }
drive() { as_app rclone --config "$CONFIG/rclone.conf" "$@"; }

[ "$(id -u)" -eq 0 ] || stop "Run this as root."
id "$APP_USER" >/dev/null 2>&1 || stop "There is no user $APP_USER on this server."
[ -f "$APP_DIR/.env" ] || stop "There is no $APP_DIR/.env, so this is not the live server."

work="$(mktemp -d)"
sign_in=""
clean_up() {
	if [ -n "$sign_in" ]; then kill "$sign_in" 2>/dev/null || true; fi
	rm -rf "$work"
}
trap clean_up EXIT

install_tools() {
	if command -v rclone >/dev/null && command -v gpg >/dev/null && command -v curl >/dev/null; then return 0; fi
	say "Installing rclone and gpg..."
	apt-get update -qq
	DEBIAN_FRONTEND=noninteractive apt-get install -y -qq rclone gnupg curl >/dev/null
}

connect() {
	local id secret start google answer
	say "Paste the client ID from Google, then press Enter:"
	read -r id
	id="${id//[[:space:]]/}"
	[[ "$id" =~ ^[A-Za-z0-9._-]+\.apps\.googleusercontent\.com$ ]] || stop "That is not a client ID: it ends in .apps.googleusercontent.com. Run the script again."
	say "Paste the client secret, then press Enter (it stays hidden):"
	read -rs secret
	secret="${secret//[[:space:]]/}"
	[[ "$secret" =~ ^[A-Za-z0-9_-]+$ ]] || stop "That is not a client secret. Run the script again."

	# The new connection is tried in a file of its own, so a failed try leaves a working one alone...
	(umask 077 && printf '[gdrive]\ntype = drive\nclient_id = %s\nclient_secret = %s\nscope = drive.file\nuse_trash = false\n' "$id" "$secret" >"$CONFIG/new.conf")
	chown "$APP_USER:" "$CONFIG/new.conf"

	runuser -u "$APP_USER" -- rclone --config "$CONFIG/new.conf" config reconnect gdrive: --auto-confirm >"$work/sign-in" 2>&1 </dev/null &
	sign_in=$!
	for _ in $(seq 1 30); do
		start="$(grep -oE "${LISTENER}auth\?state=[A-Za-z0-9_-]+" "$work/sign-in" | head -n 1 || true)"
		[ -z "$start" ] || break
		sleep 0.5
	done
	[ -n "$start" ] || stop "Google sign-in did not start: $(tail -n 2 "$work/sign-in")"
	google="$(curl -sS --noproxy 127.0.0.1 -o /dev/null -w '%{redirect_url}' "$start")"
	[[ "$google" == https://accounts.google.com/* ]] || stop "Google sign-in did not start. Run the script again."

	# Google sends the browser back to this server's own address, which a phone or laptop cannot open. The address it
	# tried holds the answer, so it is pasted here and handed to rclone.
	say "1. Open this link in your browser, choose your Google account and allow access:"
	printf '\n%s&prompt=consent\n' "$google"
	say "2. The last page will say it cannot be reached. That is right. Copy its whole address (it starts with http://127.0.0.1), paste it here and press Enter:"
	read -r answer
	answer="${answer//[[:space:]]/}"
	[[ "$answer" =~ ^(http://)?127\.0\.0\.1:53682/\?[A-Za-z0-9._~%=\&:/+-]+$ && "$answer" == *code=* ]] ||
		stop "That address does not hold Google's answer. Run the script again."
	curl -sS --noproxy 127.0.0.1 -o /dev/null "$LISTENER?${answer#*\?}"
	wait "$sign_in" || stop "Google did not accept the sign-in: $(tail -n 2 "$work/sign-in")"
	sign_in=""

	if ! as_app rclone --config "$CONFIG/new.conf" --retries 1 --low-level-retries 1 mkdir "$FOLDER" 2>"$work/error"; then
		tail -n 3 "$work/error" >&2
		stop "Connected, but the Drive does not answer. Check that the Google Drive API is turned on, wait 2 minutes and run the script again."
	fi
	mv "$CONFIG/new.conf" "$CONFIG/rclone.conf"
	say "Google Drive is connected."
}

show_password() {
	local password again
	if [ ! -s "$CONFIG/password" ]; then
		password="$(head -c 1000 /dev/urandom | LC_ALL=C tr -dc 'a-hjkmnp-z2-9' | cut -c 1-24 | sed 's/.\{4\}/&-/g; s/-$//')"
		[ "${#password}" -eq 29 ] || stop "Could not make a password. Run the script again."
		(umask 077 && printf '%s\n' "$password" >"$CONFIG/password")
		chown "$APP_USER:" "$CONFIG/password"
	fi
	password="$(cat "$CONFIG/password")"
	say "Your backup password. Save it now, outside this server (a password app or paper):"
	printf '\n    %s\n\nWithout it nobody can open the backups in your Drive, not even you.\n' "$password"
	while true; do
		say "When you have saved it, type its last 4 characters and press Enter:"
		read -r again
		[ "$again" != "${password: -4}" ] || break
		echo "Those are not the last 4 characters."
	done
}

# The dashboard finds the backups through BACKUP_DIR, and a server set up by hand may not have the nightly timer yet.
prepare_backups() {
	BACKUP_DIR="$(sed -n 's/^BACKUP_DIR=//p' "$APP_DIR/.env" | tail -n 1 | tr -d "\"'")"
	if [ -z "$BACKUP_DIR" ]; then
		BACKUP_DIR=/var/backups/prostuti
		sed -i '/^BACKUP_DIR=/d' "$APP_DIR/.env"
		printf '\nBACKUP_DIR=%s\n' "$BACKUP_DIR" >>"$APP_DIR/.env"
		systemctl try-restart prostuti-web
	fi
	if [ ! -d "$BACKUP_DIR" ]; then install -d -m 750 -o "$APP_USER" -g "$APP_USER" "$BACKUP_DIR"; fi
	for unit in prostuti-backup.service prostuti-backup.timer; do
		if [ ! -f "/etc/systemd/system/$unit" ]; then cp "$APP_DIR/deploy/systemd/$unit" /etc/systemd/system/; fi
	done
	systemctl daemon-reload
	systemctl enable --now prostuti-backup.timer
}

# check_copy opens the newest copy again from the Drive: a backup that was never opened is only a hope.
check_copy() {
	local newest
	newest="$(drive lsf "$FOLDER" --include 'prostuti-*.dump.gpg' | sort | tail -n 1)"
	[ -n "$newest" ] || stop "The backup is not in the Drive. See why with: journalctl -u prostuti-backup -n 30"
	drive cat "$FOLDER/$newest" >"$work/copy.gpg"
	mkdir -m 700 "$work/gnupg"
	gpg --homedir "$work/gnupg" --batch --quiet --pinentry-mode loopback --passphrase-file "$CONFIG/password" \
		--output "$work/copy" --decrypt "$work/copy.gpg" && pg_restore --list "$work/copy" >/dev/null ||
		stop "$newest is in the Drive, but it does not open with the backup password. Run the script again."
	gpgconf --homedir "$work/gnupg" --kill all 2>/dev/null || true
	say "Done. $newest is in your Google Drive, in the folder Prostuti backups, and it opens with your password."
	echo "A new copy goes there every night. Admin → Home → Server details shows when the last one arrived."
}

install_tools
install -d -m 700 -o "$APP_USER" -g "$APP_USER" "$CONFIG"
again=y
if [ -f "$CONFIG/rclone.conf" ]; then
	say "Google Drive is already connected. Connect it again? Type y or n:"
	read -r again
fi
if [ "$again" = y ]; then connect; fi
show_password
prepare_backups
touch "$CONFIG/ready"
say "Sending the first backup. This can take a few minutes..."
systemctl start prostuti-backup.service || {
	journalctl -u prostuti-backup -n 15 --no-pager -o cat >&2 || true
	stop "The backup did not finish. The lines above say why."
}
check_copy
