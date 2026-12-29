# Centralized logging design

Phase 10 provides an opt-in logging stack for local development. The existing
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

## Run locally

Use Docker Compose v2 on Linux with Docker socket access, Bash, OpenSSL,
Python 3 and curl. Only enable this collector on a trusted development host.
Vector can access the Docker API, including containers outside this project.
Mounting the socket read-only does not restrict API calls. The project label
filter controls ingestion, not permissions. Use a restricted proxy on shared
hosts. No ClickHouse port is published.

```sh
scripts/logging init
scripts/logging up
docker compose up -d --build api
scripts/logging smoke
scripts/logging query
```

The helper uses the [logging overlay](../monitoring/logging/compose.yaml).
It generates independent random credentials once in the ignored, private
`monitoring/logging/.env`. Keep that file with the local volumes. Rerunning
init preserves passwords. If rotating, update the corresponding ClickHouse
account and consumers together. Reapplying init.sql preserves existing users.
Never paste credentials or resolved Compose configuration into an issue.
Use `scripts/logging config --quiet` to validate without printing secrets.

Start the collector before a fresh migration. For an existing stack, skip
rebuilding the API if it is already running. The smoke test looks up a new
readiness request for up to 30 seconds. Expect new events only. For diagnosis
use `scripts/logging ps` and `scripts/logging logs --tail=50 vector clickhouse`.
Stop the logging services with `scripts/logging stop`. Keep the volumes.
The services share the app's Compose project. Include the overlay when
managing the whole stack and avoid removing orphan containers.

## Connect Grafana Cloud Free

1. In the target Grafana stack open Connections, Private data source
   connections. Create a network and generate its signing token. Copy the
   cluster and hosted Grafana ID from the supplied agent instructions.
   In the repository root, add the following entries to the ignored `.env`.
   Replace the placeholders privately and set file permissions to 0600.
   This file is distinct from the generated database credentials.
   ```dotenv
   PDC_TOKEN=<signing token>
   PDC_CLUSTER=<cluster>
   PDC_HOSTED_GRAFANA_ID=<hosted Grafana ID>
   ```
2. Run `scripts/logging cloud`. Confirm the agent shows connected in that
   network. Check `scripts/logging logs --tail=30 pdc` locally if needed.
3. Install the official Grafana ClickHouse plugin in the stack and add a
   data source. Select the PDC network, native protocol, host `clickhouse`,
   port `9000`, database `observability`, user `grafana_reader`, and the
   LOG_READER_PASSWORD from the generated file. The final hop is plaintext
   inside the isolated Compose network. Leave TLS off for this hop.
   Save and test. Restrict dashboard and data source access to trusted users.
4. In Explore, use SQL mode and run the following query.
   ```sql
   SELECT ts, service, event, route, status, duration_ms, request_id
   FROM observability.events ORDER BY ts DESC LIMIT 20
   ```
5. Import [dashboard.json](../monitoring/logging/dashboard.json) via
   Dashboards → New → Import. Select this ClickHouse source in the dashboard
   dropdown. If the UID already exists, choose a new UID to keep the existing
   dashboard. Run `scripts/logging smoke`, paste its ID into Request ID
   and confirm the latest events table shows GET /readyz and status 200.
   Clear the field to see all recent events. Charts retain the service and
   time filters independently of the request lookup.
6. To disconnect, stop the agent, revoke the signing token and remove the
   Cloud data source. Do not expose ClickHouse to the Internet as a fallback.

## 10.1 Storage (KAN-27)

Add a logging profile with pinned images, a private Compose network, health
checks and a persistent ClickHouse volume. Publish no ClickHouse ports.
Bootstrap the schema idempotently with a separate administrator. Give Vector
INSERT and Grafana SELECT only on the events table. Test grants with the
actual clients and restrict query time and rows returned.

The [schema and grants](../monitoring/logging/init.sql) map the fields from
the [request logger](../internal/httpapi/metrics.go).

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
