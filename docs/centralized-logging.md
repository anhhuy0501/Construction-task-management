# Centralized logging design

Phase 10 proposes an opt-in logging stack for local development. The existing
[operations guide](operations.md) still applies. PostgreSQL remains the source
of truth for tasks and history. Prometheus and local Grafana remain independent.

## Data flow

```text
Local Docker Compose                                     Grafana Cloud Free
api, db, migrate -> Vector -> ClickHouse <- PDC agent <-> ClickHouse data source
                             local volume                 Explore and dashboards
```

Vector writes sanitized events locally. The agent opens an outbound tunnel
to Grafana Cloud. Grafana sends SQL through that tunnel and receives query
results. No log stream is shipped to hosted Loki. Results can leave the
machine, so restrict Cloud access even when storage stays local. When WSL
stops, historical queries also become unavailable. Recheck Free plan access
during setup and stop before enabling any paid feature.

## 10.1 Storage (KAN-27)

Add a logging profile with pinned images, a private Compose network, health
checks and a persistent ClickHouse volume. Publish no ClickHouse ports.
Bootstrap the schema idempotently with a separate administrator. Give Vector
INSERT and Grafana SELECT only on the events table. Test grants with the
actual clients and restrict query time and rows returned.

Proposed schema for the existing [request logger](../internal/httpapi/metrics.go)
and service events follows.

```sql
CREATE TABLE IF NOT EXISTS observability.events
(
    ts DateTime64(3, 'UTC'),
    service LowCardinality(String),
    level LowCardinality(String),
    event LowCardinality(String),
    request_id String DEFAULT '',
    method LowCardinality(String) DEFAULT '',
    route LowCardinality(String) DEFAULT '',
    status Nullable(UInt16),
    duration_ms Nullable(UInt64),
    project_id Nullable(Int64),
    task_id Nullable(Int64)
)
ENGINE = MergeTree
PARTITION BY toYYYYMMDD(ts)
ORDER BY (service, ts, request_id)
TTL toDateTime(ts) + INTERVAL 7 DAY DELETE;
```

Seven days is a development default. TTL deletion runs during merges and
does not cap disk use. Track volume size and Docker log rotation separately.

## 10.2 Collection (KAN-28)

Start Vector before the one-shot migration during logging rehearsals.
Filter by Compose project and service labels for api, db and migrate.
Exclude the collector and monitoring containers. Prefer a restricted Docker
API proxy. A read-only socket mount still permits privileged Docker API calls.

Parse slog time in UTC, falling back to Docker time. Map known messages to
fixed event names. For request events validate the generated request ID,
method and route template, and retain numeric fields when present. Map absent
IDs to NULL. For PostgreSQL, migrations and malformed input retain only time,
service, recognized severity and a fixed event category. Count parser failures.
Discard raw lines, error strings, headers, SQL, query strings and bodies.
Use local Compose logs for detailed diagnosis.

Batch inserts with a bounded persistent disk buffer. Block intake on saturation
and expose buffer usage and sink errors. A prolonged outage can lose events
through Docker rotation. Retries may duplicate rows. Never use these counts
for audit or billing. API startup and readiness must tolerate collector failure.

## 10.3 Cloud access (KAN-29)

After storage is ready, pair an optional PDC agent with the Cloud stack.
Keep pairing tokens and database passwords outside Git, dashboard exports
and CI logs. Limit tunnel destinations to clickhouse:9000 on the private
network. Use the ClickHouse plugin with native protocol, that PDC connection,
the reader account and database observability. Verify SELECT, denied writes
and blocked unrelated destinations. Revoke the pairing and rotate credentials
when retiring the stack.

## 10.4 Dashboard and acceptance (KAN-30)

Import a portable dashboard with a selectable data source, time range and
service. Show event counts by severity and request-only 5xx percentage and
p95 latency. Leave empty intervals as no data. Compare results with known
fixtures including 4xx, 5xx and missing durations. Use this reference query
for a fixed 15-minute comparison.

```sql
SELECT route, count() AS requests,
       100.0 * countIf(status BETWEEN 500 AND 599) / count() AS error_pct,
       quantileExact(0.95)(duration_ms) AS p95_ms
FROM observability.events
WHERE ts >= now() - INTERVAL 15 MINUTE AND ts < now()
  AND service = 'api' AND event = 'request'
GROUP BY route;
```

1. Run local fixtures with synthetic secrets and unrelated containers.
   Verify sanitized rows, absence of canaries and persistence after restart.
2. Capture X-Request-ID from an API response and filter Explore by that
   exact request_id. Check route, status and latency against the API log.
3. Stop ClickHouse briefly, generate traffic and verify buffering and replay.
   Stop PDC separately. Confirm local inserts continue while Cloud queries fail.
   Use `docker compose logs --tail=100 api db migrate` during outages.
4. Reconnect and verify the missing interval is queryable. Record redacted
   evidence. Keep Cloud checks manual and local smoke tests credential-free
   with respect to Grafana Cloud.

## References

- [Vector Docker logs](https://vector.dev/docs/reference/configuration/sources/docker_logs/)
- [Vector ClickHouse sink](https://vector.dev/docs/reference/configuration/sinks/clickhouse/)
- [Grafana PDC](https://grafana.com/docs/grafana-cloud/observe-and-act/connect-externally-hosted/private-data-source-connect/)
- [ClickHouse plugin configuration](https://grafana.com/docs/plugins/grafana-clickhouse-datasource/latest/configure/)
