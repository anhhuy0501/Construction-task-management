#!/usr/bin/env bash
set -euo pipefail
export GRAFANA_PASSWORD
GRAFANA_PASSWORD=$(openssl rand -hex 24)
docker compose --profile monitoring up -d grafana
for attempt in {1..45}; do
  if curl -fsS -u "admin:$GRAFANA_PASSWORD" http://127.0.0.1:3000/api/dashboards/uid/tasks |
      jq -e '.dashboard.panels | length == 4' >/dev/null &&
     curl -fsSG http://127.0.0.1:9090/api/v1/query --data-urlencode 'query=tasks_notifications_pending' |
      jq -e '.data.result | length > 0' >/dev/null; then
    echo "Grafana dashboard and Prometheus scrape verified"
    exit 0
  fi
  sleep 2
done
docker compose --profile monitoring logs prometheus grafana
exit 1
