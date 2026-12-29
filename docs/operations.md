# Operations and rehearsal

## Start and provision

Install Docker Compose v2, curl and jq. Run `docker compose up -d --build api`.
The database is local to the Compose stack and persists in its named volume.
The migration job waits for database health and the API waits for migration
success. Check `curl -fsS localhost:8080/readyz` before sending traffic.
`/livez` checks the process only. Use `docker compose logs migrate api` when
readiness fails. Stop with `docker compose --profile monitoring down` to
preserve the volume.

Provision users and memberships through a trusted database session.
Generate a different random token for each account, keep it in a secret store,
and insert only its SHA-256 digest. Bind credentials as parameters. For example,
the following statements use PostgreSQL positional parameters and return IDs
for subsequent calls.

```sql
INSERT INTO users(name, token_digest) VALUES ($1, $2::bytea) RETURNING id;
INSERT INTO projects(name) VALUES ($1) RETURNING id;
INSERT INTO memberships(project_id,user_id,role) VALUES ($1,$2,$3);
```

Use manager and crew roles in the same project. Send the original token as
a bearer credential. Rotate by replacing the digest. Keep the development
database, dashboard credentials and test accounts out of production.

## Migrations and rollback

Take a database backup and test restoration on a separate instance before
upgrading. Keep numbered SQL files immutable and append new files under
internal/postgres. The migrator takes a transaction-level advisory lock,
records applied filenames in schema_migrations and rolls back on failure.
Run the release binary with `DATABASE_URL` set and argument `migrate` before
starting API instances. Running it twice is safe. The inbox table is required
for readiness. Inspect failed SQL and restore permissions or connectivity
before retrying. Do not edit migration records to skip a failure.

Download the master artifact for a known-good revision, verify SHA256SUMS
and REVISION, and redeploy it only if compatible with the current schema.
Stop writes before a restore and reconcile events committed since the backup.
An older API without outbox support cannot safely process approvals.
Keep approval writes paused until a compatible build is serving.

## Observe and recover

Set GRAFANA_PASSWORD and start `docker compose --profile monitoring up -d --build`.
Use the Construction tasks dashboard at http://localhost:3000/d/tasks with
the admin account. Prometheus at http://localhost:9090 scrapes /metrics every
five seconds. Restrict these endpoints to trusted networks. Compare the mean
duration, HTTP 5xx rate, HTTP 409 rate and pending count. Search JSON logs by
the X-Request-ID response value or task_id. A conflict requires a fresh read
and human review before retrying a decision. For 5xx responses check readiness,
database connectivity and migration logs first.

Use `docker compose exec db psql -U tasks -d tasks` for local diagnosis.

```sql
SELECT id,task_id,version,attempts,available_at
FROM outbox WHERE delivered_at IS NULL ORDER BY available_at LIMIT 20;
SELECT event_id,recipient_id,received_at FROM inbox ORDER BY event_id DESC LIMIT 20;
```

If pending grows, check the API worker logs, inbox availability, grants and
database capacity. Restore the missing dependency and watch the backlog drain.
Each worker polls once a second, claims due rows with SKIP LOCKED and schedules
the next attempt after 2, 4, 8, 16, 32 and then 64 seconds. An acknowledgment
failure can replay the same event. Its inbox primary key makes that safe.
Never delete pending rows or mark them delivered by hand. Persistent failures
need operator investigation. This design trades extra database traffic and
eventual delivery for keeping approval independent of recipient availability.
A database-wide outage also stops approvals.

## Rehearse an outage

Use Go as specified in go.mod and a disposable PostgreSQL database. Start
`docker compose up -d --wait db`, set TEST_DATABASE_URL as in the README and
run `bash scripts/demo`. Keep port 18083 free. The rehearsal creates a fresh
schema, starts a release binary on loopback and removes the schema on exit.
It simulates a recipient outage only inside that schema. Never point the
rehearsal at a production database.

Explain how the conditional update and version guard choose one winning
review, how the history and outbox writes roll back together, and why
replaying a delivery is safe. The SQL inbox provides one visible notification
per event. An external receiver would need the same persistent event ID
contract. Ephemeral staging validates the packaged binary against a fresh
database. It cannot establish production capacity or validate a live upgrade.

### Rehearsal results, 2026-12-29

The Linux release test recorded OPEN, IN_PROGRESS, IN_REVIEW, IN_PROGRESS,
IN_REVIEW and DONE at versions 1 through 6. It checked the original submission
and the correction reason "Realign frame". While the inbox was unavailable
the approval committed and one event remained pending after two attempts.
After restoring the inbox the queue drained in 4.98 seconds. The crew saw
one notification. A separate run of 12 concurrent workflows on the same
build drained in 2.95 seconds with 12 distinct task and event IDs. These times
are local observations and depend on worker polling and retry scheduling.

## Planned centralized logging

See the [centralized logging design](centralized-logging.md) for the proposed local pipeline and Grafana Cloud access.
