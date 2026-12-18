#!/usr/bin/env bash
# Goes back to the version that ran before the last deploy: ./deploy/rollback.sh
# Restores prostuti.prev and public/build.prev, then restarts. The database is not changed:
# migrations only add, so the previous version still works with the newer schema.
set -Eeuo pipefail

APP_DIR="${APP_DIR:-$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)}"
HEALTH_URL="${HEALTH_URL:-http://127.0.0.1:8000/up}"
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
check_health() {
	for _ in $(seq 1 30); do
		if curl -fsS --max-time 5 "$HEALTH_URL" >/dev/null 2>&1; then
			echo "$HEALTH_URL answered."
			return 0
		fi
		sleep 1
	done
	echo "$HEALTH_URL did not answer within 30 seconds." >&2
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
