#!/bin/sh
set -eu

APP_URL="${APP_URL:-http://app:8080}"
DATE="$(date -u +%Y-%m-%d)"

curl -sfS -X POST "${APP_URL}/api/v1/schedules/generate-tasks" \
	-H "Content-Type: application/json" \
	-d "{\"date\":\"${DATE}\"}"
