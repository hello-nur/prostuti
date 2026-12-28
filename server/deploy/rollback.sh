#!/usr/bin/env bash
# Goes back to the version that ran before the last deploy: ./deploy/rollback.sh
# Restores prostuti.prev and public/build.prev, then restarts. The database is not changed:
# migrations only add, so the previous version still works with the newer schema.
set -Eeuo pipefail

APP_DIR="${APP_DIR:-$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)}"
HEALTH_URL="${HEALTH_URL:-}"
HEALTH_WAIT="${HEALTH_WAIT:-120}"
SERVICES=(prostuti-web prostuti-worker)

step="starting"
fail() {
	printf '\n\033[1;31mROLLBACK FAILED during: %s\033[0m\n' "$step" >&2
	exit 1
}
trap fail ERR
run() {
	step="$1"
	shift
	printf '\n\033[1m==> %s\033[0m\n' "$step"
	"$@"
}
systemctl_() {
	if [ "$(id -u)" -eq 0 ]; then systemctl "$@"; else sudo systemctl "$@"; fi
}
# restarted warns when prostuti-web crashed and systemd started it again since the count was taken.
restarted() {
	if [ "$(systemctl show --property=NRestarts --value prostuti-web 2>/dev/null || true)" = "$1" ]; then return 1; fi
	echo "Warning: prostuti-web stopped by itself and was started again. See why with: journalctl -u prostuti-web -n 50, and journalctl -k | grep -i 'out of memory'" >&2
}
# health_url is where the running site answers, on the port prostuti-web really listens on, whichever setting chose it.
health_url() {
	local pid port=""
	if [ -n "$HEALTH_URL" ]; then
		echo "$HEALTH_URL"
		return 0
	fi
	pid="$(systemctl show --property=MainPID --value prostuti-web 2>/dev/null || true)"
	if [ "${pid:-0}" != 0 ]; then
		port="$(ss -Hltnp 2>/dev/null | awk -v pid="pid=$pid," 'index($0, pid) { sub(/.*:/, "", $4); print $4; exit }' || true)"
	fi
	if [ -z "$port" ] && [ -r .env ]; then
		port="$(sed -n 's/^SERVER_PORT=["'"'"']\{0,1\}\([0-9]\{1,\}\).*/\1/p' .env | tail -n 1)"
	fi
	echo "http://127.0.0.1:${port:-8000}/up"
}
check_health() {
	# The new server can take a while to answer when the machine is busy, such as when the worker is cutting a book...
	local url="" restarts_before last_error="" deadline=$((SECONDS + HEALTH_WAIT))
	restarts_before="$(systemctl show --property=NRestarts --value prostuti-web 2>/dev/null || true)"
	while [ "$SECONDS" -lt "$deadline" ]; do
		url="$(health_url)"
		if last_error="$(curl -fsS --max-time 5 -o /dev/null "$url" 2>&1)"; then
			echo "$url answered after $((HEALTH_WAIT - deadline + SECONDS)) seconds."
			restarted "$restarts_before" || true
			return 0
		fi
		sleep 2
	done
	echo "$url did not answer within $HEALTH_WAIT seconds. The last try said: ${last_error:-nothing}" >&2
	restarted "$restarts_before" || true
	systemctl_ status --no-pager --lines=20 prostuti-web >&2 || true
	return 1
}
restore() {
	cp -p prostuti.prev prostuti.rollback
	mv -f prostuti.rollback prostuti
	rm -rf public/build.rollback
	cp -a public/build.prev public/build.rollback
	rm -rf public/build
	mv public/build.rollback public/build
}

cd "$APP_DIR"

if [ ! -f prostuti.prev ] || [ ! -d public/build.prev ]; then
	echo "Nothing to roll back to: prostuti.prev and public/build.prev are made by deploy/deploy.sh." >&2
	exit 1
fi

run "Restore the previous server and frontend" restore
run "Restart the web app and worker" systemctl_ restart "${SERVICES[@]}"
run "Check the site answers on /up" check_health
rm -f .deploy-incomplete
# A binary from before deploy:record existed cannot record itself; the rollback still worked...
./prostuti deploy:record --kind=rollback || echo "Could not record the rollback on the dashboard (older version)."

printf '\n\033[1;32mRolled back to the previous version.\033[0m\n'
printf 'The code folder still has the new commit; the next deploy/deploy.sh builds it again.\n'
