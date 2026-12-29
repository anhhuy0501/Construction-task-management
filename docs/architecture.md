# Service boundaries

One Go application owns one PostgreSQL database. The API process wires configuration, HTTP and storage. HTTP handlers translate requests and errors. Business rules belong in internal Go packages independent of HTTP. PostgreSQL enforces project isolation through composite foreign keys and supplies transaction boundaries. All times are UTC instants except due dates, which are calendar dates.

## Storage and workflow

- Users are identified by ID. Only a digest of a randomly generated bearer token is stored. Membership associates a user with a project and a role.
- Tasks reference an assignee within the same project. A conditional update checks the expected version and current status. A successful update increments the version.
- History records one row per task version, including the initial assignment. The API only appends history. Corrections preserve previous submissions.
- Approval writes the updated task, its history and a pending outbox row in one transaction. A worker inside each API process claims due events and retries failed deliveries. The durable inbox uses the event ID as its primary key to deduplicate replay after a lost acknowledgment.

The initial schema lives in [001_init.sql](../internal/postgres/001_init.sql). [002_inbox.sql](../internal/postgres/002_inbox.sql) adds the notification inbox. Readiness checks that migration. A separate migration command runs before startup so serving requests never requires schema changes.
