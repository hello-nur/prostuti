#!/usr/bin/env bash
# Deploys the latest code on the non-Docker server: ./deploy/deploy.sh
# Stops at the first failing step. Undo a bad deploy with ./deploy/rollback.sh.
set -Eeuo pipefail

APP_DIR="${APP_DIR:-$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)}"
HEALTH_URL="${HEALTH_URL:-}"
HEALTH_WAIT="${HEALTH_WAIT:-120}"
# A deploy started over SSH (deploy from GitHub) gets no login shell, so add the usual Go folder to PATH.
export PATH="$PATH:/usr/local/go/bin"
SERVICES=(prostuti-web prostuti-worker)

step="starting"
swapping=""
fail() {
	printf '\n\033[1;31mDEPLOY FAILED during: %s\033[0m\n' "$step" >&2
	if [ -z "$swapping" ]; then
		printf 'Visitors still get the version from before this deploy, so there is no need to roll back.\n' >&2
		printf 'Fix the problem and run deploy/deploy.sh again.\n' >&2
		if [ -e .deploy-incomplete ]; then
			printf 'An earlier deploy did not finish either: if the site has problems, run deploy/rollback.sh.\n' >&2
		fi
	else
		printf 'The site may be half updated. Fix the problem and run deploy/deploy.sh again,\n' >&2
		printf 'or go back to the previous version with deploy/rollback.sh.\n' >&2
	fi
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
keep_previous() {
	# A deploy that stopped half way leaves new assets beside the old binary: keep the last good copy instead...
	if [ -e .deploy-incomplete ]; then
		echo "The last deploy did not finish, so the previous good version is kept for rollback."
		return 0
	fi
	if [ -f prostuti ]; then cp -p prostuti prostuti.prev; fi
	if [ -d public/build ]; then
		rm -rf public/build.prev
		cp -a public/build public/build.prev
	fi
}
build_frontend() {
	BUILD_OUT=public/build.new npm run build
	[ -f public/build.new/manifest.json ] || [ -f public/build.new/.vite/manifest.json ]
}
swap() {
	mv -f prostuti.new prostuti
	rm -rf public/build
	mv public/build.new public/build
}

cd "$APP_DIR"

if [ -z "${DEPLOY_PULLED:-}" ]; then
	run "Pull the latest code" git pull --ff-only
	# The pull may have changed this script: go on with the new one.
	DEPLOY_PULLED=1 exec bash deploy/deploy.sh
fi
run "Install frontend packages" npm ci --no-audit --no-fund
run "Build the server" go build -o prostuti.new .
run "Build the frontend" build_frontend
# Everything that can fail comes before the swap, so a failed deploy leaves the running version whole. Migrations only
# add, so it works with the newer database.
run "Migrate the database" ./prostuti.new migrate --force
run "Seed the database" ./prostuti.new db:seed --force
run "Keep the current version for rollback" keep_previous
swapping=1
touch .deploy-incomplete
run "Put the new version in place" swap
run "Restart the web app and worker" systemctl_ restart "${SERVICES[@]}"
run "Check the site answers on /up" check_health
rm -f .deploy-incomplete
./prostuti deploy:record --kind=deploy --commit="$(git rev-parse --short HEAD)" ||
	echo "The site is up, but the deploy time could not be written to the dashboard."

printf '\n\033[1;32mDeployed %s.\033[0m\n' "$(git log -1 --format='%h %s')"
