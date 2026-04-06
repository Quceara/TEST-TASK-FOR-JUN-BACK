#!/bin/sh
set -eu

APP_URL="${APP_URL:-http://app:8080}"
CRON_SCHEDULE="${CRON_SCHEDULE:-0 0 * * *}"
RUN_ON_START="${RUN_ON_START:-true}"

wait_for_app() {
	i=0
	while [ "$i" -lt 60 ]; do
		if curl -sf "${APP_URL}/api/v1/tasks" >/dev/null 2>&1; then
			return 0
		fi
		i=$((i + 1))
		sleep 2
	done

	echo "scheduler: timeout waiting for ${APP_URL}" >&2
	exit 1
}

wait_for_app

printf '%s /usr/local/bin/generate-tasks.sh\n' "$CRON_SCHEDULE" >/var/crontab

if [ "$RUN_ON_START" = "true" ] || [ "$RUN_ON_START" = "1" ]; then
	echo "scheduler: running initial generate for $(date -u +%Y-%m-%d) (UTC)"
	/usr/local/bin/generate-tasks.sh || echo "scheduler: initial generate failed (ignored)" >&2
fi

exec supercronic /var/crontab
