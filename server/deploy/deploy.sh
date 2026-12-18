#!/usr/bin/env bash
# Deploys the latest code on the non-Docker server: ./deploy/deploy.sh
# Stops at the first failing step. Undo a bad deploy with ./deploy/rollback.sh.
set -Eeuo pipefail

APP_DIR="${APP_DIR:-$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)}"
HEALTH_URL="${HEALTH_URL:-http://127.0.0.1:8000/up}"
# A deploy started over SSH (deploy from GitHub) gets no login shell, so add the usual Go folder to PATH.
export PATH="$PATH:/usr/local/go/bin"
SERVICES=(prostuti-web prostuti-worker)

step="starting"
fail() {
	printf '\n\033[1;31mDEPLOY FAILED during: %s\033[0m\n' "$step" >&2
	printf 'The site may be half updated. Fix the problem and run deploy/deploy.sh again,\n' >&2
	printf 'or go back to the previous version with deploy/rollback.sh.\n' >&2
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

cd "$APP_DIR"

run "Pull the latest code" git pull --ff-only
run "Install frontend packages" npm ci --no-audit --no-fund
run "Build the server" go build -o prostuti.new .
run "Keep the current version for rollback" keep_previous
touch .deploy-incomplete
run "Build the frontend" npm run build
run "Put the new server in place" mv -f prostuti.new prostuti
run "Migrate the database" ./prostuti migrate --force
run "Seed the database" ./prostuti db:seed --force
run "Restart the web app and worker" systemctl_ restart "${SERVICES[@]}"
run "Check the site answers on /up" check_health
rm -f .deploy-incomplete
./prostuti deploy:record --kind=deploy --commit="$(git rev-parse --short HEAD)" ||
	echo "The site is up, but the deploy time could not be written to the dashboard."

printf '\n\033[1;32mDeployed %s.\033[0m\n' "$(git log -1 --format='%h %s')"
