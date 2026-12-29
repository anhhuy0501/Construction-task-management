# Construction Task Management

A Go service for construction site assignments and inspection. The first milestone provides the HTTP probes, database schema and test pipeline. Project listing, task assignment, filtering, detail, inspection actions and history are available under `/v1`.

## Local development

Run `docker compose up --build -d` with Docker Compose v2. The migration job runs before the API. Check readiness with `curl -fsS http://localhost:8080/readyz`. Stop with `docker compose down`. The named volume retains data. Local credentials in Compose are for development only.

For native development, install Go 1.27.5 and PostgreSQL 16. Set DATABASE_URL to a PostgreSQL connection URL, run `go run ./cmd/api migrate`, then `go run ./cmd/api`. HTTP_ADDR defaults to :8080. Add numbered SQL files under internal/postgres and keep applied migrations unchanged.

## Pull request checks

Install `go install honnef.co/go/tools/cmd/staticcheck@v0.8.2` and add `$(go env GOPATH)/bin` to PATH. With Bash and curl installed, run the following against a disposable local database. The E2E suite applies migrations and starts the binary on loopback port 18081.

```sh
docker compose up -d --wait db
export TEST_DATABASE_URL=postgres://tasks:local@127.0.0.1:5432/tasks?sslmode=disable
scripts/check
```

Run one suite with `scripts/check lint`, `scripts/check unit`, `scripts/check functional` or `scripts/check e2e`. All four must pass on the latest PR commit before merge. CI also builds and probes the Compose stack.

See the [architecture](docs/architecture.md), [HTTP contract](docs/api.md) and [plan](PLAN.md).

## Proposed workflow

A site manager assigns a crew member to install door frames on level 3. The crew member starts the work and submits it for inspection. If a frame is misaligned, the manager records the reason and returns the task for correction. The crew member can then submit it again.

| Action | Actor | From | To |
| --- | --- | --- | --- |
| Create and assign | Site manager | New task | `OPEN` |
| Start work | Assignee | `OPEN` | `IN_PROGRESS` |
| Request inspection | Assignee | `IN_PROGRESS` | `IN_REVIEW` |
| Request correction with a reason | Site manager | `IN_REVIEW` | `IN_PROGRESS` |
| Approve work | Site manager | `IN_REVIEW` | `DONE` |

Each task belongs to one project and records its location, description, assignee, due date, status, and version. Project members can filter tasks by status, assignee, and due date.

## Proposed backend design

Start with a single Go HTTP service and PostgreSQL. Keeping task updates and history in one database allows both writes to succeed or fail together.

- **Project access.** Check membership and role within the requested project. Scope every task lookup to that project.
- **Concurrent edits.** Require the version the caller last read. Update only if that version still matches, then increment it. Return HTTP 409 on a stale edit so the caller can reload the task.
- **Task history.** Append the actor, timestamp, previous status, new status, and any correction reason in the same transaction as the update.

## Assignment milestone

Deliver the assignment and inspection workflow end to end. Use integration tests to verify that a correction preserves the original submission, a member of another project cannot read the task, and two simultaneous reviews produce exactly one decision and one history entry for that decision.

Before deployment, document local setup and database migrations, add a database readiness check, and log request IDs with task IDs. Track request latency, failed requests, and edit conflicts separately so operators can distinguish service failures from concurrent updates.

### Pull request coverage

Run `scripts/check` with `TEST_DATABASE_URL` pointing to a disposable PostgreSQL
database. Run `scripts/check coverage` for the coverage job alone. It combines
Go unit, functional and E2E execution across `cmd/...` and `internal/...`.
Each statement counts once, even if several suites execute it. Python tests
run in the unit job and are outside the Go metric.

The job prints the report directory. Open `coverage.html` there or download
the coverage artifact from GitHub Actions. The job summary shows covered
and total statements. The exact ratio must exceed 90% before rounding.
Require lint, unit, functional, e2e, coverage and the aggregate merge-gate
on master for manual and automatic merges.

### Release verification

Each push to master or feat/** and each PR builds a Linux amd64 archive named
for the checked-out GitHub SHA. Download the release-linux-amd64 artifact
from the successful master run for that revision. Verify it with
`sha256sum -c SHA256SUMS` before extraction. The staging job deploys the
archive on an isolated runner with disposable PostgreSQL, checks the revision,
runs migrations, and verifies readiness, approval and notification delivery.
The process and database are disposable. No persistent staging host is required.

The merge gate also requires the build, staging and security jobs. Security
runs `go mod verify` and `govulncheck ./...` with the version pinned in
.github/workflows/checks.yml.
