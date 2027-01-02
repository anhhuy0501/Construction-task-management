# Service boundaries

One Go application owns one PostgreSQL database. The API process wires configuration, HTTP and storage. HTTP handlers translate requests and errors. Business rules belong in internal Go packages independent of HTTP. PostgreSQL enforces project isolation through composite foreign keys and supplies transaction boundaries. All times are UTC instants except due dates, which are calendar dates.

## Storage and workflow

- Users are identified by ID. Only a digest of a randomly generated bearer token is stored. Membership associates a user with a project and a role.
- Tasks reference an assignee within the same project. A conditional update checks the expected version and current status. A successful update increments the version.
- History records one row per task version, including the initial assignment. The API only appends history. Corrections preserve previous submissions.
- Approval writes the updated task, its history and a pending outbox row in one transaction. A worker inside each API process claims due events and retries failed deliveries. The durable inbox uses the event ID as its primary key to deduplicate replay after a lost acknowledgment.

The initial schema lives in [001_init.sql](../internal/postgres/001_init.sql). [002_inbox.sql](../internal/postgres/002_inbox.sql) adds the notification inbox. Readiness checks that migration. A separate migration command runs before startup so serving requests never requires schema changes.

## Decision 001 — Organize the monolith by feature

Keep one binary and one PostgreSQL database. Group code that changes together under
a business feature. Previously, changing review permissions required reading the
HTTP handler and the workflow package. A task decision can now be tested with
a task snapshot, an action and the caller's identity and manager flag.

### Boundaries

| Package | Responsibility | Allowed dependencies |
| --- | --- | --- |
| `internal/task/domain` | Decide whether an action is valid and return the next state | Standard library, no transport or database types |
| `internal/task/application` (planned) | Load project membership and task, call the domain and request a conditional write | Domain and small interfaces defined by the consuming use case |
| Feature adapters (planned) | Decode HTTP, map errors, run SQL and stream committed changes | Application, domain and infrastructure |
| `cmd/api` | Construct dependencies and manage process lifetime | Concrete adapters and services |

Today `internal/httpapi` still authenticates, looks up membership and loads the
project-scoped task. It maps JSON to a domain action and translates the decision
to the existing [API](api.md). After a successful lookup, check action validity
(422), permission (403), version (409), then source state (409), in that order.
Only the assignee can start or submit. Only a manager can correct or approve.
A correction needs a nonblank reason. Other actions reject any reason.

A decision on a snapshot can race with another review. Keep the conditional
version and status check in `postgres.Advance`. A lost race returns stale version.
The task update, history insert and approval outbox insert share one transaction.
Expose this as a single write operation when extracting the application layer.
Publish SSE changes only after commit. Keep inbox deduplication by event ID.

### Migration and trade-offs

Move one use case at a time. Start with advance, then assignment and reads.
Let project supply a membership reader to task through constructor injection.
Keep token lookup in identity and delivery retries in notification. Share
connection setup and telemetry through platform packages only as needed.
Feature boundaries add some mapping code. Keep the existing adapters until
their callers migrate and avoid generic repositories or empty layer packages.

Run `scripts/check` against an isolated test database at every milestone.
Use domain tests for overlapping errors, functional tests for isolation,
rollback and competing reviews, and end-to-end checks for the HTTP contract.
See the [migration plan](../PLAN.md#11-task-transition-domain).
